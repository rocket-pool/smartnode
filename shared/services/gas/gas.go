package gas

import (
	"context"
	"fmt"
	"math/big"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/color"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/prompt"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/gas/etherscan"
	rpsvc "github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/types/api"
	"github.com/rocket-pool/smartnode/shared/units"
)

// DefaultPriorityFee is the fallback priority fee (0.01 gwei) used when none is configured.
var DefaultPriorityFee = config.DefaultPriorityFee

type Gas struct {
	maxFee         units.Gwei
	maxPriorityFee units.Gwei
	gasLimit       uint64
}

func AssignMaxFeeAndLimit(gasLimits gaslimit.Limits, rp *rpsvc.Client, headless bool) error {
	g, err := GetMaxFeeAndLimit(gasLimits, rp, headless)
	if err != nil {
		return err
	}
	g.Assign(rp)
	return nil
}

func (g *Gas) Assign(rp *rpsvc.Client) {
	rp.AssignGasSettings(g.maxFee, g.maxPriorityFee, g.gasLimit)
}

func maxCostFromLimit(maxFee units.Gwei, limit uint64) units.Wei {
	return maxFee.ToWei().Mul(units.WeiFromUint64(limit))
}

// GetMaxGasCost returns the maximum possible gas cost for the given gas info.
// Without an explicit gas limit, it allows 10% over the estimate.
func (g *Gas) GetMaxGasCost(gasLimits gaslimit.Limits) units.Wei {
	limit := gasLimits.Estimated * 11 / 10
	if g.gasLimit != 0 {
		limit = g.gasLimit
	}
	return maxCostFromLimit(g.maxFee, limit)
}

type gasClient interface {
	LoadConfig() (*config.RocketPoolConfig, bool, error)
	GetGasSettings() (units.Gwei, units.Gwei, uint64)
	GetGasPriceFromLatestBlock() (api.GasPriceFromLatestBlockResponse, error)
	GetEthBalance() (api.NodeEthBalanceResponse, error)
}

func GetMaxFeeAndLimit(gasLimits gaslimit.Limits, rp *rpsvc.Client, headless bool) (Gas, error) {
	return getMaxFeeAndLimit(gasLimits, rp, headless, etherscan.GetGasPrices)
}

func getMaxFeeAndLimit(gasLimits gaslimit.Limits, rp gasClient, headless bool, getOracle func() (etherscan.GasFeeSuggestion, error)) (Gas, error) {

	cfg, isNew, err := rp.LoadConfig()
	if err != nil {
		return Gas{}, fmt.Errorf("Error getting Rocket Pool configuration: %w", err)
	}
	if isNew {
		return Gas{}, fmt.Errorf("Settings file not found. Please run `rocketpool service config` to set up your Smart Node.")
	}

	// Get the current settings from the CLI arguments
	maxFee, maxPriorityFee, gasLimit := rp.GetGasSettings()

	// Get the max fee - prioritize the CLI arguments, default to the config file setting
	if maxFee.IsZero() {
		maxFee = cfg.Smartnode.GetManualMaxFee()
	}

	// Get the priority fee - prioritize the CLI arguments, default to the config file setting
	if maxPriorityFee.IsZero() {
		maxPriorityFee = cfg.Smartnode.GetPriorityFee()
		if maxPriorityFee.IsZero() {
			color.YellowPrintf("NOTE: max priority fee not set or set to 0, defaulting to %s gwei\n", DefaultPriorityFee)
			maxPriorityFee = DefaultPriorityFee
		}
	}

	// Use the requested max fee and priority fee if provided
	if !maxFee.IsZero() {
		color.YellowPrintf("Using the requested max fee of %s gwei (including a max priority fee of %s gwei).\n", maxFee, maxPriorityFee)

		var lowLimit units.Wei
		var highLimit units.Wei
		if gasLimit == 0 {
			lowLimit = maxCostFromLimit(maxFee, gasLimits.Estimated)
			highLimit = maxCostFromLimit(maxFee, gasLimits.Safe)
		} else {
			lowLimit = maxCostFromLimit(maxFee, gasLimit)
			highLimit = lowLimit
		}
		color.YellowPrintf("Total cost: %.4f to %.4f ETH\n", lowLimit.ToEth(), highLimit.ToEth())

	} else {
		var gasData etherscan.GasFeeSuggestion
		var err error
		if cfg.Smartnode.GetChainID() == 1 {
			// Try to get the latest gas prices from Etherscan
			gasData, err = getOracle()
		}
		if cfg.Smartnode.GetChainID() != 1 || err != nil {
			gasPrice, err := rp.GetGasPriceFromLatestBlock()
			if err != nil {
				return Gas{}, err
			}
			gasPriceGwei := gasPrice.GasPrice.ToGwei()
			gasData = etherscan.GasFeeSuggestion{
				SlowGwei:     gasPriceGwei,
				StandardGwei: units.NewRatio(11, 10).Of(gasPriceGwei.ToWei()).ToGwei(),
				FastGwei:     units.NewRatio(12, 10).Of(gasPriceGwei.ToWei()).ToGwei(),
			}
		}

		if headless {
			// Use the same fee the prompt below defaults to
			maxFee = fastMaxFee(gasData, maxPriorityFee)
		} else {
			// Print the gas data and ask for an amount
			maxFee = handleEtherscanGasPrices(gasData, gasLimits, maxPriorityFee, gasLimit)
		}
		color.LightBluePrintf("Using a max fee of %s gwei and a priority fee of %s gwei.\n", maxFee, maxPriorityFee)
	}

	// Use the requested gas limit if provided
	if gasLimit != 0 {
		fmt.Printf("Using the requested gas limit of %d units.\n", gasLimit)
		color.YellowPrintln("NOTE: if you set this too low, your transaction may fail but you will still have to pay the gas fee!")
	}

	if maxPriorityFee.Cmp(maxFee.Decimal) > 0 {
		return Gas{}, fmt.Errorf("Priority fee cannot be greater than max fee.")
	}
	// Verify the node has enough ETH to use this max fee
	var ethRequired units.Wei
	if gasLimit != 0 {
		ethRequired = maxCostFromLimit(maxFee, gasLimit)
	} else {
		ethRequired = maxCostFromLimit(maxFee, gasLimits.Safe)
	}
	response, err := rp.GetEthBalance()
	if err != nil {
		color.YellowPrintf("WARNING: couldn't check the ETH balance of the node (%s)\n", err.Error())
		color.YellowPrintln("Please ensure your node wallet has enough ETH to pay for this transaction.")
		fmt.Println()
	} else if response.Balance.Cmp(ethRequired) < 0 {
		return Gas{}, fmt.Errorf("Your node has %s ETH in its wallet, which is not enough to pay for this transaction with a max fee of %s gwei; you require at least %s more ETH.", response.Balance.ToEth(), maxFee, ethRequired.Sub(response.Balance).ToEth())
	}
	return Gas{maxFee, maxPriorityFee, gasLimit}, nil

}

