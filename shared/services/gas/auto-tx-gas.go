package gas

import (
	"math/big"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/math"
	"github.com/rocket-pool/smartnode/shared/services/config"
)

// AutoTxGas is the node-task view of the Smartnode auto-tx gas settings.
type AutoTxGas struct {
	ThresholdGwei  float64
	MaxFee         *big.Int
	MaxPriorityFee *big.Int
}

// LoadAutoTxGas reads the auto-tx gas threshold, manual max fee, and priority
// fee from cfg. A missing or zero priority fee is replaced with the default
// and logged as a warning. A zero max fee is returned as a nil *big.Int so
// callers can fall back to oracle pricing.
func LoadAutoTxGas(cfg *config.RocketPoolConfig, logger *log.ColorLogger) AutoTxGas {
	thresholdGwei := cfg.Smartnode.AutoTxGasThreshold.Value.(float64)

	maxFeeGwei := cfg.Smartnode.ManualMaxFee.Value.(float64)
	var maxFee *big.Int
	if maxFeeGwei != 0 {
		maxFee = math.GweiToWei(maxFeeGwei)
	}

	priorityFeeGwei := cfg.Smartnode.PriorityFee.Value.(float64)
	var maxPriorityFee *big.Int
	if priorityFeeGwei == 0 {
		logger.Printlnf("WARNING: priority fee was missing or 0, setting a default of %.2f.", DefaultPriorityFeeGwei)
		maxPriorityFee = math.GweiToWei(DefaultPriorityFeeGwei)
	} else {
		maxPriorityFee = math.GweiToWei(priorityFeeGwei)
	}

	return AutoTxGas{
		ThresholdGwei:  thresholdGwei,
		MaxFee:         maxFee,
		MaxPriorityFee: maxPriorityFee,
	}
}

// Checks if the user-inputted priorityFee is greater than the oracle based maxFee
// If so, return the min(priorityFee, 25% of the oracle based maxFee)
func GetPriorityFee(priorityFee *big.Int, maxFee *big.Int) *big.Int {
	// Check if priorityFee is less than maxFee
	if priorityFee.Cmp(maxFee) < 0 {
		return priorityFee
	}

	quarterMaxFee := new(big.Int).Div(maxFee, big.NewInt(4))

	// Gets the min(priorityFee, 25% of the oracle based maxFee)
	if priorityFee.Cmp(quarterMaxFee) < 0 {
		return priorityFee
	}
	return quarterMaxFee
}
