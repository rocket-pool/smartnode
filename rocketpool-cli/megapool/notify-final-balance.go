package megapool

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/color"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/prompt"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/types/api"
)

// finalBalanceTarget is one megapool validator selected for a final balance proof.
// index is the beacon validator index when it is known; slot is the withdrawal slot, or 0 to let the node find it.
type finalBalanceTarget struct {
	id    uint64
	index uint64
	slot  uint64
}

func getNotifiableValidators() ([]finalBalanceTarget, bool, error) {

	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return nil, false, err
	}
	defer rp.Close()
	// Get megapool status at the beacon head
	fmt.Println("Loading megapool validators at the beacon head...")
	status, err := rp.MegapoolStatus(false)
	if err != nil {
		return nil, false, err
	}

	readyValidators := []api.MegapoolValidatorDetails{}
	pendingValidators := []api.MegapoolValidatorDetails{}
	// Beacon exit started, but notify-validator-exit has not been submitted yet.
	needsExitNotify := []api.MegapoolValidatorDetails{}

	for _, validator := range status.Megapool.Validators {
		if validator.Exited {
			continue
		}
		if validator.Exiting {
			if beacon.HasFinalBalanceWithdrawal(validator.BeaconStatus) {
				readyValidators = append(readyValidators, validator)
			} else {
				pendingValidators = append(pendingValidators, validator)
			}
			continue
		}
		// Exit is visible on the beacon head but not yet recorded on the megapool.
		if validator.Activated &&
			validator.BeaconStatus.Exists &&
			validator.BeaconStatus.ExitEpoch != 0 &&
			validator.BeaconStatus.ExitEpoch != FarFutureEpoch {
			needsExitNotify = append(needsExitNotify, validator)
		}
	}
	if len(readyValidators) == 0 {
		fmt.Println("No validators at the state where the full withdrawal can be proved.")
		printPendingFinalBalanceValidators(pendingValidators, needsExitNotify, status)
		return nil, false, nil
	}

	sort.Sort(ByIndex(readyValidators))
	fmt.Println("The following validators can have their final balance notified:")
	for _, v := range readyValidators {
		fmt.Printf("ID: %d - Index: %d - Pubkey: 0x%s\n", v.ValidatorId, v.ValidatorIndex, v.PubKey.String())
	}
	fmt.Println()

	for {
		response := prompt.Prompt(
			"Enter the validator ids to notify (comma-separated):",
			`^\s*\d+\s*(,\s*\d+\s*)*$`,
			"Please enter one or more validator ids, separated by commas",
		)
		ids, err := selectListedValidatorIDs(readyValidators, response, "notified")
		if err != nil {
			fmt.Println(err.Error())
			fmt.Println()
			continue
		}
		return finalBalanceTargets(readyValidators, ids), true, nil
	}
}

func finalBalanceTargets(ready []api.MegapoolValidatorDetails, ids []uint64) []finalBalanceTarget {
	byID := make(map[uint64]api.MegapoolValidatorDetails, len(ready))
	for _, validator := range ready {
		byID[uint64(validator.ValidatorId)] = validator
	}
	targets := make([]finalBalanceTarget, len(ids))
	for i, id := range ids {
		targets[i] = finalBalanceTarget{id: id, index: byID[id].ValidatorIndex}
	}
	return targets
}

func printPendingFinalBalanceValidators(pending, needsExitNotify []api.MegapoolValidatorDetails, status api.MegapoolStatusResponse) {
	currentEpoch := status.BeaconHead.Epoch
	secondsPerEpoch := status.SecondsPerEpoch
	if secondsPerEpoch == 0 {
		secondsPerEpoch = 384
	}

	if len(pending) == 0 && len(needsExitNotify) == 0 {
		fmt.Println("There are also no megapool validators currently exiting on the beacon head.")
		fmt.Println("A final balance proof can only be submitted after:")
		fmt.Println("  1. the validator has exited on the beacon chain")
		fmt.Println("  2. notify-validator-exit has been run")
		fmt.Println("  3. the validator reaches beacon status withdrawal_done (full balance withdrawn)")
		return
	}

	if len(needsExitNotify) > 0 {
		sort.Sort(ByIndex(needsExitNotify))
		fmt.Printf("The following %d validator(s) have an exit visible on the beacon head but still need notify-validator-exit first:\n", len(needsExitNotify))
		fmt.Println()
		for _, v := range needsExitNotify {
			printPendingFinalBalanceValidator(v, currentEpoch, secondsPerEpoch)
		}
		fmt.Println("Run: rocketpool megapool notify-validator-exit")
		fmt.Println()
	}

	if len(pending) > 0 {
		sort.Sort(ByIndex(pending))
		fmt.Printf("The following %d validator(s) are exiting on the megapool but not yet fully withdrawn (head epoch %d):\n", len(pending), currentEpoch)
		fmt.Println()
		for _, v := range pending {
			printPendingFinalBalanceValidator(v, currentEpoch, secondsPerEpoch)
		}
	}

	fmt.Println("A final balance proof can only be submitted once beacon status is withdrawal_done.")
	fmt.Println("After withdrawable_epoch, the beacon chain still needs to process the full withdrawal (sweep); that can take additional time beyond the estimate above.")
}

