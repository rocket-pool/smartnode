package node

import (
	"fmt"

	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/prompt"
	"github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/units"
)

func nodeSwapRpl(amount string, yes bool) error {

	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return err
	}
	defer rp.Close()

	// Get swap amount
	var amountWei units.Wei
	if amount == "all" {

		// Set amount to node's entire fixed-supply RPL balance
		status, err := rp.NodeStatus()
		if err != nil {
			return err
		}
		amountWei = status.AccountBalances.FixedSupplyRPL

	} else if amount != "" {

		// Parse amount
		swapAmount, err := cliutils.ValidatePositiveEthAmount("swap amount", amount)
		if err != nil {
			return err
		}
		amountWei = swapAmount.ToWei()

	} else {

		// Get entire fixed-supply RPL balance amount
		status, err := rp.NodeStatus()
		if err != nil {
			return err
		}
		entireAmount := status.AccountBalances.FixedSupplyRPL

		// Prompt for entire amount
		if prompt.Confirm("Would you like to swap your entire old RPL balance (%s RPL)?", entireAmount.ToEth()) {
			amountWei = entireAmount
		} else {

			// Prompt for custom amount
			inputAmount := prompt.Prompt("Please enter an amount of old RPL to swap:", "^\\d+(\\.\\d+)?$", "Invalid amount")
			swapAmount, err := cliutils.ValidatePositiveEthAmount("swap amount", inputAmount)
			if err != nil {
				return err
			}
			amountWei = swapAmount.ToWei()

		}

	}

	// Check allowance
	allowance, err := rp.GetNodeSwapRplAllowance()
	if err != nil {
		return err
	}

	if allowance.Allowance.Cmp(amountWei) < 0 {
		fmt.Println("Before swapping legacy RPL for new RPL, you must first give the new RPL contract approval to interact with your legacy RPL.")
		fmt.Println("This only needs to be done once for your node.")

		// If a custom nonce is set, print the multi-transaction warning
		if rocketpool.Defaults.CustomNonce != nil {
			cliutils.PrintMultiTransactionNonceWarning()
		}

		// Calculate max uint256 value
		maxApproval := units.MaxUint256

		// Get approval gas
		approvalGas, err := rp.NodeSwapRplApprovalGas(maxApproval)
		if err != nil {
			return err
		}
		// Assign max fees
		err = gas.AssignMaxFeeAndLimit(approvalGas.GasLimits, rp, yes)
		if err != nil {
			return err
		}

		// Prompt for confirmation
		if prompt.Declined(yes, "Do you want to let the new RPL contract interact with your legacy RPL?") {
			fmt.Println("Cancelled.")
			return nil
		}

		// Approve RPL for swapping
		response, err := rp.NodeSwapRplApprove(maxApproval)
		if err != nil {
			return err
		}
		hash := response.ApproveTxHash
		fmt.Printf("Approving legacy RPL for swapping...\n")
		cliutils.PrintTransactionHash(rp, hash)
		if _, err = rp.WaitForTransaction(hash); err != nil {
			return err
		}
		fmt.Println("Successfully approved access to legacy RPL.")

		// If a custom nonce is set, increment it for the next transaction
		if rocketpool.Defaults.CustomNonce != nil {
			rp.IncrementCustomNonce()
		}
	}

	// Check RPL can be swapped
	canSwap, err := rp.CanNodeSwapRpl(amountWei)
	if err != nil {
		return err
	}
	if !canSwap.CanSwap {
		fmt.Println("Cannot swap RPL:")
		if canSwap.InsufficientBalance {
			fmt.Println("The node's old RPL balance is insufficient.")
		}
		return nil
	}
	fmt.Println("RPL Swap Gas Info:")
	// Assign max fees
	err = gas.AssignMaxFeeAndLimit(canSwap.GasLimits, rp, yes)
	if err != nil {
		return err
	}

	// Prompt for confirmation
	if prompt.Declined(yes, "Are you sure you want to swap %s old RPL for new RPL?", amountWei.ToEth()) {
		fmt.Println("Cancelled.")
		return nil
	}

	// Swap RPL
	swapResponse, err := rp.NodeSwapRpl(amountWei)
	if err != nil {
		return err
	}

	fmt.Printf("Swapping old RPL for new RPL...\n")
	cliutils.PrintTransactionHash(rp, swapResponse.SwapTxHash)
	if _, err = rp.WaitForTransaction(swapResponse.SwapTxHash); err != nil {
		return err
	}

	// Log & return
	fmt.Printf("Successfully swapped %s old RPL for new RPL.\n", amountWei.ToEth())
	return nil

}
