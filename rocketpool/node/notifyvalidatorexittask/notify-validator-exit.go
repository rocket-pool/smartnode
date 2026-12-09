package notifyvalidatorexittask

import (
	"fmt"
	"math/big"
	"strconv"
	"time"

	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions"
	"github.com/rocket-pool/smartnode/bindings/types"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	"github.com/rocket-pool/smartnode/shared/types/eth2"
	"github.com/rocket-pool/smartnode/shared/units"
)

// Notify validator exit task
type Task struct {
	c              *cli.Command
	log            log.ColorLogger
	cfg            *config.RocketPoolConfig
	w              wallet.Wallet
	rp             *rocketpool.RocketPool
	bc             beacon.Client
	d              *client.Client
	gasThreshold   units.Gwei
	maxFee         *big.Int
	maxPriorityFee *big.Int
	gasLimit       uint64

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

// Create notify validator exit task
const notifyValidatorExitColor = color.FgHiYellow

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(notifyValidatorExitColor)

	// Get services
	cfg, err := services.GetConfig(c)
	if err != nil {
		return err
	}
	w, err := services.GetWallet(c)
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

	gas := rpgas.LoadAutoTxGas(cfg, &logger)

	*t = Task{
		c:              c,
		log:            logger,
		cfg:            cfg,
		w:              w,
		rp:             rp,
		bc:             bc,
		d:              d,
		gasThreshold:   gas.Threshold,
		maxFee:         gas.MaxFee,
		maxPriorityFee: gas.MaxPriorityFee,
		gasLimit:       0,
	}
	return nil
}

// Prestake megapool validator
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Log
	t.log.Println("Checking if there are megapool validators exiting...")

	// Get node account
	nodeAccount, err := t.w.GetNodeAccount()
	if err != nil {
		return err
	}

	nodeDetails, exists := state.NodeDetailsByAddress[nodeAccount.Address]
	if !exists {
		return fmt.Errorf("node account %s not found in state", nodeAccount.Address.Hex())
	}

	if !nodeDetails.MegapoolDeployed {
		return nil
	}

	megapoolAddress := nodeDetails.MegapoolAddress

	mp, err := megapool.NewMegaPoolV1(t.rp, megapoolAddress, nil)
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
			t.log.Printlnf("Validator %s not found in the megapool validator details map", pubkey.String())
			continue
		}

		validatorInfo, exists := state.GetMegapoolValidatorInfo(megapoolAddress, pubkey)
		if !exists {
			// Log
			t.log.Printlnf("Validator %s not found in the megapool validator info map", pubkey.String())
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

	beaconState, slotTimestamp, err := services.GetHeadBeaconState(t.bc, t.rp.Client)
	if err != nil {
		return err
	}
	proofValidators := beaconState.GetValidators()

	for validatorId, validatorDetails := range validatorDetailsToProve {
		pubkey := types.ValidatorPubkey(validatorDetails.Pubkey)

		// Log
		t.log.Printlnf("The validator id %d needs an exit proof", validatorId)

		// Check the exit is visible on the selected state before proof generation
		validatorIndexStr, err := t.bc.GetValidatorIndex(pubkey)
		if err != nil {
			t.log.Printlnf("Error getting beacon index for validator id %d: %v", validatorId, err)
			continue
		}
		validatorIndex, err := strconv.ParseUint(validatorIndexStr, 10, 64)
		if err != nil {
			t.log.Printlnf("Error parsing beacon index for validator id %d: %v", validatorId, err)
			continue
		}
		if validatorIndex >= uint64(len(proofValidators)) {
			t.log.Printlnf("Validator id %d (beacon index %d) is not yet included in the selected beacon state. Will retry on next cycle.", validatorId, validatorIndex)
			continue
		}
		if proofValidators[validatorIndex].WithdrawableEpoch >= beacon.FarFutureEpoch {
			t.log.Printlnf("Validator id %d (beacon index %d) exit is not yet reflected in the selected beacon state (withdrawable_epoch still FAR_FUTURE). Will retry on next cycle.", validatorId, validatorIndex)
			continue
		}

		// Call Notify Exit
		err = t.createExitProof(t.rp, beaconState, slotTimestamp, mp, validatorId, pubkey)
		// dont return if there was an error, just log it so we can continue with the next validator
		if err != nil {
			t.log.Printlnf("Error creating exit proof for validator %d: %v", validatorId, err)
		}
	}
	// Return
	return nil

}

func (t *Task) createExitProof(rp *rocketpool.RocketPool, beaconState eth2.BeaconState, slotTimestamp uint64, mp megapool.Megapool, validatorId uint32, validatorPubkey types.ValidatorPubkey) error {

	// Get transactor
	opts, err := t.w.GetNodeAccountTransactor()
	if err != nil {
		return err
	}

	t.log.Printlnf("Crafting an exit proof.")

	validatorProof, slotProof, err := services.GetValidatorProofFromState(t.bc, validatorPubkey, beaconState)
	if err != nil {
		t.log.Printlnf("[ERROR] There was an error during the proof creation process: %v", err)
		return err
	}

	t.log.Printlnf("The validator exit proof has been successfully created.")

	// Get the gas limit
	gasLimits, err := services.EstimateMegapoolNotifyExitGas(rp, mp.GetAddress(), validatorId, slotTimestamp, validatorProof, slotProof, opts)
	if err != nil {
		t.log.Printlnf("Could not estimate the gas required to notify exit on megapool validator %d: %v", validatorId, err)
		return err
	}
	gas := big.NewInt(int64(gasLimits.Safe))
	// Get the max fee
	maxFee := t.maxFee
	if maxFee == nil || maxFee.Uint64() == 0 {
		maxFee, err = rpgas.GetHeadlessMaxFeeWeiWithLatestBlock(t.cfg, t.rp)
		if err != nil {
			return err
		}
	}

	// Print the gas info
	if !gasLimits.PrintAndCheck(true, t.gasThreshold, &t.log, units.NewWei(maxFee), t.gasLimit) {
		return nil
	}

	opts.GasFeeCap = maxFee
	opts.GasTipCap = rpgas.GetPriorityFee(t.maxPriorityFee, maxFee)
	opts.GasLimit = gas.Uint64()

	// Call Notify Exit
	tx, err := services.NotifyMegapoolExit(rp, mp.GetAddress(), validatorId, slotTimestamp, validatorProof, slotProof, opts)
	if err != nil {
		return err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.cfg, tx.Hash(), t.rp.Client, &t.log)
	if err != nil {
		return err
	}

	// Log
	t.log.Printlnf("Successfully notified validator %d exit.", validatorId)

	// Return
	return nil
}
