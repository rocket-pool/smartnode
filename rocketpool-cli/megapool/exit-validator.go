package megapool

import (
	"fmt"
	"sort"
	"strings"

	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/color"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/prompt"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/types/api"
)

type ByIndex []api.MegapoolValidatorDetails

func (a ByIndex) Len() int           { return len(a) }
func (a ByIndex) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ByIndex) Less(i, j int) bool { return a[i].ValidatorIndex < a[j].ValidatorIndex }

func getExitableValidators() ([]uint64, bool, error) {
	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return nil, false, err
	}
	defer rp.Close()

	// Get Megapool status
	status, err := rp.MegapoolStatus(false)
	if err != nil {
		return nil, false, err
	}

	activeValidators := []api.MegapoolValidatorDetails{}
	exitingValidators := []api.MegapoolValidatorDetails{}

	// Voluntary exits require activation_epoch + SHARD_COMMITTEE_PERIOD.
	shardCommitteePeriod := status.ShardCommitteePeriod
	if shardCommitteePeriod == 0 {
		shardCommitteePeriod = 256
	}

	for _, validator := range status.Megapool.Validators {
		if validator.Activated && !validator.Exiting && !validator.Exited && validator.BeaconStatus.Status != beacon.ValidatorState_ActiveExiting {
			// Check if validator is old enough to exit
			earliestExitEpoch := validator.BeaconStatus.ActivationEpoch + shardCommitteePeriod
			if status.BeaconHead.Epoch >= earliestExitEpoch {
				activeValidators = append(activeValidators, validator)
			}
		}
		if validator.BeaconStatus.Status == beacon.ValidatorState_ActiveExiting {
			exitingValidators = append(exitingValidators, validator)
		}
	}

	// Print exiting validators
	if len(exitingValidators) > 0 {
		sort.Sort(ByIndex(exitingValidators))
		fmt.Println("The following validators are still active and have already received their exit request on the Beacon Chain:")
		for _, v := range exitingValidators {
			fmt.Printf("ID %d: - Index %d Pubkey: 0x%s\n", v.ValidatorId, v.ValidatorIndex, v.PubKey.String())
		}
		fmt.Println()
	}
	if len(activeValidators) == 0 {
		fmt.Println("No validators can be exited at the moment")
		return nil, false, nil
	}

	sort.Sort(ByIndex(activeValidators))
	fmt.Println("The following validators can be exited:")
	for _, v := range activeValidators {
		fmt.Printf("ID: %d - Index: %d Pubkey: 0x%s\n", v.ValidatorId, v.ValidatorIndex, v.PubKey.String())
	}
	fmt.Println()

	for {
		response := prompt.Prompt(
			"Enter the validator ids to exit (comma-separated):",
			`^\s*\d+\s*(,\s*\d+\s*)*$`,
			"Please enter one or more validator ids, separated by commas",
		)
		ids, err := selectExitableValidatorIDs(activeValidators, response)
		if err != nil {
			fmt.Println(err.Error())
			fmt.Println()
			continue
		}
		return ids, true, nil
	}
}

func selectExitableValidatorIDs(active []api.MegapoolValidatorDetails, input string) ([]uint64, error) {
	return selectListedValidatorIDs(active, input, "exited")
}

// selectListedValidatorIDs parses a comma-separated id list and rejects any id
// that is not in active. action is the past-tense verb used in the error.
func selectListedValidatorIDs(active []api.MegapoolValidatorDetails, input string, action string) ([]uint64, error) {
	ids, err := parseValidatorIDList(input)
	if err != nil {
		return nil, err
	}
	eligible := make(map[uint64]struct{}, len(active))
	for _, validator := range active {
		eligible[uint64(validator.ValidatorId)] = struct{}{}
	}
	var missing []uint64
	for _, id := range ids {
		if _, ok := eligible[id]; !ok {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return ids, nil
	}
	label := "Validator id"
	if len(missing) != 1 {
		label = "Validator ids"
	}
	return nil, fmt.Errorf("%s %s cannot be %s. Choose from the ids listed above.", label, formatValidatorIDs(missing), action)
}

// parseValidatorIDList parses a single validator id or a comma-separated list.
// Validator ids are uint32 values and may be 0. Repeated ids are rejected.
func parseValidatorIDList(value string) ([]uint64, error) {
	parts := strings.Split(value, ",")
	ids := make([]uint64, 0, len(parts))
	seen := make(map[uint64]struct{}, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("Invalid validator-id '%s'", value)
		}
		id32, err := cliutils.ValidateUint32("validator-id", part)
		if err != nil {
			return nil, err
		}
		id := uint64(id32)
		if _, ok := seen[id]; ok {
			return nil, fmt.Errorf("Invalid validator-id '%s' - validator id %d is listed more than once", value, id)
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}

func formatValidatorIDs(ids []uint64) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = fmt.Sprintf("%d", id)
	}
	return strings.Join(parts, ", ")
}

func exitValidator(validatorIds []uint64, yes bool) error {

	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return err
	}
	defer rp.Close()

	for _, validatorId := range validatorIds {
		response, err := rp.CanExitValidator(validatorId)
		if err != nil {
			return fmt.Errorf("error checking validator id %d: %w", validatorId, err)
		}
		if !response.CanExit {
			return fmt.Errorf("validator id %d cannot be exited because it is not staked", validatorId)
		}
	}

	// Show a warning message
	color.YellowPrintln("NOTE:")
	color.YellowPrintln("You are about to exit one or more validators. This tells each validator to stop all activities on the Beacon Chain.")
	color.YellowPrintln("Please continue to run your validators until each one you've exited has been processed by the exit queue.")
	color.YellowPrintln("You can watch their progress on the https://beaconcha.in explorer.")
	color.YellowPrintln("Your funds will be locked on the Beacon Chain until they've been withdrawn, which will happen automatically (this may take a few days).")
	color.YellowPrintln("Once your funds have been withdrawn, you can run `rocketpool megapool notify-validator-exit` to distribute them to your withdrawal address.")
	fmt.Println()

	// Prompt for confirmation
	label := "validator id"
	if len(validatorIds) != 1 {
		label = "validator ids"
	}
	if prompt.Declined(yes, "Are you sure you want to EXIT %s %s?", label, formatValidatorIDs(validatorIds)) {
		fmt.Println("Cancelled.")
		return nil
	}

	for _, validatorId := range validatorIds {
		fmt.Printf("Requesting exit for validator id %d...\n", validatorId)
		if _, err = rp.ExitValidator(validatorId); err != nil {
			return fmt.Errorf("error exiting validator id %d: %w", validatorId, err)
		}
		fmt.Printf("Successfully requested to exit validator id %d.\n", validatorId)
	}
	return nil

}
