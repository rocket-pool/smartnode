package defendchallengeexittask

import (
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/bindings/types"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Stake megapool validator task
type Task struct {
	task.Services
	task.Cooldown
}

// Create stake megapool validator task
const defendChallengeExitColor = color.FgHiGreen

var logger = log.NewTaskLogger(defendChallengeExitColor, "defend-challenge-exit")

func New(s *task.Services) task.Task {
	t := &Task{Services: *s}
	// A locked validator blocks the megapool's distributions, and a correctly
	// challenged one still needs its exit notified before the late-notify fine
	// applies, so responses go out whatever the gas price. The node daemon's
	// policy is always an AutoTxGas.
	t.Gas = t.Gas.(rpgas.AutoTxGas).BypassingThreshold("NOTICE: Exit challenge responses bypass the automatic TX gas threshold, responding for safety.")
	return t
}

// Prestake megapool validator
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Log
	logger.Println("Checking for validators with an incorrect exit challenge ...")

	// Get the latest state
	opts := state.CallOpts()

	// Check if the megapool is deployed
	deployed, err := megapool.GetMegapoolDeployed(t.RP, t.NodeAddress, opts)
	if err != nil {
		return err
	}
	if !deployed {
		return nil
	}

	// Get the megapool address
	megapoolAddress, err := megapool.GetMegapoolExpectedAddress(t.RP, t.NodeAddress, opts)
	if err != nil {
		return err
	}

	// Load the megapool
	mp, err := megapool.NewMegaPoolV1(t.RP, megapoolAddress, nil)
	if err != nil {
		return err
	}

	// Iterate over megapool validators checking whether they were incorrectly challenged
	validatorInfo, err := services.GetMegapoolValidatorDetails(t.RP, t.BC, megapoolAddress, opts, false)
	if err != nil {
		return err
	}

	for i := uint32(0); i < uint32(len(validatorInfo)); i++ {
		exiting := false
		if validatorInfo[i].Locked {
			if validatorInfo[i].BeaconStatus.WithdrawableEpoch != beacon.FarFutureEpoch {
				exiting = true
				logger.Printlnf("The validator %d was correctly challenged and needs an exit proof", validatorInfo[i].ValidatorId)
			} else {
				logger.Printlnf("The validator %d was incorrectly challenged and needs a not-exiting proof", validatorInfo[i].ValidatorId)
			}

			err := t.defendChallenge(t.RP, mp, validatorInfo[i].ValidatorId, types.ValidatorPubkey(validatorInfo[i].PubKey), exiting)
			if err != nil {
				logger.Errorlnf("error defending the challenge: %v", err)
			}
		}

	}

	// Return
	return nil

}

func (t *Task) defendChallenge(rp *rocketpool.RocketPool, mp megapool.Megapool, validatorId uint32, validatorPubkey types.ValidatorPubkey, exiting bool) error {

	logger.Printlnf("Crafting a validator proof.")

	beaconState, slotTimestamp, err := services.GetHeadBeaconState(t.BC, rp.Client)
	if err != nil {
		return err
	}
	validatorProof, slotProof, err := services.GetValidatorProofFromState(t.BC, validatorPubkey, beaconState)
	if err != nil {
		logger.Printlnf("[ERROR] There was an error during the proof creation process: %v", err)
		return err
	}
	if exiting && validatorProof.Validator.WithdrawableEpoch >= beacon.FarFutureEpoch {
		return fmt.Errorf("validator %d exit is not yet visible in the selected beacon state; will retry on next cycle", validatorId)
	}
	if !exiting && validatorProof.Validator.WithdrawableEpoch != beacon.FarFutureEpoch {
		return fmt.Errorf("validator %d is exiting in the selected beacon state; will retry on next cycle", validatorId)
	}

	logger.Printlnf("The beacon state proof has been successfully created.")

	estimate, notify, status := services.EstimateMegapoolNotifyExitGas, services.NotifyMegapoolExit, "is exiting"
	if !exiting {
		estimate, notify, status = services.EstimateMegapoolNotifyNotExitGas, services.NotifyMegapoolNotExit, "is not exiting"
	}
	sent, err := t.Transact(&logger, fmt.Sprintf("notify that validator %d %s", validatorId, status),
		func(opts *bind.TransactOpts) (gaslimit.Limits, error) {
			return estimate(rp, mp.GetAddress(), validatorId, slotTimestamp, validatorProof, slotProof, opts)
		},
		func(opts *bind.TransactOpts) (common.Hash, error) {
			logger.Printlnf("Notifying that validator %d %s.", validatorId, status)
			return task.TxHash(notify(rp, mp.GetAddress(), validatorId, slotTimestamp, validatorProof, slotProof, opts))
		})
	if err != nil || !sent {
		return err
	}

	// Log
	logger.Printlnf("Successfully responded to exit-challenge for validator %d.", validatorId)

	// Return
	return nil
}
