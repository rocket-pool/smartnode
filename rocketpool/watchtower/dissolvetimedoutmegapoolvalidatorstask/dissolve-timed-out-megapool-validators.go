package dissolvetimedoutmegapoolvalidatorstask

import (
	"fmt"
	"time"

	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/settings/protocol"
	"github.com/rocket-pool/smartnode/bindings/transactions"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/utils"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	"github.com/rocket-pool/smartnode/shared/units"
)

// Dissolve timed out megapool validators task
type Task struct {
	c   *cli.Command
	log log.ColorLogger
	cfg *config.RocketPoolConfig
	w   wallet.Wallet
	ec  rocketpool.ExecutionClient
	rp  *rocketpool.RocketPool

	// Wait after Run; nil means task.DefaultCooldown
	cooldown *time.Duration
}

var _ task.Task = (*Task)(nil)

// GetCooldown returns how long the task loop waits after running this task.
func (t *Task) GetCooldown() time.Duration {
	if t.cooldown == nil {
		return task.DefaultCooldown
	}
	return *t.cooldown
}

// Create dissolve timed out megapool validators task
const dissolveTimedOutMegapoolValidatorsColor = color.FgMagenta

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(dissolveTimedOutMegapoolValidatorsColor)

	// Get services
	cfg, err := services.GetConfig(c)
	if err != nil {
		return err
	}
	w, err := services.GetWallet(c)
	if err != nil {
		return err
	}
	ec, err := services.GetEthClient(c)
	if err != nil {
		return err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return err
	}

	*t = Task{
		cooldown: new(5 * time.Second),
		c:        c,
		log:      logger,
		cfg:      cfg,
		w:        w,
		ec:       ec,
		rp:       rp,
	}
	return nil
}

// Dissolve timed out megapool validators
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Wait for eth client to sync
	if err := services.WaitEthClientSynced(t.c, true); err != nil {
		return err
	}
	// Log
	t.log.Println("Checking for timed out megapool validators to dissolve...")

	// Dissolve validators
	err := t.dissolveMegapoolValidators(state)
	if err != nil {
		return err
	}

	return nil
}

// Get megapool validators that can be dissolved
func (t *Task) dissolveMegapoolValidators(state *state.NetworkStateIndex) error {
	timeBeforeDissolve, err := protocol.GetMegapoolTimeBeforeDissolve(t.rp, nil)
	if err != nil {
		return err
	}

	for _, validator := range state.MegapoolValidators {
		if validator.ValidatorInfo.InPrestake {
			assignTime := time.Unix(int64(validator.ValidatorInfo.LastAssignmentTime), 0)
			if time.Since(assignTime) >= time.Duration(timeBeforeDissolve)*time.Second {
				// dissolve
				err := t.dissolveMegapoolValidator(validator)
				if err != nil {
					t.log.Printlnf("error dissolving the validator: %v", err)
					continue
				}
			}

		}
	}
	return nil
}

func (t *Task) dissolveMegapoolValidator(validator megapool.MegapoolValidatorInfo) error {
	// Log
	t.log.Printlnf("Dissolving megapool validator ID: %d from megapool %s...", validator.ValidatorId, validator.MegapoolAddress)

	// Get transactor
	opts, err := t.w.GetNodeAccountTransactor()
	if err != nil {
		return err
	}

	// Load the megapool contract
	mp, err := megapool.NewMegaPoolV1(t.rp, validator.MegapoolAddress, nil)
	if err != nil {
		return err
	}

	// Get the gas limit
	gasLimits, err := mp.EstimateDissolveValidatorGas(validator.ValidatorId, opts)
	if err != nil {
		return fmt.Errorf("Could not estimate the gas required to dissolve the megapool validator: %w", err)
	}

	// Print the gas info
	maxFee := utils.GetWatchtowerMaxFee(t.cfg).ToWei()
	if !gasLimits.PrintAndCheck(false, units.NewGwei(0), &t.log, maxFee, 0) {
		return nil
	}

	// Set the gas settings
	opts.GasFeeCap = maxFee.BigInt()
	opts.GasTipCap = utils.GetWatchtowerPrioFee(t.cfg).ToWei().BigInt()
	opts.GasLimit = gasLimits.Safe

	// Dissolve
	hash, err := mp.DissolveValidator(validator.ValidatorId, opts)
	if err != nil {
		return err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.cfg, hash, t.rp.Client, &t.log)
	if err != nil {
		return err
	}

	// Log
	t.log.Printlnf("Successfully dissolved megapool validator ID: %s from megapool %s.", validator.ValidatorId, validator.MegapoolAddress)

	// Return
	return nil
}
