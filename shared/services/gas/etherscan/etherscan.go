package etherscan

import (
	"fmt"
	"io"
	"net/http"

	"github.com/goccy/go-json"
	"github.com/shopspring/decimal"

	"github.com/rocket-pool/smartnode/shared/units"
)

const gasOracleUrl string = "https://api.etherscan.io/v2/api?chainid=1&module=gastracker&action=gasoracle"

// Standard response
type gasOracleResponse struct {
	Status  string          `json:"status"`
	Message string          `json:"message"`
	Result  json.RawMessage `json:"result"`
}

type GasFeeSuggestion struct {
	SlowGwei     units.Gwei
	StandardGwei units.Gwei
	FastGwei     units.Gwei
}

// Get gas prices
func GetGasPrices() (GasFeeSuggestion, error) {

	// Send request
	response, err := http.Get(gasOracleUrl)
	if err != nil {
		return GasFeeSuggestion{}, err
	}
	defer func() {
		_ = response.Body.Close()
	}()

	// Check the response code
	if response.StatusCode != http.StatusOK {
		return GasFeeSuggestion{}, fmt.Errorf("request failed with code %d", response.StatusCode)
	}

	// Get response
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return GasFeeSuggestion{}, err
	}

	// Deserialize response
	var gOResponse gasOracleResponse
	if err := json.Unmarshal(body, &gOResponse); err != nil {
		return GasFeeSuggestion{}, fmt.Errorf("Could not decode Etherscan gas oracle response: %w", err)
	}
	if gOResponse.Status != "1" {
		var errMsg string
		if err := json.Unmarshal(gOResponse.Result, &errMsg); err == nil {
			if errMsg == "Max rate limit reached, please use API Key for higher rate limit" {
				return GasFeeSuggestion{}, fmt.Errorf("Rate limit of 1/5sec applied. Try again in a few seconds.")
			}
			return GasFeeSuggestion{}, fmt.Errorf("Etherscan gas oracle request failed: %s", errMsg)
		}
		return GasFeeSuggestion{}, fmt.Errorf("Could not decode Etherscan gas oracle response: %v", gOResponse)
	}

	// Unmarshal result if response is successful
	var result struct {
		LastBlock       string `json:"lastBlock"`
		SafeGasPrice    string `json:"safeGasPrice"`
		ProposeGasPrice string `json:"proposeGasPrice"`
		FastGasPrice    string `json:"fastGasPrice"`
		SuggestBaseFee  string `json:"suggestBaseFee"`
		GasUsedRatio    string `json:"gasUsedRatio"`
	}
	if err := json.Unmarshal(gOResponse.Result, &result); err != nil {
		return GasFeeSuggestion{}, fmt.Errorf("Could not decode Etherscan gas oracle result: %w", err)
	}

	slow, err := parseGasPrice("SafeGasPrice", result.SafeGasPrice)
	if err != nil {
		return GasFeeSuggestion{}, err
	}
	standard, err := parseGasPrice("ProposeGasPrice", result.ProposeGasPrice)
	if err != nil {
		return GasFeeSuggestion{}, err
	}
	fast, err := parseGasPrice("FastGasPrice", result.FastGasPrice)
	if err != nil {
		return GasFeeSuggestion{}, err
	}

	suggestion := GasFeeSuggestion{
		SlowGwei:     slow,
		StandardGwei: standard,
		FastGwei:     fast,
	}

	// Return
	return suggestion, nil

}

// parseGasPrice parses a gwei price from the oracle exactly, rounded to a whole wei.
func parseGasPrice(name string, value string) (units.Gwei, error) {
	price, err := decimal.NewFromString(value)
	if err != nil {
		return units.Gwei{}, fmt.Errorf("invalid %s: %w", name, err)
	}
	return units.Gwei{Decimal: price}.ToWei().ToGwei(), nil
}
