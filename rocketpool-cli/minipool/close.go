package minipool

import (
	"bytes"
	"fmt"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/bindings/types"

	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/color"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/prompt"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/types/api"
	"github.com/rocket-pool/smartnode/shared/units"
)

func isFinaliseOnly(mp api.MinipoolCloseDetails) bool {
	return mp.MinipoolStatus != types.Dissolved && mp.Distributed && mp.Balance.Sub(mp.Refund).Cmp(units.NewEth(8).ToWei()) < 0
}

func formatCloseOption(mp api.MinipoolCloseDetails) string {
	if mp.MinipoolStatus == types.Dissolved {
		return fmt.Sprintf("%s (%.6f ETH will be returned)", mp.Address.Hex(), mp.Balance.ToEth().Truncate(6))
	}
	if isFinaliseOnly(mp) {
		leftover := mp.Balance.Sub(mp.Refund)
		switch {
		case mp.Refund.IsZero() && leftover.IsPositive():
			return fmt.Sprintf("%s (balance already distributed; ready to finalise, %s ETH leftover will go to rETH)", mp.Address.Hex(), leftover.ToEth())
		case mp.Refund.IsZero():
			return fmt.Sprintf("%s (balance already distributed; ready to finalise)", mp.Address.Hex())
		case leftover.IsPositive():
			return fmt.Sprintf("%s (balance already distributed; finalising sends your refund of %.6f ETH, %s ETH leftover will go to rETH)", mp.Address.Hex(), mp.Refund.ToEth().Truncate(6), leftover.ToEth())
		default:
			return fmt.Sprintf("%s (balance already distributed; finalising sends your refund of %.6f ETH)", mp.Address.Hex(), mp.Refund.ToEth().Truncate(6))
		}
	}
	return fmt.Sprintf("%s (%.6f ETH available, %.6f ETH is yours plus a refund of %.6f ETH)", mp.Address.Hex(), mp.Balance.ToEth().Truncate(6), mp.NodeShare.ToEth().Truncate(6), mp.Refund.ToEth().Truncate(6))
}

