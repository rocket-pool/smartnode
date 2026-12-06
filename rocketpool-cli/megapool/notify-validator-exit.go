package megapool

import (
	"fmt"
	"sort"

	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/prompt"
	"github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/types/api"
)

const FarFutureEpoch uint64 = 0xffffffffffffffff

func getExitedValidators() ([]uint64, bool, error) {

	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return nil, false, err
	}
	defer rp.Close()
	fmt.Println("Loading megapool validators at the beacon head...")
	status, err := rp.MegapoolStatus(false)
	if err != nil {
		return nil, false, err
	}

	activeValidators := []api.MegapoolValidatorDetails{}

	for _, validator := range status.Megapool.Validators {
		if !validator.Activated || validator.Exiting || validator.Exited {
			continue
		}
		if !validator.BeaconStatus.Exists {
			continue
		}
		if validator.BeaconStatus.ExitEpoch == FarFutureEpoch {
			continue
		}
		if validator.BeaconStatus.WithdrawableEpoch == FarFutureEpoch {
			continue
		}
		activeValidators = append(activeValidators, validator)
	}
	if len(activeValidators) == 0 {
		fmt.Println("No validators are ready to notify exit.")
		fmt.Println("A validator is listed once its exit_epoch and withdrawable_epoch are set at the beacon head.")
		return nil, false, nil
	}

	sort.Sort(ByIndex(activeValidators))
	fmt.Println("The following validators can have their exit notified:")
	for _, v := range activeValidators {
		fmt.Printf(
			"ID: %d - Index: %d - exit_epoch: %d - withdrawable_epoch: %d - Pubkey: 0x%s\n",
			v.ValidatorId, v.ValidatorIndex,
			v.BeaconStatus.ExitEpoch, v.BeaconStatus.WithdrawableEpoch,
			v.PubKey.String(),
		)
	}
	fmt.Println()

	for {
		response := prompt.Prompt(
			"Enter the validator ids to notify (comma-separated):",
			`^\s*\d+\s*(,\s*\d+\s*)*$`,
			"Please enter one or more validator ids, separated by commas",
		)
		ids, err := selectListedValidatorIDs(activeValidators, response, "notified")
		if err != nil {
			fmt.Println(err.Error())
			fmt.Println()
			continue
		}
		return ids, true, nil
	}
}

func notifyValidatorExit(validatorIds []uint64, yes bool) error {

	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return err
	}
	defer rp.Close()

	var gasLimits gaslimit.Limits
	for _, validatorId := range validatorIds {
		fmt.Printf("Checking whether validator id %d can be notified...\n", validatorId)
		response, err := rp.CanNotifyValidatorExit(validatorId)
		if err != nil {
			return fmt.Errorf("could not check notify-validator-exit for id %d: %w", validatorId, err)
		}
		if !response.CanExit {
			fmt.Printf("Cannot notify the exit of validator id %d.\n", validatorId)
			if response.InvalidStatus {
				fmt.Println("  The validator is not in a staked state.")
			}
			if response.AlreadyExiting {
				fmt.Println("  Exit has already been notified for this validator.")
			}
			if response.AlreadyExited {
				fmt.Println("  The validator has already been fully exited on the megapool.")
			}
			if response.ExitNotReady {
				fmt.Println("  The validator exit is not yet visible in the beacon state available for the proof.")
			}
			return fmt.Errorf("cannot notify exit of validator id %d", validatorId)
		}
		gasLimits = gasLimits.Add(response.GasLimits)
	}

	// Assign max fees once for the whole list. Each submission estimates its own gas.
	err = gas.AssignMaxFeeAndLimit(gasLimits, rp, yes)
	if err != nil {
		return err
	}

	// Prompt for confirmation
	if len(validatorIds) == 1 {
		if prompt.Declined(yes, "Are you sure you want to notify the exit of validator id %d?", validatorIds[0]) {
			fmt.Println("Cancelled.")
			return nil
		}
	} else if prompt.Declined(yes, "Are you sure you want to notify the exits of validator ids %s?", formatValidatorIDs(validatorIds)) {
		fmt.Println("Cancelled.")
		return nil
	}

	for _, validatorId := range validatorIds {
		fmt.Printf("Submitting notify-exit for validator id %d ...\n", validatorId)
		resp, err := rp.NotifyValidatorExit(validatorId)
		if err != nil {
			return fmt.Errorf("notify-validator-exit failed for id %d: %w", validatorId, err)
		}

		fmt.Printf("Notifying validator exit...\n")
		cliutils.PrintTransactionHash(rp, resp.TxHash)
		if _, err = rp.WaitForTransaction(resp.TxHash); err != nil {
			return err
		}
		fmt.Printf("Successfully notified the exit of validator id %d.\n", validatorId)
	}
	return nil

}