// Get the suggested max fee for service operations using the latest block
func GetHeadlessMaxFeeWeiWithLatestBlock(cfg *config.RocketPoolConfig, rp *rocketpool.RocketPool) (*big.Int, error) {
	if rp != nil {
		// Getting the latest block to estimate the gas price
		latestBlock, err := rp.Client.HeaderByNumber(context.Background(), nil)
		if err != nil || latestBlock.BaseFee == nil {
			if err != nil {
				color.YellowPrintf("Warning: couldn't get gas estimates from the latest block: %s\n", err.Error())
			}
			color.YellowPrintln("Using gas oracles")
		} else {
			// Get the latest block gas + 20%
			gasPrice := big.NewInt(0).Add(latestBlock.BaseFee, big.NewInt(0).Div(big.NewInt(0).Mul(latestBlock.BaseFee, big.NewInt(20)), big.NewInt(100)))
			return gasPrice, nil
		}
	}

	etherscanData, err := etherscan.GetGasPrices()
	if err == nil {
		return etherscanData.FastGwei.ToWei().BigInt(), nil
	}
	return nil, fmt.Errorf("error getting gas estimates. You can try again later or specify fees manually using --maxFee and --maxPrioFee.")
}

// fastMaxFee is the fast suggestion plus the priority fee, so the max fee
// always covers the priority fee.
func fastMaxFee(gasSuggestion etherscan.GasFeeSuggestion, priorityFee units.Gwei) units.Gwei {
	return units.Gwei{Decimal: gasSuggestion.FastGwei.Add(priorityFee.Decimal)}
}

func handleEtherscanGasPrices(gasSuggestion etherscan.GasFeeSuggestion, gasLimits gaslimit.Limits, priorityFee units.Gwei, gasLimit uint64) units.Gwei {

	// Get the total cost range (in ETH) for a given max fee
	costRange := func(maxFee units.Gwei) (units.Eth, units.Eth) {
		if gasLimit != 0 {
			cost := maxCostFromLimit(maxFee, gasLimit).ToEth()
			return cost, cost
		}
		return maxCostFromLimit(maxFee, gasLimits.Estimated).ToEth(), maxCostFromLimit(maxFee, gasLimits.Safe).ToEth()
	}

	fastGwei := fastMaxFee(gasSuggestion, priorityFee)
	fastLowLimit, fastHighLimit := costRange(fastGwei)

	standardGwei := units.Gwei{Decimal: gasSuggestion.StandardGwei.Add(priorityFee.Decimal)}
	standardLowLimit, standardHighLimit := costRange(standardGwei)

	slowGwei := units.Gwei{Decimal: gasSuggestion.SlowGwei.Add(priorityFee.Decimal)}
	slowLowLimit, slowHighLimit := costRange(slowGwei)

	color.LightBluePrintln("+============== Suggested Gas Prices ===============+")
	color.LightBluePrintln("|   Speed   |    Max Fee   |      Total Gas Cost     |")
	color.LightBluePrintf("| Fast      | %-9s | %.6f to %.6f ETH |\n",
		fmt.Sprintf("%.5f gwei", fastGwei), fastLowLimit, fastHighLimit)
	color.LightBluePrintf("| Standard  | %-9s | %.6f to %.6f ETH |\n",
		fmt.Sprintf("%.5f gwei", standardGwei), standardLowLimit, standardHighLimit)
	color.LightBluePrintf("| Slow      | %-9s | %.6f to %.6f ETH |\n",
		fmt.Sprintf("%.5f gwei", slowGwei), slowLowLimit, slowHighLimit)
	color.LightBluePrintln("+====================================================+")
	fmt.Println()

	fmt.Printf("These prices include a maximum priority fee of %s gwei.\n", priorityFee)

	for {
		desiredPrice := prompt.Prompt(
			fmt.Sprintf("Please enter your max fee (including the priority fee) or leave blank for the default of %s gwei:", fastGwei),
			"^(?:[1-9]\\d*|0)?(?:\\.\\d+)?$",
			"Not a valid gas price, try again:")

		if desiredPrice == "" {
			return fastGwei
		}

		desiredFee, err := units.ParseGwei(desiredPrice)
		if err != nil {
			fmt.Printf("Not a valid gas price (%s), try again.\n", err.Error())
			continue
		}
		if !desiredFee.IsPositive() {
			fmt.Println("Max fee must be greater than zero.")
			continue
		}

		return desiredFee
	}

}
