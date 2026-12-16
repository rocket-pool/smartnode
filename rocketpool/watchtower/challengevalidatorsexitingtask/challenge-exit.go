package challengevalidatorsexitingtask

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	gethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/settings/protocol"
	"github.com/rocket-pool/smartnode/bindings/transactions"
	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/utils"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/flashbots"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
)

type Task struct {
	c   *cli.Command
	log log.ColorLogger
	gas rpgas.Policy

	task.Services
	task.Cooldown
}

var _ task.Task = (*Task)(nil)

const challengeValidatorsExitingColor = color.FgHiBlue

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(challengeValidatorsExitingColor)
	// Get services
	s, err := task.LoadServices(c)
	if err != nil {
		return err
	}

	// Get the beacon client
	*t = Task{
		Services: s,
		Cooldown: task.Cooldown{Duration: new(5 * time.Second)},
		c:        c,
		log:      logger,
		gas:      utils.WatchtowerGas{Cfg: s.Cfg},
	}
	return nil
}

// Flag validators exiting that didn't notify the exit
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Wait for eth client to sync
	if err := services.WaitEthClientSynced(t.c, true); err != nil {
		return err
	}
	// Log
	t.log.Println("Challenging validators exiting without a notification...")

	// Dissolve validators
	err := t.challengeValidatorsExiting(state)
	if err != nil {
		return err
	}

	return nil
}

// Get megapool validators that can be challenged for exiting without a notification
func (t *Task) challengeValidatorsExiting(state *state.NetworkStateIndex) error {

	// Calculate the current epoch based on state.BeaconSlotNumber
	currentSlot := state.BeaconSlotNumber
	currentEpoch := currentSlot / state.BeaconConfig.SlotsPerEpoch

	batchSize := 20 // TODO: Fetch from contract
	notifyThresholdInEpochs, err := protocol.GetNotifyThreshold(t.RP, nil)
	if err != nil {
		return fmt.Errorf("error getting notify threshold: %w", err)
	}

	challengeMegapoolAddressToIds := make(map[common.Address][]uint32)
	batched := 0
	for _, validator := range state.MegapoolValidators {
		if batched >= batchSize {
			t.log.Printlnf("Batched %d validators, exiting...", batched)
			break
		}
		if validator.ValidatorInfo.Staked && !validator.ValidatorInfo.Exited && !validator.ValidatorInfo.Exiting && !validator.ValidatorInfo.Locked {
			validatorFromState := state.MegapoolValidatorDetails[types.ValidatorPubkey(validator.Pubkey)]

			if validatorFromState.WithdrawableEpoch-notifyThresholdInEpochs <= currentEpoch {
				t.log.Printlnf("Validator %s has an withdrawable epoch %d which is past the notify threshold... Challenging", validatorFromState.Index, validatorFromState.WithdrawableEpoch)
				batched++
				challengeMegapoolAddressToIds[validator.MegapoolAddress] = append(challengeMegapoolAddressToIds[validator.MegapoolAddress], validator.ValidatorId)
			}

		}
	}
	if batched > 0 {
		t.log.Printlnf("Challenging %d validators exiting without a notification...", batched)

		// Get the transactor
		opts, err := t.Wallet.GetNodeAccountTransactor()
		if err != nil {
			return fmt.Errorf("error getting transactor: %w", err)
		}

		exitChallenges := []megapool.ExitChallenge{}

		// Iterate over the megapools creating the challenge exit objects
		for megapoolAddress := range challengeMegapoolAddressToIds {

			// Create the challenge exit
			validatorIds := challengeMegapoolAddressToIds[megapoolAddress]
			exitChallenge := megapool.ExitChallenge{
				Megapool:     megapoolAddress,
				ValidatorIds: validatorIds,
			}
			exitChallenges = append(exitChallenges, exitChallenge)
		}

		// Challenge the validators
		gasLimits, err := megapool.EstimateChallengeExitGas(t.RP, exitChallenges, opts)
		if err != nil {
			return fmt.Errorf("error calling estimate challenge exit: %w", err)
		}

		// Set the gas settings
		if ok, err := t.gas.Apply(opts, gasLimits, &t.log); err != nil || !ok {
			return err
		}

		// Prefer a private bundle, with public fallback only when no relay is available.
		tx, bundled, err := t.submitExitChallenges(exitChallenges, opts)
		if err != nil {
			return err
		}
		if bundled {
			t.log.Printlnf("Exit challenge bundle included: %s", tx.Hash())
		} else if err := transactions.PrintAndWaitForTransaction(t.Cfg, tx.Hash(), t.EC, &t.log); err != nil {
			return err
		}

		t.log.Printlnf("Challenged %d validators exiting", batched)

	}

	return nil
}

// submitExitChallenges signs locally and submits a one-transaction bundle.
// The second result is true once the bundle has been included. A missing relay
// or DNS failure during submission permits a local public fallback.
func (t *Task) submitExitChallenges(exitChallenges []megapool.ExitChallenge, opts *bind.TransactOpts) (*gethtypes.Transaction, bool, error) {
	if opts.NoSend {
		return nil, false, fmt.Errorf("cannot submit exit challenges with transaction submission disabled")
	}
	parent := opts.Context
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, flashbots.DefaultSubmissionTimeout)
	defer cancel()

	// Build and sign without broadcasting through the contract client.
	privateOpts := *opts
	privateOpts.NoSend = true
	privateOpts.Context = ctx
	tx, err := megapool.ChallengeExit(t.RP, exitChallenges, &privateOpts)
	if err != nil {
		return nil, false, err
	}
	submitLocally := func(reason string) (*gethtypes.Transaction, bool, error) {
		t.log.Printlnf("%s; submitting the exit challenge through the local execution client", reason)
		if err := t.EC.SendTransaction(parent, tx); err != nil {
			return nil, false, err
		}
		return tx, false, nil
	}

	relayURL := t.Cfg.Smartnode.GetFlashbotsRelayUrl()
	if relayURL == "" {
		return submitLocally(fmt.Sprintf("flashbotsRelayUrl is not configured for network %s", t.Cfg.GetNetwork()))
	}

	t.log.Printlnf("Submitting exit challenge transaction %s as a private bundle...", tx.Hash())
	included, err := flashbots.SubmitBundleAndWait(ctx, nil, t.EC, relayURL, []*gethtypes.Transaction{tx}, flashbots.DefaultBundleBlockCount)
	if err != nil {
		if errors.Is(err, flashbots.ErrRelayUnavailable) {
			return submitLocally(flashbots.ErrRelayUnavailable.Error())
		}
		return nil, false, fmt.Errorf("error submitting exit challenge bundle: %w", err)
	}
	if !included {
		return nil, false, fmt.Errorf("exit challenge bundle for transaction %s was not included", tx.Hash())
	}

	// Bundle inclusion checks receipt availability; also require successful execution.
	receipt, err := t.EC.TransactionReceipt(ctx, tx.Hash())
	if err != nil {
		return nil, false, fmt.Errorf("error checking exit challenge receipt: %w", err)
	}
	if receipt == nil || receipt.Status != gethtypes.ReceiptStatusSuccessful {
		return nil, false, fmt.Errorf("exit challenge transaction %s failed", tx.Hash())
	}
	return tx, true, nil
}
