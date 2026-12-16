package utils

import (
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/shopspring/decimal"

	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/config"
)

func TestWatchtowerGasApply(t *testing.T) {
	cfg := &config.RocketPoolConfig{Smartnode: &config.SmartnodeConfig{}}
	cfg.Smartnode.WatchtowerMaxFeeOverride.Value = decimal.Zero
	cfg.Smartnode.WatchtowerPrioFeeOverride.Value = decimal.Zero
	logger := log.NewColorLogger(0)
	limits := gaslimit.Limits{Estimated: 100_000, Safe: 150_000}

	opts := &bind.TransactOpts{}
	ok, err := WatchtowerGas{Cfg: cfg}.Apply(opts, limits, &logger)
	if err != nil || !ok {
		t.Fatalf("Apply = %v, %v; want true, nil", ok, err)
	}
	if opts.GasFeeCap.Cmp(MinWatchtowerMaxFee.ToWei().BigInt()) != 0 {
		t.Fatalf("GasFeeCap = %s, want the minimum watchtower max fee", opts.GasFeeCap)
	}
	if opts.GasTipCap.Cmp(MinWatchtowerPriorityFee.ToWei().BigInt()) != 0 {
		t.Fatalf("GasTipCap = %s, want the minimum watchtower priority fee", opts.GasTipCap)
	}
	if opts.GasLimit != limits.Safe {
		t.Fatalf("GasLimit = %d, want %d", opts.GasLimit, limits.Safe)
	}
}
