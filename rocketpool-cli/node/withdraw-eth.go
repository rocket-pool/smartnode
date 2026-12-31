package node

import (
	"fmt"

	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/prompt"
	"github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/units"
)

func nodeWithdrawEth(amount string, yes bool) error {

	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return err
	}
	defer rp.Close()

	// Get withdrawal amount
	var amountWei units.Wei
	if amount == "max" {

		// Get node status
		status, err := rp.NodeStatus()
		if err != nil {
			return err
		}

		// Set amount to maximum withdrawable amount
		amountWei = status.EthOnBehalfBalance

	} else if amount != "" {

		// Parse amount
		withdrawalAmount, err := cliutils.ValidatePositiveEthAmount("withdrawal amount", amount)
		if err != nil {
			return err
		}
		amountWei = withdrawalAmount.ToWei()

	} else {

		// Get node status
		status, err := rp.NodeStatus()
		if err != nil {
			return err
		}

		// Get maximum withdrawable amount
		maxAmount := status.EthOnBehalfBalance
		// Prompt for maximum amount
		if prompt.Confirm("Would you like to withdraw the maximum amount of staked ETH (%s ETH)?", maxAmount.ToEth()) {
			amountWei = maxAmount
		} else {

			// Prompt for custom amount
			inputAmount := prompt.Prompt("Please enter an amount of staked ETH to withdraw:", "^\\d+(\\.\\d+)?$", "Invalid amount")
			withdrawalAmount, err := cliutils.ValidatePositiveEthAmount("withdrawal amount", inputAmount)
			if err != nil {
				return err
			}
			amountWei = withdrawalAmount.ToWei()

		}

	}

	// Check ETH can be withdrawn
	canWithdraw, err := rp.CanNodeWithdrawEth(amountWei)
	if err != nil {
		return err
	}
	if !canWithdraw.CanWithdraw {
		fmt.Println("Cannot withdraw staked ETH:")
		if canWithdraw.InsufficientBalance {
			fmt.Println("The node's staked ETH balance is insufficient.")
		}
		if canWithdraw.HasDifferentWithdrawalAddress {
			fmt.Println("The primary withdrawal address has been set, and is not the node address. ETH can only be withdrawn from the primary withdrawal address.")
		}
		return nil
	}

	// Assign max fees
	err = gas.AssignMaxFeeAndLimit(canWithdraw.GasLimits, rp, yes)
	if err != nil {
		return err
	}

	// Prompt for confirmation
	if prompt.Declined(yes, "Are you sure you want to withdraw %s ETH?", amountWei.ToEth()) {
		fmt.Println("Cancelled.")
		return nil
	}

	// Withdraw ETH
	response, err := rp.NodeWithdrawEth(amountWei)
	if err != nil {
		return err
	}

	fmt.Printf("Withdrawing ETH...\n")
	cliutils.PrintTransactionHash(rp, response.TxHash)
	if _, err = rp.WaitForTransaction(response.TxHash); err != nil {
		return err
	}

	// Log & return
	fmt.Printf("Successfully withdrew %s staked ETH.\n", amountWei.ToEth())
	return nil

}
