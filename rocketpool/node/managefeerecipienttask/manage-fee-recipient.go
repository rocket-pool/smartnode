package managefeerecipienttask

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/rocketpool/feerecipient"

	"github.com/rocket-pool/smartnode/rocketpool/validator"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/alerting"
	rpsvc "github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

// Manage fee recipient task
type Task struct {
	stateManager state.NetworkStateProvider

	task.Services
	task.Cooldown
}

// Create manage fee recipient task
const manageFeeRecipientColor = color.FgHiCyan

var logger = log.NewTaskLogger(manageFeeRecipientColor, "manage-fee-recipient")

func New(s *task.Services) task.Task {
	m := &Task{Services: *s}
	// Fee recipient management targets the real node address, even in observe mode
	m.Wallet = m.HdWallet
	m.stateManager = state.NewNetworkStateManager(m.RP, m.Cfg.Smartnode.GetStateManagerContracts(), m.BC, &logger)
	return m
}

// Manage fee recipient
func (m *Task) Run(state *state.NetworkStateIndex) error {
	// Fee recipient writes must never use a masqueraded wallet, even if one is
	// accidentally passed to this task in the future.
	if m.Wallet.IsNodeMasquerading() {
		return wallet.ErrIsMasquerading
	}

	// Log
	logger.Println("Checking for correct fee recipient...")

	// Get node account
	nodeAccount, err := m.Wallet.GetNodeAccount()
	if err != nil {
		return err
	}

	// Fee recipient is always managed for the real node (HD wallet on disk), not the masquerade
	// address. In observe mode, the global state is keyed for the masquerade address,
	// so fetch a dedicated state for the real node.
	am := wallet.NewAddressManager(m.Cfg.Smartnode.GetNodeAddressPath())
	masqAddress, masqErr := am.LoadAddress()
	if masqErr == nil && am.IsObserve() {
		logger.Printlnf("Node is masquerading as %s; fee recipient management always targets the real node (%s) stored on disk.", masqAddress.Hex(), nodeAccount.Address.Hex())
		var stateErr error
		state, stateErr = m.stateManager.GetHeadStateForNode(nodeAccount.Address)
		if stateErr != nil {
			return fmt.Errorf("error getting network state for real node %s: %w", nodeAccount.Address.Hex(), stateErr)
		}
	}

	// Get the fee recipient info for the node
	feeRecipientInfo, err := feerecipient.GetDetails(m.RP, m.BC, nodeAccount.Address, state)
	if err != nil {
		return fmt.Errorf("error getting fee recipient info: %w", err)
	}

	// Get the correct fee recipient address
	var correctFeeRecipient common.Address
	if feeRecipientInfo.IsInSmoothingPool || feeRecipientInfo.IsInOptOutCooldown {
		correctFeeRecipient = feeRecipientInfo.SmoothingPoolAddress
	} else if feeRecipientInfo.HasMinipools {
		// If NO has minipools, use the fee distributor address as the global fee recipient.
		// When they also have megapool validators we're going to need to override the fee recipient on a per key basis.
		correctFeeRecipient = feeRecipientInfo.FeeDistributorAddress
	} else {
		// If NO doesn't have minipools and is not in the smoothing pool, use the megapool address as the global fee recipient.
		correctFeeRecipient = feeRecipientInfo.MegapoolAddress
	}

	// Check if the VC is using the correct fee recipient
	fileExists, correctAddress, err := rpsvc.CheckFeeRecipientFile(correctFeeRecipient, m.Cfg)
	if err != nil {
		return fmt.Errorf("error validating fee recipient files: %w", err)
	}

	// If minipools + megapool, we split fee recipients via per-key overrides for megapool validator keys.
	// The overrides outlive a change of the global fee recipient, so they have to follow the node into and out of the smoothing pool.
	// They also outlive the node's last minipool, so they're kept in line with the global fee recipient after that.
	updatePerKey := func() error {
		if !feeRecipientInfo.HasMegapoolValidators {
			return nil
		}
		pubkeys := state.MegapoolToPubkeysMap[feeRecipientInfo.MegapoolAddress]
		err := rpsvc.UpdateFeeRecipientPerKey(pubkeys, getMegapoolFeeRecipient(feeRecipientInfo), m.Cfg)
		if !feeRecipientInfo.HasMinipools && errors.Is(err, fs.ErrNotExist) {
			// Without a keymanager token file the Smart Node can't have set any overrides
			return nil
		}
		return err
	}

	// When the global fee recipient file already exists, update per-key overrides while the VC is still running
	// so we don't race the VC restarting its keymanager API and reloading keystores.
	var perKeyErr error
	if fileExists {
		perKeyErr = updatePerKey()
	}

	if !fileExists || !correctAddress {
		logger.Warnlnf("WARNING: Fee recipient files did not contain the correct fee recipient of %s, regenerating...", correctFeeRecipient.Hex())
		// Regenerate the fee recipient files
		err = rpsvc.UpdateGlobalFeeRecipientFile(correctFeeRecipient, m.Cfg)
		if alertErr := alerting.AlertFeeRecipientChanged(m.Cfg, correctFeeRecipient, err == nil); alertErr != nil {
			logger.Errorlnf("error alerting fee recipient changed: %v", alertErr)
		}
		if err != nil {
			logger.Println("***ERROR***")
			logger.Errorlnf("Error updating fee recipient files: %s", err.Error())
			logger.Println("Shutting down the validator client for safety to prevent you from being penalized...")

			err = validator.StopValidator(m.Cfg, m.BC, &logger, m.Docker)
			if err != nil {
				return fmt.Errorf("error stopping validator client: %w", err)
			}
			return nil
		}

		// Restart the VC
		logger.Println("Fee recipient files updated successfully! Restarting validator client...")
		err = validator.RestartValidator(m.Cfg, m.BC, &logger, m.Docker)
		if err != nil {
			return fmt.Errorf("error restarting validator client: %w", err)
		}

	}

	if !fileExists {
		perKeyErr = updatePerKey()
	}
	if perKeyErr != nil {
		return perKeyErr
	}

	// Log & return
	logger.Println("Successfully checked for the correct fee recipient, you are now validating safely.")

	return nil
}

// Get the fee recipient for the megapool validators.
// It has to remain the smoothing pool until the opt-out cooldown is over.
func getMegapoolFeeRecipient(info *feerecipient.Details) common.Address {
	if info.IsInSmoothingPool || info.IsInOptOutCooldown {
		return info.SmoothingPoolAddress
	}
	return info.MegapoolAddress
}
