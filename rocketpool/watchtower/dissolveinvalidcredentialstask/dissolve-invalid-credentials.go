package dissolveinvalidcredentialstask

import (
	"bytes"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"
	"github.com/rocket-pool/smartnode/shared/services/beacon"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/bindings/types"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Dissolve timed out minipools task
type Task struct {
	task.Services
	task.Cooldown
}

// Create dissolve timed out megapool validators task
const dissolveInvalidCredentialsColor = color.FgHiRed

var logger = log.NewTaskLogger(dissolveInvalidCredentialsColor, "dissolve-invalid-credentials")

func New(s *task.Services) task.Task {
	return &Task{Services: *s}
}

// Dissolve timed out megapool validators
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Log
	logger.Println("Checking for invalid info on megapool validators to dissolve...")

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
			validatorFromState, err := t.BC.GetValidatorStatus(types.ValidatorPubkey(validator.Pubkey), nil)
			if err != nil {
				pubkey := types.BytesToValidatorPubkey(validator.Pubkey).String()
				logger.Errorlnf("error getting the beacon state for validator 0x%s on megapool %s: %s", pubkey, validator.MegapoolAddress, err)
				continue
			}
			if !validatorFromState.Exists {
				continue
			}
			if !bytes.Equal(validatorFromState.WithdrawalCredentials.Bytes(), expectedWithdrawalAddress.Bytes()) {
				logger.Printlnf("Validator %s has an invalid credential %s while the expected is %s. Dissolving...", validatorFromState.Index, validatorFromState.WithdrawalCredentials, expectedWithdrawalAddress.Bytes())
				t.dissolveMegapoolValidator(validator)
			}
			// Withdrawable epoch should be FAR_FUTURE_EPOCH
			if validatorFromState.WithdrawableEpoch != beacon.FarFutureEpoch {
				logger.Printlnf("Validator %s has a withdrawable epoch of %d while the expected is %d. Dissolving...", validatorFromState.Index, validatorFromState.WithdrawableEpoch, beacon.FarFutureEpoch)
				t.dissolveMegapoolValidator(validator)
			}
			// Exit epoch should be FAR_FUTURE_EPOCH
			if validatorFromState.ExitEpoch != beacon.FarFutureEpoch {
				logger.Printlnf("Validator %s has an exit epoch of %d while the expected is %d. Dissolving...", validatorFromState.Index, validatorFromState.ExitEpoch, beacon.FarFutureEpoch)
				t.dissolveMegapoolValidator(validator)
			}
			// Slashed should be false
			if validatorFromState.Slashed {
				logger.Printlnf("Validator %s is slashed while the expected is false. Dissolving...", validatorFromState.Index)
				t.dissolveMegapoolValidator(validator)
			}
			// Effective balance should be less than 32 ETH
			if validatorFromState.EffectiveBalance >= 32000000000 {
				logger.Printlnf("Validator %s has an effective balance of %d while the expected is less than 32 ETH. Dissolving...", validatorFromState.Index, validatorFromState.EffectiveBalance)
				t.dissolveMegapoolValidator(validator)
			}
			// Activation eligibility epoch should be FAR_FUTURE_EPOCH
			if validatorFromState.ActivationEligibilityEpoch != beacon.FarFutureEpoch {
				logger.Printlnf("Validator %s has an activation eligibility epoch of %d while the expected is %d. Dissolving...", validatorFromState.Index, validatorFromState.ActivationEligibilityEpoch, beacon.FarFutureEpoch)
				t.dissolveMegapoolValidator(validator)
			}
			// Activation epoch should be FAR_FUTURE_EPOCH
			if validatorFromState.ActivationEpoch != beacon.FarFutureEpoch {
				logger.Printlnf("Validator %s has an activation epoch of %d while the expected is %d. Dissolving...", validatorFromState.Index, validatorFromState.ActivationEpoch, beacon.FarFutureEpoch)
				t.dissolveMegapoolValidator(validator)
			}
		}

	}
	return nil
}

func (t *Task) dissolveMegapoolValidator(validator megapool.MegapoolValidatorInfo) {
	// Log
	logger.Printlnf("Dissolving megapool validator ID: %d from megapool %s...", validator.ValidatorId, validator.MegapoolAddress)

	beaconState, slotTimestamp, err := services.GetHeadBeaconState(t.BC, t.RP.Client)
	if err != nil {
		logger.Errorlnf("error getting the head beacon state: %v", err)
		return
	}

	validatorProof, slotProof, err := services.GetValidatorProofFromState(t.BC, types.ValidatorPubkey(validator.Pubkey), beaconState)
	if err != nil {
		logger.Errorlnf("error getting validator proof: %v", err)
		return
	}

	sent, err := t.Transact(&logger, "dissolve the validator",
		func(opts *bind.TransactOpts) (gaslimit.Limits, error) {
			return services.EstimateMegapoolDissolveWithProofGas(t.RP, validator.MegapoolAddress, validator.ValidatorId, slotTimestamp, validatorProof, slotProof, opts)
		},
		func(opts *bind.TransactOpts) (common.Hash, error) {
			return task.TxHash(services.DissolveMegapoolWithProof(t.RP, validator.MegapoolAddress, validator.ValidatorId, slotTimestamp, validatorProof, slotProof, opts))
		})
	if err != nil {
		logger.Println(err)
		return
	}
	if !sent {
		return
	}

	// Log
	logger.Printlnf("Successfully dissolved megapool validator ID: %d from megapool %s. (Invalid credentials)", validator.ValidatorId, validator.MegapoolAddress)
}
