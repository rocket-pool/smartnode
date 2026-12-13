package node

import (
	"math/big"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/units"
)

// autoTxGas is the node-task view of the Smartnode auto-tx gas settings.
type autoTxGas struct {
	threshold      units.Gwei // Zero disables automatic transactions
	maxFee         *big.Int
	maxPriorityFee *big.Int
}

// loadAutoTxGas reads the auto-tx gas threshold, manual max fee, and priority
// fee from cfg. A missing or zero priority fee is replaced with the default
// and logged as a warning. A zero max fee is returned as a nil *big.Int so
// callers can fall back to oracle pricing.
func loadAutoTxGas(cfg *config.RocketPoolConfig, logger *log.ColorLogger) autoTxGas {
	var maxFee *big.Int
	if manualMaxFee := cfg.Smartnode.GetManualMaxFee(); manualMaxFee.IsPositive() {
		maxFee = manualMaxFee.ToWei().BigInt()
	}

	priorityFee := cfg.Smartnode.GetPriorityFee()
	if priorityFee.IsZero() {
		logger.Printlnf("WARNING: priority fee was missing or 0, setting a default of %s gwei.", rpgas.DefaultPriorityFee)
		priorityFee = rpgas.DefaultPriorityFee
	}

	return autoTxGas{
		threshold:      cfg.Smartnode.GetAutoTxGasThreshold(),
		maxFee:         maxFee,
		maxPriorityFee: priorityFee.ToWei().BigInt(),
	}
}
