package node

import (
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/shopspring/decimal"

	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/color"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/prompt"
	"github.com/rocket-pool/smartnode/shared/services/gas"
	rprewards "github.com/rocket-pool/smartnode/shared/services/rewards"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/types/api"
	"github.com/rocket-pool/smartnode/shared/units"
)

func nodeClaimRewards(restakeAmountFlag string, yes bool) error {

	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return err
	}
	defer rp.Close()

	// Provide a notice
	color.LightBluePrintln("Welcome to the new rewards system!")
	color.LightBluePrintln("You no longer need to claim rewards at each interval - you can simply let them accumulate and claim them whenever you want.")
	color.LightBluePrintln("Here you can see which intervals you haven't claimed yet, and how many rewards you earned during each one.")
	fmt.Println()

	// Get eligible intervals
	rewardsInfoResponse, err := rp.GetRewardsInfo()
	if err != nil {
		return fmt.Errorf("error getting rewards info: %w", err)
	}

	if !rewardsInfoResponse.Registered {
		fmt.Println("This node is not currently registered.")
		return nil
	}

	// Check for missing Merkle trees with rewards available
	missingIntervals := []rprewards.IntervalInfo{}
	invalidIntervals := []rprewards.IntervalInfo{}
	for _, intervalInfo := range rewardsInfoResponse.InvalidIntervals {
		if !intervalInfo.TreeFileExists {
			fmt.Printf("You are missing the rewards tree file for interval %d.\n", intervalInfo.Index)
			missingIntervals = append(missingIntervals, intervalInfo)
		} else if !intervalInfo.MerkleRootValid {
			fmt.Printf("Your local copy of the rewards tree file for interval %d does not match the canonical one.\n", intervalInfo.Index)
			invalidIntervals = append(invalidIntervals, intervalInfo)
		}
	}

	// Download the Merkle trees for all unclaimed intervals that don't exist
	if len(missingIntervals) > 0 || len(invalidIntervals) > 0 {
		fmt.Println()
		color.LightBluePrintln("NOTE: If you would like to regenerate these tree files manually, please answer `n` to the prompt below and run `rocketpool network generate-rewards-tree` before claiming your rewards.")
		if !prompt.Confirm("Would you like to download all missing rewards tree files now?") {
			fmt.Println("Cancelled.")
			return nil
		}

		// Load the config file
		cfg, _, err := rp.LoadConfig()
		if err != nil {
			return fmt.Errorf("error loading config: %w", err)
		}

		// Download the files
		for _, missingInterval := range missingIntervals {
			fmt.Printf("Downloading interval %d file... ", missingInterval.Index)
			err := missingInterval.DownloadRewardsFile(cfg, false)
			if err != nil {
				fmt.Println()
				return err
			}
			fmt.Println("done!")
		}
		for _, invalidInterval := range invalidIntervals {
			fmt.Printf("Downloading interval %d file... ", invalidInterval.Index)
			err := invalidInterval.DownloadRewardsFile(cfg, false)
			if err != nil {
				fmt.Println()
				return err
			}
			fmt.Println("done!")
		}
		fmt.Println()

		// Reload rewards now that the files are in place
		rewardsInfoResponse, err = rp.GetRewardsInfo()
		if err != nil {
			return fmt.Errorf("error getting rewards info: %w", err)
		}
	}

	if len(rewardsInfoResponse.UnclaimedIntervals) == 0 {
		fmt.Println("Your node does not have any unclaimed rewards yet.")
		return nil
	}

	// Print the info for all available periods
	totalRpl := big.NewInt(0)
	totalSmoothingEth := big.NewInt(0)
	totalVoterShareEth := big.NewInt(0)
	for _, intervalInfo := range rewardsInfoResponse.UnclaimedIntervals {
		fmt.Printf("Rewards for Interval %d (%s to %s):\n", intervalInfo.Index, intervalInfo.StartTime.Local(), intervalInfo.EndTime.Local())
		fmt.Printf("\tStaking:        %.6f RPL\n", units.NewWei(&intervalInfo.CollateralRplAmount.Int).ToEth())
		if intervalInfo.ODaoRplAmount.Cmp(big.NewInt(0)) == 1 {
			fmt.Printf("\tOracle DAO:     %.6f RPL\n", units.NewWei(&intervalInfo.ODaoRplAmount.Int).ToEth())
		}
		fmt.Printf("\tSmoothing Pool: %.6f ETH\n\n", units.NewWei(&intervalInfo.SmoothingPoolEthAmount.Int).ToEth())
		fmt.Printf("\tVoter Share:    %.6f ETH\n", units.NewWei(&intervalInfo.VoterShareEth.Int).ToEth())
		fmt.Printf("\tTotal:          %.6f ETH\n\n", units.NewWei(&intervalInfo.TotalEthAmount.Int).ToEth())

		totalRpl.Add(totalRpl, &intervalInfo.CollateralRplAmount.Int)
		totalRpl.Add(totalRpl, &intervalInfo.ODaoRplAmount.Int)
		totalSmoothingEth.Add(totalSmoothingEth, &intervalInfo.SmoothingPoolEthAmount.Int)
		totalVoterShareEth.Add(totalVoterShareEth, &intervalInfo.VoterShareEth.Int)
	}

	fmt.Println("Total Pending Rewards:")
	fmt.Printf("\t%.6f RPL\n", units.NewWei(totalRpl).ToEth())
	fmt.Printf("\t%.6f Smoothing Pool ETH\n", units.NewWei(totalSmoothingEth).ToEth())
	fmt.Printf("\t%.6f Voter Share ETH\n\n", units.NewWei(totalVoterShareEth).ToEth())

	// Get the list of intervals to claim
	var indices []uint64
	validIndices := []string{}
	for _, intervalInfo := range rewardsInfoResponse.UnclaimedIntervals {
		validIndices = append(validIndices, fmt.Sprint(intervalInfo.Index))
	}
	for {
		indexSelection := ""
		if !yes {
			indexSelection = prompt.Prompt("Which intervals would you like to claim? Use a comma separated list (such as '1,2,3') or leave it blank to claim all intervals at once.", "^$|^\\d+(,\\d+)*$", "Invalid index selection")
		}

		indices = []uint64{}
		if indexSelection == "" {
			for _, intervalInfo := range rewardsInfoResponse.UnclaimedIntervals {
				indices = append(indices, intervalInfo.Index)
			}
			break
		}
		elements := strings.Split(indexSelection, ",")
		allValid := true
		seenIndices := map[uint64]bool{}

		for _, element := range elements {
			found := slices.Contains(validIndices, element)
			if !found {
				fmt.Printf("'%s' is an invalid index.\nValid indices are: %s\n", element, strings.Join(validIndices, ","))
				allValid = false
				break
			}
			index, err := strconv.ParseUint(element, 0, 64)
			if err != nil {
				fmt.Printf("'%s' is an invalid index.\nValid indices are: %s\n", element, strings.Join(validIndices, ","))
				allValid = false
				break
			}

			// Ignore duplicates
			_, exists := seenIndices[index]
			if !exists {
				indices = append(indices, index)
				seenIndices[index] = true
			}
		}
		if allValid {
			break
		}
	}

	// Calculate amount to be claimed
	claimRpl := big.NewInt(0)
	claimEth := big.NewInt(0)
	for _, intervalInfo := range rewardsInfoResponse.UnclaimedIntervals {
		for _, index := range indices {
			if intervalInfo.Index == index {
				claimRpl.Add(claimRpl, &intervalInfo.CollateralRplAmount.Int)
				claimRpl.Add(claimRpl, &intervalInfo.ODaoRplAmount.Int)
				claimEth.Add(claimEth, &intervalInfo.SmoothingPoolEthAmount.Int)
				claimEth.Add(claimEth, &intervalInfo.VoterShareEth.Int)
			}
		}
	}
	fmt.Printf("With this selection, you will claim %.6f RPL and %.6f ETH.\n\n", units.NewWei(claimRpl).ToEth(), units.NewWei(claimEth).ToEth())

	// Get restake amount
	restakeAmountWei, err := getRestakeAmount(restakeAmountFlag, yes, rewardsInfoResponse, claimRpl)
	if err != nil {
		return err
	}

	// Check claim ability
	if restakeAmountWei.IsZero() {
		canClaim, err := rp.CanNodeClaimRewards(indices)
		if err != nil {
			return err
		}

		// Assign max fees
		err = gas.AssignMaxFeeAndLimit(canClaim.GasLimits, rp, yes)
		if err != nil {
			return err
		}
	} else {
		canClaim, err := rp.CanNodeClaimAndStakeRewards(indices, restakeAmountWei)
		if err != nil {
			return err
		}

		// Assign max fees
		err = gas.AssignMaxFeeAndLimit(canClaim.GasLimits, rp, yes)
		if err != nil {
			return err
		}
	}

	// Prompt for confirmation
	if prompt.Declined(yes, "Are you sure you want to claim your rewards?") {
		fmt.Println("Cancelled.")
		return nil
	}

	// Claim rewards
	var txHash common.Hash
	if restakeAmountWei.IsZero() {
		response, err := rp.NodeClaimRewards(indices)
		if err != nil {
			return err
		}
		txHash = response.TxHash
	} else {
		response, err := rp.NodeClaimAndStakeRewards(indices, restakeAmountWei)
		if err != nil {
			return err
		}
		txHash = response.TxHash
	}

	fmt.Printf("Claiming Rewards...\n")
	cliutils.PrintTransactionHash(rp, txHash)
	if _, err = rp.WaitForTransaction(txHash); err != nil {
		return err
	}

	// Log & return
	fmt.Println("Successfully claimed rewards.")
	return nil
}

