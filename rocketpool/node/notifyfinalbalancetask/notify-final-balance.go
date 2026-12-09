package notifyfinalbalancetask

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
	"github.com/rocket-pool/smartnode/shared/units"
)

type finalBalanceCandidate struct {
	id     uint32
	pubkey types.ValidatorPubkey
}

// Notify final balance task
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

// Create notify final balance task
const notifyFinalBalanceColor = color.FgHiMagenta

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(notifyFinalBalanceColor)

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

// Notify Final Balance
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Log
	t.log.Println("Checking if there are megapool validators with a final balance withdrawn...")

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

	var candidates []finalBalanceCandidate
	pubkeys := state.MegapoolToPubkeysMap[megapoolAddress]
	for _, pubkey := range pubkeys {
		validatorInfo, exists := state.GetMegapoolValidatorInfo(megapoolAddress, pubkey)
		if !exists {
			t.log.Printlnf("Validator %s not found in the megapool validator info map", pubkey.String())
			continue
		}
		if !validatorInfo.ValidatorInfo.Staked {
			continue
		}
		if !validatorInfo.ValidatorInfo.Exiting || validatorInfo.ValidatorInfo.Exited {
			continue
		}
		candidates = append(candidates, finalBalanceCandidate{
			id:     validatorInfo.ValidatorId,
			pubkey: pubkey,
		})
	}

	if len(candidates) == 0 {
		return nil
	}

	head, err := t.bc.GetBeaconHead()
	if err != nil {
		return fmt.Errorf("error getting beacon head: %w", err)
	}
	candidatePubkeys := make([]types.ValidatorPubkey, len(candidates))
	for i, candidate := range candidates {
		candidatePubkeys[i] = candidate.pubkey
	}
	statuses, err := t.bc.GetValidatorStatuses(candidatePubkeys, nil)
	if err != nil {
		return fmt.Errorf("error getting validator statuses at beacon head: %w", err)
	}

	for _, candidate := range candidates {
		status := statuses[candidate.pubkey]
		if !beacon.HasFinalBalanceWithdrawal(status) {
			t.log.Printlnf("Validator id %d is not ready for a final balance proof at beacon head (epoch %d): %s. Will retry on next cycle.", candidate.id, head.Epoch, finalBalancePendingReason(status, head.Epoch))
			continue
		}

		t.log.Printlnf("The validator id %d needs a final balance proof", candidate.id)
		err := t.createFinalBalanceProof(t.rp, mp, state, candidate.id, status)
		if err != nil {
			t.log.Printlnf("Error creating final balance proof for validator %d: %s", candidate.id, err)
		}
	}

	// Return
	return nil

}

func (t *Task) createFinalBalanceProof(rp *rocketpool.RocketPool, mp megapool.Megapool, state *state.NetworkStateIndex, validatorId uint32, validatorDetails beacon.ValidatorStatus) error {

	// Get transactor
	opts, err := t.w.GetNodeAccountTransactor()
	if err != nil {
		return err
	}

	t.log.Printlnf("Crafting a final balance proof.")

	validatorIndex, err := strconv.ParseUint(validatorDetails.Index, 10, 64)
	if err != nil {
		return fmt.Errorf("error parsing the validator index: %w", err)
	}

	slotsPerEpoch := state.BeaconConfig.SlotsPerEpoch
	if slotsPerEpoch == 0 {
		slotsPerEpoch = 32
	}
	slot := validatorDetails.WithdrawableEpoch * slotsPerEpoch

	proof, err := services.BuildMegapoolFinalBalanceProof(t.c, rp, slot, validatorIndex, validatorDetails.Pubkey)
	if err != nil {
		return fmt.Errorf("error getting withdrawal proof for validator 0x%s (index: %d): %w", validatorDetails.Pubkey.String(), validatorIndex, err)
	}

	t.log.Printlnf("The validator final balance proof has been successfully created.")

	// Get the gas limit
	gasLimits, err := services.EstimateMegapoolNotifyFinalBalanceGas(rp, mp.GetAddress(), validatorId, proof, opts)
	if err != nil {
		t.log.Printlnf("Could not estimate the gas required to notify final balance on megapool validator %d: %s", validatorId, err)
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

	// Call Notify Final Balance
	tx, err := services.NotifyMegapoolFinalBalance(rp, mp.GetAddress(), validatorId, proof, opts)
	if err != nil {
		return err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.cfg, tx.Hash(), t.rp.Client, &t.log)
	if err != nil {
		return err
	}

	// Log
	t.log.Printlnf("Successfully notified validator %d final balance.", validatorId)

	// Return
	return nil
}

func finalBalancePendingReason(status beacon.ValidatorStatus, currentEpoch uint64) string {
	if !status.Exists {
		return "validator not yet included in the beacon head"
	}
	withdrawableEpoch := status.WithdrawableEpoch
	if withdrawableEpoch == 0 || withdrawableEpoch == beacon.FarFutureEpoch {
		return "withdrawable epoch not yet set on the beacon head"
	}
	if currentEpoch < withdrawableEpoch {
		return fmt.Sprintf("waiting for withdrawable_epoch %d", withdrawableEpoch)
	}

	return beacon.FinalBalanceSweepNote(status)
}
