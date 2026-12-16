package gas

import (
	"math/big"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/units"
)

// AutoTxGas is the node-task view of the Smartnode auto-tx gas settings.
type AutoTxGas struct {
	Threshold      units.Gwei // Zero disables automatic transactions
	MaxFee         *big.Int
	MaxPriorityFee *big.Int
}

// LoadAutoTxGas reads the auto-tx gas threshold, manual max fee, and priority
// fee from cfg. A missing or zero priority fee is replaced with the default
// and logged as a warning. A zero max fee is returned as a nil *big.Int so
// callers can fall back to oracle pricing.
func LoadAutoTxGas(cfg *config.RocketPoolConfig, logger *log.ColorLogger) AutoTxGas {
	var maxFee *big.Int
	if manualMaxFee := cfg.Smartnode.GetManualMaxFee(); manualMaxFee.IsPositive() {
		maxFee = manualMaxFee.ToWei().BigInt()
	}

	priorityFee := cfg.Smartnode.GetPriorityFee()
	if priorityFee.IsZero() {
		logger.Printlnf("WARNING: priority fee was missing or 0, setting a default of %s gwei.", DefaultPriorityFee)
		priorityFee = DefaultPriorityFee
	}

	return AutoTxGas{
		Threshold:      cfg.Smartnode.GetAutoTxGasThreshold(),
		MaxFee:         maxFee,
		MaxPriorityFee: priorityFee.ToWei().BigInt(),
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
