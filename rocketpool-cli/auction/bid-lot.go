package auction

import (
	"fmt"
	"strconv"

	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/prompt"
	"github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/types/api"
	"github.com/rocket-pool/smartnode/shared/units"
)

func bidOnLot(lot, amount string, yes bool) error {

	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return err
	}
	defer rp.Close()

	// Get lot details
	lots, err := rp.AuctionLots()
	if err != nil {
		return err
	}

	// Get open lots
	openLots := []api.LotDetails{}
	for _, lot := range lots.Lots {
		if lot.BiddingAvailable {
			openLots = append(openLots, lot)
		}
	}

	// Check for open lots
	if len(openLots) == 0 {
		fmt.Println("No lots can be bid on.")
		return nil
	}

	// Get selected lot
	var selectedLot api.LotDetails
	if lot != "" {

		// Get selected lot index
		selectedIndex, err := strconv.ParseUint(lot, 10, 64)
		if err != nil {
			return fmt.Errorf("Invalid lot ID '%s': %w", lot, err)
		}

		// Get matching lot
		found := false
		for _, lot := range openLots {
			if lot.Details.Index == selectedIndex {
				selectedLot = lot
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("Lot %d is not available for bidding.", selectedIndex)
		}

	} else {

		// Prompt for lot selection
		options := make([]string, len(openLots))
		for li, lot := range openLots {
			options[li] = fmt.Sprintf("lot %d (%.6f RPL available @ %.6f ETH per RPL)", lot.Details.Index, lot.Details.RemainingRPLAmount.ToEth().Truncate(6), lot.Details.CurrentPrice.ToEth().Truncate(6))
		}
		selected, _ := prompt.Select("Please select a lot to bid on:", options)
		selectedLot = openLots[selected]

	}

	// Get bid amount
	// The maximum bid is the remaining RPL at the current price (in ETH per RPL), rounded down to a whole wei
	maxAmount := units.RatioFromWei(selectedLot.Details.CurrentPrice).Of(selectedLot.Details.RemainingRPLAmount)
	var amountWei units.Wei
	if amount == "max" {

		// Set bid amount to maximum
		amountWei = maxAmount

	} else if amount != "" {

		// Parse amount
		bidAmount, err := cliutils.ValidatePositiveEthAmount("bid amount", amount)
		if err != nil {
			return err
		}
		amountWei = bidAmount.ToWei()

	} else {

		// Prompt for maximum amount
		if prompt.Confirm("Would you like to bid the maximum amount of ETH (%s ETH)?", maxAmount.ToEth()) {
			amountWei = maxAmount
		} else {

			// Prompt for custom amount
			inputAmount := prompt.Prompt("Please enter an amount of ETH to bid:", "^\\d+(\\.\\d+)?$", "Invalid amount")
			bidAmount, err := cliutils.ValidatePositiveEthAmount("bid amount", inputAmount)
			if err != nil {
				return err
			}
			amountWei = bidAmount.ToWei()

		}

	}

	// Check lot can be bid on
	canBid, err := rp.CanBidOnLot(selectedLot.Details.Index, amountWei)
	if err != nil {
		return fmt.Errorf("Error checking if bidding on lot %d is possible: %w", selectedLot.Details.Index, err)
	}
	if !canBid.CanBid {
		fmt.Println("Cannot bid on lot:")
		if canBid.BidOnLotDisabled {
			fmt.Println("Bidding on lots is currently disabled.")
		}
		return nil
	}

	// Assign max fees
	err = gas.AssignMaxFeeAndLimit(canBid.GasLimits, rp, yes)
	if err != nil {
		return err
	}

	// Prompt for confirmation
	if prompt.Declined(yes, "Are you sure you want to bid %s ETH on lot %d? Bids are final and non-refundable.", amountWei.ToEth(), selectedLot.Details.Index) {
		fmt.Println("Cancelled.")
		return nil
	}

	// Bid on lot
	response, err := rp.BidOnLot(selectedLot.Details.Index, amountWei)
	if err != nil {
		return err
	}

	fmt.Printf("Bidding on lot...\n")
	cliutils.PrintTransactionHash(rp, response.TxHash)
	if _, err = rp.WaitForTransaction(response.TxHash); err != nil {
		return err
	}

	// Log & return
	fmt.Printf("Successfully bid %s ETH on lot %d.\n", amountWei.ToEth(), selectedLot.Details.Index)
	return nil

}