func printPendingFinalBalanceValidator(v api.MegapoolValidatorDetails, currentEpoch, secondsPerEpoch uint64) {
	bs := v.BeaconStatus
	fmt.Printf("  ID %d - Index %d - status: %s\n", v.ValidatorId, v.ValidatorIndex, bs.Status)

	exitEpoch := bs.ExitEpoch
	withdrawableEpoch := bs.WithdrawableEpoch
	if withdrawableEpoch == 0 || withdrawableEpoch == FarFutureEpoch {
		// Prefer the megapool-recorded withdrawable epoch if beacon still reports FAR_FUTURE.
		if v.WithdrawableEpoch != 0 && v.WithdrawableEpoch != FarFutureEpoch {
			withdrawableEpoch = v.WithdrawableEpoch
		}
	}

	if exitEpoch != 0 && exitEpoch != FarFutureEpoch {
		fmt.Printf("    exit_epoch:          %d%s\n", exitEpoch, epochTimingSuffix(exitEpoch, currentEpoch, secondsPerEpoch))
	} else {
		fmt.Printf("    exit_epoch:          not yet set on beacon head\n")
	}

	if withdrawableEpoch != 0 && withdrawableEpoch != FarFutureEpoch {
		fmt.Printf("    withdrawable_epoch:  %d%s\n", withdrawableEpoch, epochTimingSuffix(withdrawableEpoch, currentEpoch, secondsPerEpoch))
		if currentEpoch >= withdrawableEpoch {
			fmt.Printf("    note:                %s\n", beacon.FinalBalanceSweepNote(bs))
		}
	} else {
		fmt.Printf("    withdrawable_epoch:  not yet set on beacon head\n")
	}
	fmt.Println()
}

// formatDaysHours formats a duration as a "Xd Yh" string. Sub-hour values are
// rendered in minutes; sub-minute values fall back to "<1m".
func formatDaysHours(d time.Duration) string {
	totalSeconds := int64(d.Seconds())
	if totalSeconds < 60 {
		return "<1m"
	}
	const secondsPerHour = 3600
	const secondsPerDay = 24 * secondsPerHour
	days := totalSeconds / secondsPerDay
	hours := (totalSeconds % secondsPerDay) / secondsPerHour
	if days > 0 {
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	}
	minutes := totalSeconds / 60
	return fmt.Sprintf("%dm", minutes)
}

func epochTimingSuffix(targetEpoch, currentEpoch, secondsPerEpoch uint64) string {
	if targetEpoch <= currentEpoch {
		return " (reached)"
	}
	remaining := targetEpoch - currentEpoch
	wait := formatDaysHours(time.Duration(remaining*secondsPerEpoch) * time.Second)
	return fmt.Sprintf(" (in %d epochs, ~%s)", remaining, wait)
}

