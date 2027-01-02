package dissolvetimedoutmegapoolvalidatorstask

import (
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/settings/protocol"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Dissolve timed out megapool validators task
type Task struct {
	task.Services
	task.Cooldown
}

// Create dissolve timed out megapool validators task
const dissolveTimedOutMegapoolValidatorsColor = color.FgMagenta

var logger = log.NewTaskLogger(dissolveTimedOutMegapoolValidatorsColor, "dissolve-timed-out-megapool-validators")

func New(s *task.Services) task.Task {
	return &Task{Services: *s}
}

// Dissolve timed out megapool validators
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Log
	logger.Println("Checking for timed out megapool validators to dissolve...")

	// Dissolve validators
	err := t.dissolveMegapoolValidators(state)
	if err != nil {
		return err
	}

	return nil
}

// Get megapool validators that can be dissolved
func (t *Task) dissolveMegapoolValidators(state *state.NetworkStateIndex) error {
	timeBeforeDissolve, err := protocol.GetMegapoolTimeBeforeDissolve(t.RP, nil)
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
					logger.Errorlnf("error dissolving the validator: %v", err)
					continue
				}
			}

		}
	}
	return nil
}

func (t *Task) dissolveMegapoolValidator(validator megapool.MegapoolValidatorInfo) error {
	// Log
	logger.Printlnf("Dissolving megapool validator ID: %d from megapool %s...", validator.ValidatorId, validator.MegapoolAddress)

	// Load the megapool contract
	mp, err := megapool.NewMegaPoolV1(t.RP, validator.MegapoolAddress, nil)
	if err != nil {
		return err
	}

	sent, err := t.Transact(&logger, "dissolve the megapool validator",
		func(opts *bind.TransactOpts) (gaslimit.Limits, error) {
			return mp.EstimateDissolveValidatorGas(validator.ValidatorId, opts)
		},
		func(opts *bind.TransactOpts) (common.Hash, error) {
			return mp.DissolveValidator(validator.ValidatorId, opts)
		})
	if err != nil || !sent {
		return err
	}

	// Log
	logger.Printlnf("Successfully dissolved megapool validator ID: %d from megapool %s.", validator.ValidatorId, validator.MegapoolAddress)

	// Return
	return nil
}
