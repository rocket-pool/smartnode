package notifyvalidatorexittask

import (
	"fmt"
	"strconv"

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
	"github.com/rocket-pool/smartnode/shared/types/eth2"
)

// Notify validator exit task
type Task struct {
	task.Services
	task.Cooldown
}

// Create notify validator exit task
const notifyValidatorExitColor = color.FgHiYellow

var logger = log.NewTaskLogger(notifyValidatorExitColor, "notify-validator-exit")

func New(s *task.Services) task.Task {
	t := &Task{Services: *s}
	// A notification later than notify.threshold epochs before the withdrawable
	// epoch is fined (late.notify.fine), so it can't wait for gas to come down.
	// The node daemon's policy is always an AutoTxGas.
	t.Gas = t.Gas.(rpgas.AutoTxGas).BypassingThreshold("NOTICE: Exit notifications bypass the automatic TX gas threshold, because a late notification is fined.")
	return t
}

// Prestake megapool validator
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Log
	logger.Println("Checking if there are megapool validators exiting...")

	nodeDetails, exists := state.NodeDetailsByAddress[t.NodeAddress]
	if !exists {
		return fmt.Errorf("node account %s not found in state", t.NodeAddress.Hex())
	}

	if !nodeDetails.MegapoolDeployed {
		return nil
	}

	megapoolAddress := nodeDetails.MegapoolAddress

	mp, err := megapool.NewMegaPoolV1(t.RP, megapoolAddress, nil)
	if err != nil {
		return err
	}

	validatorDetailsToProve := make(map[uint32]beacon.ValidatorStatus)
	pubkeys := state.MegapoolToPubkeysMap[megapoolAddress]
	for _, pubkey := range pubkeys {
		validatorDetails, exists := state.MegapoolValidatorDetails[pubkey]
		if !exists {
			// Skip validators that haven't been staked
			info, infoExists := state.GetMegapoolValidatorInfo(megapoolAddress, pubkey)
			if infoExists && !info.ValidatorInfo.Staked {
				continue
			}
			logger.Printlnf("Validator %s not found in the megapool validator details map", pubkey.String())
			continue
		}

		validatorInfo, exists := state.GetMegapoolValidatorInfo(megapoolAddress, pubkey)
		if !exists {
			// Log
			logger.Printlnf("Validator %s not found in the megapool validator info map", pubkey.String())
			continue
		}

		if validatorDetails.WithdrawableEpoch < beacon.FarFutureEpoch && !validatorInfo.ValidatorInfo.Exited && !validatorInfo.ValidatorInfo.Exiting && !validatorInfo.ValidatorInfo.Locked {
			validatorDetailsToProve[validatorInfo.ValidatorId] = validatorDetails
		}
	}

	// Check if there are any validators to notify
	if len(validatorDetailsToProve) == 0 {
		return nil
	}

	beaconState, slotTimestamp, err := services.GetHeadBeaconState(t.BC, t.RP.Client)
	if err != nil {
		return err
	}
	proofValidators := beaconState.GetValidators()

	for validatorId, validatorDetails := range validatorDetailsToProve {
		pubkey := types.ValidatorPubkey(validatorDetails.Pubkey)

		// Log
		logger.Printlnf("The validator id %d needs an exit proof", validatorId)

		// Check the exit is visible on the selected state before proof generation
		validatorIndexStr, err := t.BC.GetValidatorIndex(pubkey)
		if err != nil {
			logger.Errorlnf("Error getting beacon index for validator id %d: %v", validatorId, err)
			continue
		}
		validatorIndex, err := strconv.ParseUint(validatorIndexStr, 10, 64)
		if err != nil {
			logger.Errorlnf("Error parsing beacon index for validator id %d: %v", validatorId, err)
			continue
		}
		if validatorIndex >= uint64(len(proofValidators)) {
			logger.Printlnf("Validator id %d (beacon index %d) is not yet included in the selected beacon state. Will retry on next cycle.", validatorId, validatorIndex)
			continue
		}
		if proofValidators[validatorIndex].WithdrawableEpoch >= beacon.FarFutureEpoch {
			logger.Printlnf("Validator id %d (beacon index %d) exit is not yet reflected in the selected beacon state (withdrawable_epoch still FAR_FUTURE). Will retry on next cycle.", validatorId, validatorIndex)
			continue
		}

		// Call Notify Exit
		err = t.createExitProof(t.RP, beaconState, slotTimestamp, mp, validatorId, pubkey)
		// dont return if there was an error, just log it so we can continue with the next validator
		if err != nil {
			logger.Errorlnf("Error creating exit proof for validator %d: %v", validatorId, err)
		}
	}
	// Return
	return nil

}

func (t *Task) createExitProof(rp *rocketpool.RocketPool, beaconState eth2.BeaconState, slotTimestamp uint64, mp megapool.Megapool, validatorId uint32, validatorPubkey types.ValidatorPubkey) error {

	logger.Printlnf("Crafting an exit proof.")

	validatorProof, slotProof, err := services.GetValidatorProofFromState(t.BC, validatorPubkey, beaconState)
	if err != nil {
		logger.Printlnf("[ERROR] There was an error during the proof creation process: %v", err)
		return err
	}

	logger.Printlnf("The validator exit proof has been successfully created.")

	sent, err := t.Transact(&logger, fmt.Sprintf("notify exit on megapool validator %d", validatorId),
		func(opts *bind.TransactOpts) (gaslimit.Limits, error) {
			return services.EstimateMegapoolNotifyExitGas(rp, mp.GetAddress(), validatorId, slotTimestamp, validatorProof, slotProof, opts)
		},
		func(opts *bind.TransactOpts) (common.Hash, error) {
			return task.TxHash(services.NotifyMegapoolExit(rp, mp.GetAddress(), validatorId, slotTimestamp, validatorProof, slotProof, opts))
		})
	if err != nil || !sent {
		return err
	}

	// Log
	logger.Printlnf("Successfully notified validator %d exit.", validatorId)

	// Return
	return nil
}
