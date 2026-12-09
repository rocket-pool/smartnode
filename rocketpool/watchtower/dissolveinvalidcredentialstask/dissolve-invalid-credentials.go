package dissolveinvalidcredentialstask

import (
	"bytes"
	"time"

	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"
	"github.com/rocket-pool/smartnode/shared/services/beacon"

	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions"
	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/utils"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	"github.com/rocket-pool/smartnode/shared/units"
)

// Dissolve timed out minipools task
type Task struct {
	c   *cli.Command
	log log.ColorLogger
	cfg *config.RocketPoolConfig
	w   wallet.Wallet
	ec  rocketpool.ExecutionClient
	rp  *rocketpool.RocketPool
	bc  *services.BeaconClientManager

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
const dissolveInvalidCredentialsColor = color.FgHiRed

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(dissolveInvalidCredentialsColor)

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
	// Get the beacon client
	bc, err := services.GetBeaconClient(c)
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
		bc:       bc,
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
	t.log.Println("Checking for invalid info on megapool validators to dissolve...")

	// Dissolve validators
	err := t.dissolveInvalidCredentialValidators(state)
	if err != nil {
		return err
	}

	return nil
}

// Get megapool validators that can be dissolved due to using invalid credentials
func (t *Task) dissolveInvalidCredentialValidators(state *state.NetworkStateIndex) error {

	for _, validator := range state.MegapoolValidators {
		if validator.ValidatorInfo.InPrestake {
			expectedWithdrawalAddress := services.CalculateMegapoolWithdrawalCredentials(validator.MegapoolAddress)
			// Fetch the validator from the beacon state to compare credentials
			validatorFromState, err := t.bc.GetValidatorStatus(types.ValidatorPubkey(validator.Pubkey), nil)
			if err != nil {
				pubkey := types.BytesToValidatorPubkey(validator.Pubkey).String()
				t.log.Printlnf("error getting the beacon state for validator 0x%s on megapool %s: %s", pubkey, validator.MegapoolAddress, err)
				continue
			}
			if !validatorFromState.Exists {
				continue
			}
			if !bytes.Equal(validatorFromState.WithdrawalCredentials.Bytes(), expectedWithdrawalAddress.Bytes()) {
				t.log.Printlnf("Validator %s has an invalid credential %s while the expected is %s. Dissolving...", validatorFromState.Index, validatorFromState.WithdrawalCredentials, expectedWithdrawalAddress.Bytes())
				t.dissolveMegapoolValidator(validator)
			}
			// Withdrawable epoch should be FAR_FUTURE_EPOCH
			if validatorFromState.WithdrawableEpoch != beacon.FarFutureEpoch {
				t.log.Printlnf("Validator %s has a withdrawable epoch of %d while the expected is %d. Dissolving...", validatorFromState.Index, validatorFromState.WithdrawableEpoch, beacon.FarFutureEpoch)
				t.dissolveMegapoolValidator(validator)
			}
			// Exit epoch should be FAR_FUTURE_EPOCH
			if validatorFromState.ExitEpoch != beacon.FarFutureEpoch {
				t.log.Printlnf("Validator %s has an exit epoch of %d while the expected is %d. Dissolving...", validatorFromState.Index, validatorFromState.ExitEpoch, beacon.FarFutureEpoch)
				t.dissolveMegapoolValidator(validator)
			}
			// Slashed should be false
			if validatorFromState.Slashed {
				t.log.Printlnf("Validator %s is slashed while the expected is false. Dissolving...", validatorFromState.Index)
				t.dissolveMegapoolValidator(validator)
			}
			// Effective balance should be less than 32 ETH
			if validatorFromState.EffectiveBalance >= 32000000000 {
				t.log.Printlnf("Validator %s has an effective balance of %d while the expected is less than 32 ETH. Dissolving...", validatorFromState.Index, validatorFromState.EffectiveBalance)
				t.dissolveMegapoolValidator(validator)
			}
			// Activation eligibility epoch should be FAR_FUTURE_EPOCH
			if validatorFromState.ActivationEligibilityEpoch != beacon.FarFutureEpoch {
				t.log.Printlnf("Validator %s has an activation eligibility epoch of %d while the expected is %d. Dissolving...", validatorFromState.Index, validatorFromState.ActivationEligibilityEpoch, beacon.FarFutureEpoch)
				t.dissolveMegapoolValidator(validator)
			}
			// Activation epoch should be FAR_FUTURE_EPOCH
			if validatorFromState.ActivationEpoch != beacon.FarFutureEpoch {
				t.log.Printlnf("Validator %s has an activation epoch of %d while the expected is %d. Dissolving...", validatorFromState.Index, validatorFromState.ActivationEpoch, beacon.FarFutureEpoch)
				t.dissolveMegapoolValidator(validator)
			}
		}

	}
	return nil
}

func (t *Task) dissolveMegapoolValidator(validator megapool.MegapoolValidatorInfo) {
	// Log
	t.log.Printlnf("Dissolving megapool validator ID: %d from megapool %s...", validator.ValidatorId, validator.MegapoolAddress)

	// Get transactor
	opts, err := t.w.GetNodeAccountTransactor()
	if err != nil {
		t.log.Printlnf("error getting the node account transactor: %v", err)
		return
	}

	beaconState, slotTimestamp, err := services.GetHeadBeaconState(t.bc, t.rp.Client)
	if err != nil {
		t.log.Printlnf("error getting the head beacon state: %v", err)
		return
	}

	validatorProof, slotProof, err := services.GetValidatorProofFromState(t.bc, types.ValidatorPubkey(validator.Pubkey), beaconState)
	if err != nil {
		t.log.Printlnf("error getting validator proof: %v", err)
		return
	}

	// Get the gas limit
	gasLimits, err := services.EstimateMegapoolDissolveWithProofGas(t.rp, validator.MegapoolAddress, validator.ValidatorId, slotTimestamp, validatorProof, slotProof, opts)
	if err != nil {
		t.log.Printlnf("error estimating the gas required to dissolve the validator: %v", err)
		return
	}

	// Print the gas info
	maxFee := utils.GetWatchtowerMaxFee(t.cfg).ToWei()
	if !gasLimits.PrintAndCheck(false, units.NewGwei(0), &t.log, maxFee, 0) {
		return
	}

	// Set the gas settings
	opts.GasFeeCap = maxFee.BigInt()
	opts.GasTipCap = utils.GetWatchtowerPrioFee(t.cfg).ToWei().BigInt()
	opts.GasLimit = gasLimits.Safe

	// Dissolve
	tx, err := services.DissolveMegapoolWithProof(t.rp, validator.MegapoolAddress, validator.ValidatorId, slotTimestamp, validatorProof, slotProof, opts)
	if err != nil {
		t.log.Printlnf("error dissolving the validator: %v", err)
		return
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.cfg, tx.Hash(), t.rp.Client, &t.log)
	if err != nil {
		t.log.Printlnf("error waiting for the transaction to be included in a block: %v", err)
		return
	}

	// Log
	t.log.Printlnf("Successfully dissolved megapool validator ID: %s from megapool %s. (Invalid credentials)", validator.ValidatorId, validator.MegapoolAddress)
}