// Determine how much RPL to restake. A zero amount means don't restake.
func getRestakeAmount(restakeAmountFlag string, yes bool, rewardsInfoResponse api.NodeGetRewardsInfoResponse, claimRpl *big.Int) (units.Wei, error) {

	// Get the current collateral
	var currentBondedCollateral, currentBorrowedCollateral decimal.Decimal
	var totalBondedCollateral, totalBorrowedCollateral decimal.Decimal
	currentRplStake := rewardsInfoResponse.RplStake
	availableRpl := units.NewWei(claimRpl)

	// Print info about autostaking RPL
	total := currentRplStake.Add(availableRpl)
	if rewardsInfoResponse.ActiveMinipools > 0 || rewardsInfoResponse.ActiveMegapoolValidators > 0 {
		currentBondedCollateral = rewardsInfoResponse.BondedCollateralRatio.Decimal
		currentBorrowedCollateral = rewardsInfoResponse.BorrowedCollateralRatio.Decimal

		if currentRplStake.IsPositive() {
			growth := total.Decimal.Div(currentRplStake.Decimal)
			totalBondedCollateral = currentBondedCollateral.Mul(growth)
			totalBorrowedCollateral = currentBorrowedCollateral.Mul(growth)
		}

		fmt.Printf("You currently have %.6f RPL staked (%.2f%% borrowed collateral, %.2f%% bonded collateral).\n", currentRplStake.ToEth().Truncate(6), units.Number{Decimal: currentBorrowedCollateral.Shift(2)}, units.Number{Decimal: currentBondedCollateral.Shift(2)})
	} else {
		fmt.Println("You do not have any active minipools, so restaking RPL will not lead to any rewards.")
	}

	// Handle restaking automation or prompts
	var restakeAmountWei units.Wei

	if restakeAmountFlag == "all" {
		// Restake everything with no regard for collateral level
		fmt.Printf("Automatically restaking all of the claimable RPL (%s RPL), which will bring you to a total of %s RPL staked (%.2f%% borrowed collateral, %.2f%% bonded collateral).\n", availableRpl.ToEth(), total.ToEth(), units.Number{Decimal: totalBorrowedCollateral.Shift(2)}, units.Number{Decimal: totalBondedCollateral.Shift(2)})
		restakeAmountWei = availableRpl
	} else if restakeAmountFlag != "" {
		// Restake a specific amount, capped at how much is available to claim
		stakeAmount, err := cliutils.ValidateEthAmount("restake amount", restakeAmountFlag)
		if err != nil {
			return units.Wei{}, err
		}
		if stakeAmount.ToWei().Cmp(availableRpl) > 0 {
			fmt.Printf("Limiting the automatic restake to all of the claimable RPL (%s RPL), which will bring you to a total of %s RPL staked (%.2f%% collateral).\n", availableRpl.ToEth(), total.ToEth(), units.Number{Decimal: totalBondedCollateral.Shift(2)})
			restakeAmountWei = availableRpl
		} else {
			restakeAmountWei = stakeAmount.ToWei()
			fmt.Printf("Automatically restaking %s RPL, which will bring you to a total of %s RPL staked.\n", stakeAmount, currentRplStake.Add(restakeAmountWei).ToEth())
		}
	} else if yes {
		// Ignore automatic restaking if `-y` is specified but `-a` isn't
		fmt.Println("Automatic restaking is not requested.")
	} else {
		// Prompt the user
		collateralString := fmt.Sprintf("All %s RPL, which will bring you to %.2f%% borrowed collateral (%.2f%% bonded collateral)", availableRpl.ToEth(), units.Number{Decimal: totalBorrowedCollateral.Shift(2)}, units.Number{Decimal: totalBondedCollateral.Shift(2)})
		amountOptions := []string{
			"None (do not restake any RPL)",
			collateralString,
			"A custom amount",
		}
		selected, _ := prompt.Select("Please choose an amount to restake here:", amountOptions)
		switch selected {
		case 0:
			restakeAmountWei = units.Wei{}
		case 1:
			restakeAmountWei = availableRpl
		case 2:
			for {
				inputAmount := prompt.Prompt("Please enter an amount of RPL to stake:", "^\\d+(\\.\\d+)?$", "Invalid amount")
				stakeAmount, err := cliutils.ValidateEthAmount("stake amount", inputAmount)
				if err != nil {
					fmt.Println(err.Error())
				} else if stakeAmount.ToWei().Cmp(availableRpl) > 0 {
					fmt.Println("Amount must be less than the RPL available to claim.")
				} else {
					restakeAmountWei = stakeAmount.ToWei()
					break
				}
			}
		}
	}

	return restakeAmountWei, nil

}
