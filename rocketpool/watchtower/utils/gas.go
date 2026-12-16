package utils

import (
	"github.com/ethereum/go-ethereum/accounts/abi/bind"

	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/units"
)

// WatchtowerGas is the gas policy for oDAO duties: a fixed max fee and priority
// fee from the config, and no gas threshold, since the duties can't wait.
type WatchtowerGas struct {
	Cfg *config.RocketPoolConfig
}

var _ rpgas.Policy = WatchtowerGas{}

// Apply sets the watchtower max fee and priority fee. It never declines.
func (g WatchtowerGas) Apply(opts *bind.TransactOpts, limits gaslimit.Limits, logger *log.ColorLogger) (bool, error) {
	maxFee := GetWatchtowerMaxFee(g.Cfg).ToWei()
	limits.PrintAndCheck(false, units.Gwei{}, logger, maxFee, 0) // Prints; never declines without a threshold
	opts.GasFeeCap = maxFee.BigInt()
	opts.GasTipCap = GetWatchtowerPrioFee(g.Cfg).ToWei().BigInt()
	opts.GasLimit = limits.Safe
	return true, nil
}
