package odao

import (
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"

	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/prompt"
	"github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
)

func penaliseMegapool(megapoolAddress common.Address, block *big.Int, yes bool) error {
	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return err
	}
	defer rp.Close()

	// Get amount to repay
	amountStr := prompt.Prompt("Enter the amount to penalise the megapool (in ETH):", "^\\d+(\\.\\d+)?$", "Invalid amount")

	amount, err := cliutils.ValidatePositiveEthAmount("amount", amountStr)
	if err != nil {
		return err
	}

	amountWei := amount.ToWei()
	// Check megapool debt can be repaid
	canPenalise, err := rp.CanPenaliseMegapool(megapoolAddress, block, amountWei)
	if err != nil {
		return err
	}

	if !canPenalise.CanPenalise {
		return nil
	}

	// Assign max fees
	err = gas.AssignMaxFeeAndLimit(canPenalise.GasLimits, rp, yes)
	if err != nil {
		return err
	}

	// Prompt for confirmation
	if prompt.Declined(yes, "Are you sure you want to penalise %s megapool %s at block %s?", amountWei.ToEth(), megapoolAddress, block) {
		fmt.Println("Cancelled.")
		return nil
	}

	// Penalise the megapool
	response, err := rp.PenaliseMegapool(megapoolAddress, block, amountWei)
	if err != nil {
		return err
	}

	fmt.Printf("Penalising megapool...\n")
	cliutils.PrintTransactionHash(rp, response.TxHash)
	if _, err = rp.WaitForTransaction(response.TxHash); err != nil {
		return err
	}

	// Log & return
	fmt.Printf("Successfully penalised megapool %s with %s debt.\n", megapoolAddress, amountWei.ToEth())
	return nil

}
