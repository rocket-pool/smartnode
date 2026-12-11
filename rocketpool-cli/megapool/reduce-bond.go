package megapool

import (
	"fmt"

	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/prompt"
	"github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/units"
)

func reduceBond(yes bool) error {

	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return err
	}
	defer rp.Close()

	megapoolDetails, err := rp.MegapoolStatus(false)
	if err != nil {
		return err
	}

	fmt.Printf("Current active validators:                       %d\n", megapoolDetails.Megapool.ActiveValidatorCount)
	fmt.Printf("Current megapool bond:                           %s ETH\n", megapoolDetails.Megapool.NodeBond.ToEth())
	fmt.Printf("Current bond requirements for active validators: %s ETH\n", megapoolDetails.Megapool.BondRequirement.ToEth())
	fmt.Println()

	var amountWei units.Wei
	// If current node bond is higher than the bond requirement, ask if the user wants to reduce the bond
	if megapoolDetails.Megapool.NodeBond.Cmp(megapoolDetails.Megapool.BondRequirement) > 0 {
		maxAmount := megapoolDetails.Megapool.NodeBond.Sub(megapoolDetails.Megapool.BondRequirement)
		fmt.Printf("You have %s ETH of excess bond.\n", maxAmount.ToEth())
		if prompt.Confirm("Do you want to reduce %s ETH of your node bond?", maxAmount.ToEth()) {
			amountWei = maxAmount
		} else {
			// Get amount to repay
			amountStr := prompt.Prompt("Enter the amount you want to reduce your bond (in ETH):", "^\\d+(\\.\\d+)?$", "Invalid amount")
			amount, err := cliutils.ValidatePositiveEthAmount("amount", amountStr)
			if err != nil {
				return err
			}
			amountWei = amount.ToWei()
		}
	} else {
		fmt.Println("Your megapool bond does not exceed the bond requirement, so a bond reduction is not available.")
		return nil
	}

	// Check megapool debt can be repaid
	canReduceBond, err := rp.CanReduceBond(amountWei)
	if err != nil {
		return err
	}

	if !canReduceBond.CanReduceBond {
		if canReduceBond.NotEnoughBond {
			fmt.Println("Not enough bond for a bond reduction.")
		}
		return nil
	}

	// Assign max fees
	err = gas.AssignMaxFeeAndLimit(canReduceBond.GasLimits, rp, yes)
	if err != nil {
		return err
	}

	// Prompt for confirmation
	if prompt.Declined(yes, "Are you sure you want to reduce %s of the megapool bond?", amountWei.ToEth()) {
		fmt.Println("Cancelled.")
		return nil
	}

	// Reduce megapool bond
	response, err := rp.ReduceBond(amountWei)
	if err != nil {
		return err
	}

	fmt.Printf("Reducing the megapool bond...\n")
	cliutils.PrintTransactionHash(rp, response.TxHash)
	if _, err = rp.WaitForTransaction(response.TxHash); err != nil {
		return err
	}

	// Log & return
	fmt.Printf("Successfully reduced %s of megapool bond.\n", amountWei.ToEth())
	return nil

}