func notifyFinalBalance(targets []finalBalanceTarget, slot uint64, yes bool, noSend bool) error {

	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return err
	}
	defer rp.Close()

	// Get the config
	cfg, _, err := rp.LoadConfig()
	if err != nil {
		return fmt.Errorf("Error loading configuration: %w", err)
	}

	targets, err = assignWithdrawalSlots(targets, slot, cfg)
	if err != nil {
		return err
	}

	color.YellowPrintln("Fetching the beacon state to craft a final balance proof. This process can take several minutes and is CPU and memory intensive.")
	fmt.Println()

	var gasLimits gaslimit.Limits
	for _, target := range targets {
		fmt.Printf("Checking whether validator id %d can have its final balance notified...\n", target.id)
		response, err := rp.CanNotifyFinalBalance(target.id, target.slot)
		if err != nil {
			return fmt.Errorf("could not check notify-final-balance for id %d: %w", target.id, err)
		}
		if response.AlreadyExited {
			return fmt.Errorf("cannot notify the final balance of validator id %d: its final balance was already notified", target.id)
		}
		if response.InvalidStatus {
			return fmt.Errorf("cannot notify the final balance of validator id %d: it is not exiting on the megapool (run notify-validator-exit first)", target.id)
		}
		if !response.CanExit {
			return fmt.Errorf("cannot notify the final balance of validator id %d", target.id)
		}
		gasLimits = gasLimits.Add(response.GasLimits)
	}

	// Assign max fees once for the whole list. Each submission estimates its own gas.
	err = gas.AssignMaxFeeAndLimit(gasLimits, rp, yes)
	if err != nil {
		return err
	}

	ids := make([]uint64, len(targets))
	for i, target := range targets {
		ids[i] = target.id
	}
	if !confirmFinalBalance(ids, yes, noSend) {
		fmt.Println("Cancelled.")
		return nil
	}

	for _, target := range targets {
		fmt.Printf("Submitting final balance notification for validator id %d...\n", target.id)
		resp, err := rp.NotifyFinalBalance(target.id, target.slot, noSend)
		if err != nil {
			return fmt.Errorf("notify-final-balance failed for id %d: %w", target.id, err)
		}
		if noSend {
			if resp.SignedTx == "" {
				return fmt.Errorf("The node did not return a signed transaction for validator id %d.", target.id)
			}
			fmt.Printf("Signed transaction for validator id %d (not submitted):\n", target.id)
			fmt.Println(resp.SignedTx)
			continue
		}

		fmt.Printf("Notifying validator final balance...\n")
		cliutils.PrintTransactionHash(rp, resp.TxHash)
		if _, err = rp.WaitForTransaction(resp.TxHash); err != nil {
			return err
		}
		fmt.Printf("Successfully notified final balance for validator id %d.\n", target.id)
	}
	return nil

}

// assignWithdrawalSlots copies an explicit slot onto every target. When slot is 0,
// the caller may enter one slot per validator; otherwise each proof search finds its own slot.
func assignWithdrawalSlots(targets []finalBalanceTarget, slot uint64, cfg *config.RocketPoolConfig) ([]finalBalanceTarget, error) {
	if slot != 0 {
		for i := range targets {
			targets[i].slot = slot
		}
		return targets, nil
	}

	if len(targets) == 1 {
		fmt.Println("The Smart Node needs to find the slot containing the validator withdrawal. This may take a while. You can speed up the final balance proof generation by submitting the withdrawal slot for your validator.")
	} else {
		fmt.Println("The Smart Node needs to find the slot containing each validator withdrawal. This may take a while. You can speed up the final balance proof generation by submitting the withdrawal slot for each validator.")
	}
	fmt.Println()

	for _, target := range targets {
		if target.index == 0 {
			continue
		}
		beaconChainUrl := getBeaconChainURL(target.index, cfg)
		if beaconChainUrl == "" {
			continue
		}
		fmt.Printf("The withdrawal slot for validator ID: %d can be found under the 'Consensus Layer' tab on this page: %s\n", target.id, beaconChainUrl)
		fmt.Println()
	}

	if len(targets) == 1 {
		if !prompt.Confirm("Would you like to manually input the withdrawal slot?") {
			return targets, nil
		}
	} else if !prompt.Confirm("Would you like to manually input the withdrawal slot for each validator?") {
		return targets, nil
	}

	for i, target := range targets {
		promptText := "Please enter the withdrawal slot:"
		if len(targets) != 1 {
			promptText = fmt.Sprintf("Please enter the withdrawal slot for validator id %d:", target.id)
		}
		slotString := prompt.Prompt(promptText, "^\\d+$", "Invalid slot. Please provide a slot number.")
		parsed, err := strconv.ParseUint(slotString, 0, 64)
		if err != nil {
			return nil, fmt.Errorf("'%s' is not a valid slot: %w.\n", slotString, err)
		}
		targets[i].slot = parsed
	}
	return targets, nil
}

func confirmFinalBalance(ids []uint64, yes bool, noSend bool) bool {
	if len(ids) == 1 {
		if noSend {
			return !prompt.Declined(yes, "Are you sure you want to sign the final balance notification for validator id %d without submitting it?", ids[0])
		}
		return !prompt.Declined(yes, "Are you sure you want to notify the final balance for validator id %d exit?", ids[0])
	}
	idList := formatValidatorIDs(ids)
	if noSend {
		return !prompt.Declined(yes, "Are you sure you want to sign the final balance notifications for validator ids %s without submitting them?", idList)
	}
	return !prompt.Declined(yes, "Are you sure you want to notify the final balance for validator ids %s?", idList)
}

// returns the Beaconcha.in withdrawals URL for a validator index.
func getBeaconChainURL(index uint64, cfg *config.RocketPoolConfig) string {
	info := cfg.GetNetworkInfo()
	if info == nil || info.BeaconExplorerUrl == "" {
		return ""
	}
	baseURL := info.BeaconExplorerUrl

	return fmt.Sprintf("%s/validator/%d#withdrawals", baseURL, index)
}
