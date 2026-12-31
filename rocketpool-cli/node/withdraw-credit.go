package node

import (
	"fmt"

	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/prompt"
	"github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/units"
)

func nodeWithdrawCredit(amount string, yes bool) error {

	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return err
	}
	defer rp.Close()

	// Get node status
	status, err := rp.NodeStatus()
	if err != nil {
		return err
	}

	if status.CreditBalance.IsZero() {
		fmt.Println("You have no credit to withdraw.")
		return nil
	}

	// Get withdrawal amount
	var amountWei units.Wei
	if amount == "max" {

		// Set amount to maximum withdrawable amount
		amountWei = status.CreditBalance

	} else if amount != "" {

		// Parse amount
		withdrawalAmount, err := cliutils.ValidatePositiveEthAmount("withdrawal amount", amount)
		if err != nil {
			return err
		}
		amountWei = withdrawalAmount.ToWei()

	} else {

		// Get maximum withdrawable amount
		maxAmount := status.CreditBalance
		// Prompt for maximum amount
		if prompt.Confirm("You have %s ETH of credit that you can withdraw, receiving the equivalent amount in rETH on the node withdrawal address (%s).\n\n Would you like to withdraw the maximum amount of credit?", maxAmount.ToEth(), status.PrimaryWithdrawalAddress) {
			amountWei = maxAmount
		} else {

			// Prompt for custom amount
			inputAmount := prompt.Prompt("Please enter an amount of ETH credit to withdraw:", "^\\d+(\\.\\d+)?$", "Invalid amount")
			withdrawalAmount, err := cliutils.ValidatePositiveEthAmount("withdrawal amount", inputAmount)
			if err != nil {
				return err
			}
			amountWei = withdrawalAmount.ToWei()

		}

	}

	// Check credit can be withdrawn
	canWithdraw, err := rp.CanNodeWithdrawCredit(amountWei)
	if err != nil {
		return err
	}
	if !canWithdraw.CanWithdraw {
		fmt.Println("Cannot withdraw credit:")
		if canWithdraw.InsufficientBalance {
			fmt.Println("The node's credit balance is insufficient.")
		}
		return nil
	}

	// Assign max fees
	err = gas.AssignMaxFeeAndLimit(canWithdraw.GasLimits, rp, yes)
	if err != nil {
		return err
	}

	// Prompt for confirmation
	if prompt.Declined(yes, "Are you sure you want to withdraw %s of credit?", amountWei.ToEth()) {
		fmt.Println("Cancelled.")
		return nil
	}

	// Withdraw ETH
	response, err := rp.NodeWithdrawCredit(amountWei)
	if err != nil {
		return err
	}

	fmt.Printf("Withdrawing credit...\n")
	cliutils.PrintTransactionHash(rp, response.TxHash)
	if _, err = rp.WaitForTransaction(response.TxHash); err != nil {
		return err
	}

	// Log & return
	fmt.Printf("Successfully withdrew %s credit. The equivalent amount of rETH has been transferred to the node withdrawal address (%s).\n", amountWei.ToEth(), status.PrimaryWithdrawalAddress)
	return nil

}
