package managefeerecipienttask

import (
	"fmt"

	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/ethereum/go-ethereum/common"
	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/rocketpool/feerecipient"

	"github.com/rocket-pool/smartnode/rocketpool/validator"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/alerting"
	rpsvc "github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

// Manage fee recipient task
type Task struct {
	c            *cli.Command
	d            *client.Client
	stateManager state.NetworkStateProvider

	task.Services
	task.Cooldown
}

var _ task.Task = (*Task)(nil)

// Create manage fee recipient task
const manageFeeRecipientColor = color.FgHiCyan

// logger is shared by every run of the task; ColorLogger is safe for concurrent use
var logger = log.NewColorLogger(manageFeeRecipientColor)

func (m *Task) Init(c *cli.Command, s task.Services) error {

	// Fee recipient management targets the real node address, even in observe mode
	hdWallet, err := services.GetHdWallet(c)
	if err != nil {
		return err
	}
	s.Wallet = hdWallet
	d, err := services.GetDocker(c)
	if err != nil {
		return err
	}
	*m = Task{
		Services: s,
		c:        c,
		d:        d,
	}
	m.stateManager = state.NewNetworkStateManager(s.RP, s.Cfg.Smartnode.GetStateManagerContracts(), s.BC, &logger)
	return nil

}

// Manage fee recipient
func (m *Task) Run(state *state.NetworkStateIndex) error {
	// Fee recipient writes must never use a masqueraded wallet, even if one is
	// accidentally passed to this task in the future.
	if m.Wallet.IsNodeMasquerading() {
		return wallet.ErrIsMasquerading
	}

	// Wait for eth client to sync
	if err := services.WaitEthClientSynced(m.c, true); err != nil {
		return err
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

	if !fileExists || !correctAddress {
		logger.Printlnf("WARNING: Fee recipient files did not contain the correct fee recipient of %s, regenerating...", correctFeeRecipient.Hex())
		// Regenerate the fee recipient files
		err = rpsvc.UpdateGlobalFeeRecipientFile(correctFeeRecipient, m.Cfg)
		err = alerting.AlertFeeRecipientChanged(m.Cfg, correctFeeRecipient, err == nil)
		if err != nil {
			logger.Printlnf("error alerting fee recipient changed: %v", err)
		}
		if err != nil {
			logger.Println("***ERROR***")
			logger.Printlnf("Error updating fee recipient files: %s", err.Error())
			logger.Println("Shutting down the validator client for safety to prevent you from being penalized...")

			err = validator.StopValidator(m.Cfg, m.BC, &logger, m.d)
			if err != nil {
				return fmt.Errorf("error stopping validator client: %w", err)
			}
			return nil
		}

		// Restart the VC
		logger.Println("Fee recipient files updated successfully! Restarting validator client...")
		err = validator.RestartValidator(m.Cfg, m.BC, &logger, m.d)
		if err != nil {
			return fmt.Errorf("error restarting validator client: %w", err)
		}

	}

	// If minipools + megapool and not on the smoothing pool we need to split fee recipients
	// The Fee distributor will be the global fee recipient and we override the fee recipient for megapool validator keys
	if feeRecipientInfo.HasMegapoolValidators && feeRecipientInfo.HasMinipools && !feeRecipientInfo.IsInSmoothingPool {
		// Get the megapool pubkeys
		pubkeys := state.MegapoolToPubkeysMap[feeRecipientInfo.MegapoolAddress]
		// Override megapool validator fee recipients
		err = rpsvc.UpdateFeeRecipientPerKey(pubkeys, feeRecipientInfo.MegapoolAddress, m.Cfg)
		if err != nil {
			return err
		}
	}

	// Log & return
	logger.Println("Successfully checked for the correct fee recipient, you are now validating safely.")

	return nil
}
