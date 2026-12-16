package gas

import (
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/units"
)

// AutoTxGas is the node-task view of the Smartnode auto-tx gas settings.
type AutoTxGas struct {
	Threshold      units.Gwei // Zero disables automatic transactions
	MaxFee         *big.Int   // Nil means use the oracle's suggested fee
	MaxPriorityFee *big.Int

	cfg          *config.RocketPoolConfig
	rp           *rocketpool.RocketPool
	bypassNotice string // Set by BypassingThreshold
}

var _ Policy = AutoTxGas{}

// LoadAutoTxGas reads the auto-tx gas threshold, manual max fee, and priority
// fee from cfg. A missing or zero priority fee is replaced with the default
// and logged as a warning. A zero max fee is returned as a nil *big.Int so
// callers can fall back to oracle pricing.
func LoadAutoTxGas(cfg *config.RocketPoolConfig, rp *rocketpool.RocketPool, logger *log.ColorLogger) AutoTxGas {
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
		cfg:            cfg,
		rp:             rp,
	}
}

// BypassingThreshold returns a copy of g that sends the transaction even when
// the fee is not below the threshold, logging notice instead of declining. It
// is for duties that can't wait for gas prices to come down.
func (g AutoTxGas) BypassingThreshold(notice string) AutoTxGas {
	g.bypassNotice = notice
	return g
}

// Apply uses the manual max fee, or the oracle's suggestion if none is set, and
// declines the transaction if that fee is not below the auto-tx threshold.
func (g AutoTxGas) Apply(opts *bind.TransactOpts, limits gaslimit.Limits, logger *log.ColorLogger) (bool, error) {
	maxFee := g.MaxFee
	if maxFee == nil || maxFee.Sign() == 0 {
		var err error
		maxFee, err = GetHeadlessMaxFeeWeiWithLatestBlock(g.cfg, g.rp)
		if err != nil {
			return false, err
		}
	}
	if !limits.PrintAndCheck(true, g.Threshold, logger, units.NewWei(maxFee), 0) {
		if g.bypassNotice == "" {
			return false, nil
		}
		logger.Println(g.bypassNotice)
	}
	opts.GasFeeCap = maxFee
	opts.GasTipCap = GetPriorityFee(g.MaxPriorityFee, maxFee)
	opts.GasLimit = limits.Safe
	return true, nil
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
