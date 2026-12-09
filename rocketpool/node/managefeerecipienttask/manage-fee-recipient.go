package managefeerecipienttask

import (
	"fmt"
	"time"

	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/ethereum/go-ethereum/common"
	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/rocketpool/feerecipient"

	"github.com/rocket-pool/smartnode/rocketpool/validator"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/alerting"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpsvc "github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

// Manage fee recipient task
type Task struct {
	c            *cli.Command
	log          log.ColorLogger
	cfg          *config.RocketPoolConfig
	w            wallet.Wallet
	rp           *rocketpool.RocketPool
	d            *client.Client
	bc           beacon.Client
	stateManager state.NetworkStateProvider

	// Wait after Run; nil means task.DefaultCooldown
	cooldown *time.Duration
}

var _ task.Task = (*Task)(nil)

// GetCooldown returns how long the task loop waits after running this task.
func (m *Task) GetCooldown() time.Duration {
	if m.cooldown == nil {
		return task.DefaultCooldown
	}
	return *m.cooldown
}

// Create manage fee recipient task
const manageFeeRecipientColor = color.FgHiCyan

func (m *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(manageFeeRecipientColor)

	// Get services
	cfg, err := services.GetConfig(c)
	if err != nil {
		return err
	}
	w, err := services.GetHdWallet(c)
	if err != nil {
		return err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return err
	}
	d, err := services.GetDocker(c)
	if err != nil {
		return err
	}
	bc, err := services.GetBeaconClient(c)
	if err != nil {
		return err
	}

	*m = Task{
		c:   c,
		log: logger,
		cfg: cfg,
		w:   w,
		rp:  rp,
		d:   d,
		bc:  bc,
	}
	m.stateManager = state.NewNetworkStateManager(rp, cfg.Smartnode.GetStateManagerContracts(), bc, &m.log)
	return nil

}

// Manage fee recipient
func (m *Task) Run(state *state.NetworkStateIndex) error {
	// Fee recipient writes must never use a masqueraded wallet, even if one is
	// accidentally passed to this task in the future.
	if m.w.IsNodeMasquerading() {
		return wallet.ErrIsMasquerading
	}

	// Wait for eth client to sync
	if err := services.WaitEthClientSynced(m.c, true); err != nil {
		return err
	}

	// Log
	m.log.Println("Checking for correct fee recipient...")

	// Get node account
	nodeAccount, err := m.w.GetNodeAccount()
	if err != nil {
		return err
	}

	// Fee recipient is always managed for the real node (HD wallet on disk), not the masquerade
	// address. In observe mode, the global state is keyed for the masquerade address,
	// so fetch a dedicated state for the real node.
	am := wallet.NewAddressManager(m.cfg.Smartnode.GetNodeAddressPath())
	masqAddress, masqErr := am.LoadAddress()
	if masqErr == nil && am.IsObserve() {
		m.log.Printlnf("Node is masquerading as %s; fee recipient management always targets the real node (%s) stored on disk.", masqAddress.Hex(), nodeAccount.Address.Hex())
		var stateErr error
		state, stateErr = m.stateManager.GetHeadStateForNode(nodeAccount.Address)
		if stateErr != nil {
			return fmt.Errorf("error getting network state for real node %s: %w", nodeAccount.Address.Hex(), stateErr)
		}
	}

	// Get the fee recipient info for the node
	feeRecipientInfo, err := feerecipient.GetDetails(m.rp, m.bc, nodeAccount.Address, state)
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
	fileExists, correctAddress, err := rpsvc.CheckFeeRecipientFile(correctFeeRecipient, m.cfg)
	if err != nil {
		return fmt.Errorf("error validating fee recipient files: %w", err)
	}

	if !fileExists || !correctAddress {
		m.log.Printlnf("WARNING: Fee recipient files did not contain the correct fee recipient of %s, regenerating...", correctFeeRecipient.Hex())
		// Regenerate the fee recipient files
		err = rpsvc.UpdateGlobalFeeRecipientFile(correctFeeRecipient, m.cfg)
		err = alerting.AlertFeeRecipientChanged(m.cfg, correctFeeRecipient, err == nil)
		if err != nil {
			m.log.Printlnf("error alerting fee recipient changed: %v", err)
		}
		if err != nil {
			m.log.Println("***ERROR***")
			m.log.Printlnf("Error updating fee recipient files: %s", err.Error())
			m.log.Println("Shutting down the validator client for safety to prevent you from being penalized...")

			err = validator.StopValidator(m.cfg, m.bc, &m.log, m.d)
			if err != nil {
				return fmt.Errorf("error stopping validator client: %w", err)
			}
			return nil
		}

		// Restart the VC
		m.log.Println("Fee recipient files updated successfully! Restarting validator client...")
		err = validator.RestartValidator(m.cfg, m.bc, &m.log, m.d)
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
		err = rpsvc.UpdateFeeRecipientPerKey(pubkeys, feeRecipientInfo.MegapoolAddress, m.cfg)
		if err != nil {
			return err
		}
	}

	// Log & return
	m.log.Println("Successfully checked for the correct fee recipient, you are now validating safely.")

	return nil
}