func closeMinipools(minipool string, confirmSlashing, yes, bundle bool) error {

	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return err
	}
	defer rp.Close()

	// Get minipool statuses
	details, err := rp.GetMinipoolCloseDetailsForNode()
	if err != nil {
		return err
	}

	// Post a warning about express ticket provisioning
	if !details.ExpressTicketsProvisioned {
		if !prompt.ConfirmRed("WARNING: The node has unprovisioned express queue ticket(s). Closing minipool(s) without provisioning will reduce the number of express queue tickets the node is eligible for. Please enter `yes` if you've understood this message.") {
			fmt.Println("Cancelled.")
			return nil
		}
		if yes || prompt.ConfirmYellow("Would you like to provision express queue tickets for the node?") {
			// Check if the node can provision express tickets
			canProvision, err := rp.CanProvisionExpressTickets()
			if err != nil {
				return err
			}

			// Sanity check
			if !canProvision.CanProvision {
				if canProvision.AlreadyProvisioned {
					fmt.Println("The node has already provisioned express tickets.")
				}
				return nil
			}

			// Provision express tickets
			response, err := rp.ProvisionExpressTickets()
			if err != nil {
				return err
			}

			fmt.Printf("Provisioning express tickets...\n")
			cliutils.PrintTransactionHash(rp, response.TxHash)
			if _, err = rp.WaitForTransaction(response.TxHash); err != nil {
				return err
			}

			// Log & return
			fmt.Printf("The node's express tickets were successfully provisioned.\n")
		} else {
			fmt.Println("Continuing without provisioning express queue tickets.")
		}
	}

	// Exit if the fee distributor hasn't been initialized yet
	if !details.IsFeeDistributorInitialized {
		fmt.Println("Minipools cannot be closed until your fee distributor has been initialized.")
		fmt.Println("Please run `rocketpool node initialize-fee-distributor` first, then return here to close your minipools.")
		return nil
	}

	closableMinipools := []api.MinipoolCloseDetails{}
	versionTooLowMinipools := []api.MinipoolCloseDetails{}
	balanceLessThanRefundMinipools := []api.MinipoolCloseDetails{}
	unwithdrawnMinipools := []api.MinipoolCloseDetails{}

	for _, mp := range details.Details {
		if mp.IsFinalized {
			// Ignore minipools that are already closed
			continue
		}
		if mp.MinipoolStatus == types.Prelaunch {
			// Ignore minipools that are currently in prelaunch
			continue
		}
		if mp.CanClose {
			closableMinipools = append(closableMinipools, mp)
		} else {
			if mp.MinipoolVersion < 3 {
				versionTooLowMinipools = append(versionTooLowMinipools, mp)
			}
			if mp.Balance.Cmp(mp.Refund) == -1 {
				balanceLessThanRefundMinipools = append(balanceLessThanRefundMinipools, mp)
			}
			if mp.MinipoolStatus != types.Dissolved &&
				mp.BeaconState != beacon.ValidatorState_WithdrawalDone {
				unwithdrawnMinipools = append(unwithdrawnMinipools, mp)
			}
		}
	}

	// Print ineligible ones
	if len(unwithdrawnMinipools) > 0 {
		color.LightBluePrintln("NOTE: The following minipools have not had their full balances withdrawn from the Beacon Chain yet:")
		for _, mp := range unwithdrawnMinipools {
			color.LightBluePrintf("\t%s\n", mp.Address)
		}
		fmt.Println()
		color.LightBluePrintln("To close them, first run `rocketpool minipool exit` on them and wait until their balances have been withdrawn.")
		fmt.Println()
	}
	if len(versionTooLowMinipools) > 0 {
		color.YellowPrintln("WARNING: The following minipools are using an old delegate and cannot be safely closed:")
		for _, mp := range versionTooLowMinipools {
			color.YellowPrintf("\t%s\n", mp.Address)
		}
		fmt.Println()
		color.YellowPrintln("Please upgrade the delegate for these minipools using `rocketpool minipool delegate-upgrade` in order to close them.")
		fmt.Println()
	}
	if len(balanceLessThanRefundMinipools) > 0 {
		color.YellowPrintln("WARNING: The following minipools have refunds larger than their current balances and cannot be closed at this time:")
		for _, mp := range balanceLessThanRefundMinipools {
			color.YellowPrintf("\t%s\n", mp.Address)
		}
		fmt.Println()
		color.YellowPrintln("If you have recently exited their validators from the Beacon Chain, please wait until their balances have been sent to the minipools before closing them.")
		fmt.Println()
	}

	// Check for closable minipools
	if len(closableMinipools) == 0 {
		fmt.Println("No minipools can be closed.")
		return nil
	}

	// Get selected minipools
	var selectedMinipools []api.MinipoolCloseDetails
	if minipool == "" {

		// Prompt for minipool selection
		options := make([]string, len(closableMinipools)+1)
		options[0] = "All available minipools"
		for mi, minipool := range closableMinipools {
			options[mi+1] = formatCloseOption(minipool)
		}
		selected, _ := prompt.Select("Please select a minipool to close:", options)

		// Get minipools
		if selected == 0 {
			selectedMinipools = closableMinipools
		} else {
			selectedMinipools = []api.MinipoolCloseDetails{closableMinipools[selected-1]}
		}

	} else {

		// Get matching minipools
		if minipool == "all" {
			selectedMinipools = closableMinipools
		} else {
			selectedAddress := common.HexToAddress(minipool)
			for _, minipool := range closableMinipools {
				if bytes.Equal(minipool.Address.Bytes(), selectedAddress.Bytes()) {
					selectedMinipools = []api.MinipoolCloseDetails{minipool}
					break
				}
			}
			if selectedMinipools == nil {
				return fmt.Errorf("The minipool %s is not available for closing.", selectedAddress.Hex())
			}
		}

	}

	// Force confirmation of slashable minipools
	eight := units.NewEth(8).ToWei()
	yellowThreshold := units.NewMilliEth(31500).ToWei()
	thirtyTwo := units.NewEth(32).ToWei()
	for _, minipool := range selectedMinipools {
		// Dissolved minipools can always be closed
		if minipool.MinipoolStatus == types.Dissolved {
			continue
		}
		// Check the distributableBalance, minus any refunds
		distributableBalance := minipool.Balance.Sub(minipool.Refund)
		if isFinaliseOnly(minipool) {
			// Any ETH left above the refund is sent entirely to rETH by finalise()
			if distributableBalance.IsPositive() {
				if !prompt.ConfirmYellow("WARNING: Minipool %s has %s ETH above your refund balance. Finalising directly will send this entire amount to rETH. Run `rocketpool minipool distribute-balance` first to claim your share, or confirm to finalise anyway.", minipool.Address.Hex(), distributableBalance.ToEth()) {
					fmt.Println("Cancelled.")
					return nil
				}
			}
			continue
		}
		// If it's under 8, it shouldn't be closed, and must be distributed.
		if distributableBalance.Cmp(eight) < 0 {
			fmt.Printf("Cannot close minipool %s: it has an effective balance of %.6f ETH which is too low to close the minipool. Please run `rocketpool minipool distribute-balance` on it instead.\n", minipool.Address.Hex(), distributableBalance.ToEth().Truncate(6))
			return nil
		}

		// If there isn't enough eth to pay back rETH holders, warn that RPL and ETH will both be penalized
		if distributableBalance.Cmp(minipool.UserDepositBalance) < 0 {
			// Less than the user deposit balance, ETH + RPL will be slashed
			color.RedPrintf("WARNING: Minipool %s has a distributable balance of %.6f ETH which is lower than the amount borrowed from the staking pool (%.6f ETH).\n", minipool.Address.Hex(), distributableBalance.ToEth().Truncate(6), minipool.UserDepositBalance.ToEth().Truncate(6))
			color.RedPrintln("Please visit the Rocket Pool Discord's #support channel (https://discord.gg/rocketpool) if you are not expecting this.")
			if !confirmSlashing {
				fmt.Println()
				color.RedPrintln("If you are *sure* you want to close the minipool anyway, rerun this command with the `--confirm-slashing` flag. Doing so WILL RESULT in both your ETH bond and your RPL collateral being slashed.")
				return nil
			}
			fmt.Println()
			if !prompt.ConfirmWithIAgree("%s", color.Red("You have the `--confirm-slashing` flag enabled. Closing this minipool WILL RESULT in the complete loss of your initial ETH bond and enough of your RPL stake to cover the losses to the staking pool. Please confirm you understand this and want to continue closing the minipool.")) {
				fmt.Println("Cancelled.")
				return nil
			}
			// User has confirmed they know they are about to be slashed
			continue
		}

		if distributableBalance.Cmp(yellowThreshold) < 0 {
			// More than the user deposit balance but less than 31.5, ETH will be slashed with a red warning
			if !prompt.ConfirmWithIAgree("%s", color.RedSprintf("WARNING: Minipool %s has a distributable balance of %.6f ETH. Closing it in this state WILL RESULT in a loss of ETH. You will only receive %.6f ETH back. Please confirm you understand this and want to continue closing the minipool.", minipool.Address.Hex(), distributableBalance.ToEth().Truncate(6), minipool.NodeShare.ToEth().Truncate(6))) {
				fmt.Println("Cancelled.")
				return nil
			}
			// User has confirmed they know they are about to be slashed
			continue
		}
		if distributableBalance.Cmp(thirtyTwo) < 0 {
			// More than 31.5 but less than 32, ETH will be slashed with a yellow warning
			if !prompt.ConfirmYellow("WARNING: Minipool %s has a distributable balance of %.6f ETH. Closing it in this state WILL RESULT in a loss of ETH. You will only receive %.6f ETH back. Please confirm you understand this and want to continue closing the minipool.", minipool.Address.Hex(), distributableBalance.ToEth().Truncate(6), minipool.NodeShare.ToEth().Truncate(6)) {
				fmt.Println("Cancelled.")
				return nil
			}
			// User has confirmed they know they are about to be slashed
			continue
		}

		// Node Operator has greater than 32 eth in the minpool contract and can safely close the minipool
		continue
	}

	// Get the total gas limit estimate
	var gasLimits gaslimit.Limits
	for _, minipool := range selectedMinipools {
		gasLimits = gasLimits.Add(minipool.GasLimits)
	}

	// Assign max fees
	err = gas.AssignMaxFeeAndLimit(gasLimits, rp, yes)
	if err != nil {
		return err
	}

	// Prompt for confirmation
	if prompt.Declined(yes, "Are you sure you want to close %d minipools?", len(selectedMinipools)) {
		fmt.Println("Cancelled.")
		return nil
	}

	// Close minipools
	for _, minipool := range selectedMinipools {

		response, err := rp.CloseMinipool(minipool.Address, bundle)
		if err != nil {
			fmt.Printf("Could not close minipool %s: %s.\n", minipool.Address.Hex(), err.Error())
			continue
		}

		fmt.Printf("Closing minipool %s...\n", minipool.Address.Hex())
		cliutils.PrintTransactionHash(rp, response.TxHash)
		if _, err = rp.WaitForTransaction(response.TxHash); err != nil {
			fmt.Printf("Could not close minipool %s: %s.\n", minipool.Address.Hex(), err.Error())
		} else {
			fmt.Printf("Successfully closed minipool %s.\n", minipool.Address.Hex())
		}
	}

	// Return
	return nil

}
