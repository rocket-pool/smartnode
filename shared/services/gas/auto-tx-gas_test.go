package gas

import (
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/units"
	"github.com/shopspring/decimal"
)

func TestLoadAutoTxGas(t *testing.T) {
	cfg := &config.RocketPoolConfig{Smartnode: &config.SmartnodeConfig{}}
	cfg.Smartnode.AutoTxGasThreshold.ID = "autoTx"
	cfg.Smartnode.AutoTxGasThreshold.Value = decimal.RequireFromString("12.5")
	cfg.Smartnode.ManualMaxFee.ID = "maxFee"
	cfg.Smartnode.ManualMaxFee.Value = decimal.NewFromInt(30)
	cfg.Smartnode.PriorityFee.ID = "prio"
	cfg.Smartnode.PriorityFee.Value = decimal.RequireFromString("1.5")

	logger := log.NewColorLogger(0)
	gas := LoadAutoTxGas(cfg, nil, &logger)
	if !gas.Threshold.Equal(decimal.RequireFromString("12.5")) {
		t.Fatalf("threshold = %s, want 12.5", gas.Threshold)
	}
	if gas.MaxFee.Cmp(units.NewGwei(30).ToWei().BigInt()) != 0 {
		t.Fatalf("maxFee = %s, want 30 gwei", gas.MaxFee)
	}
	g := units.GweiFromDecimal(decimal.RequireFromString("1.5"))
	if gas.MaxPriorityFee.Cmp(g.ToWei().BigInt()) != 0 {
		t.Fatalf("maxPriorityFee = %s, want 1.5 gwei", gas.MaxPriorityFee)
	}
}

func TestLoadAutoTxGasDefaults(t *testing.T) {
	cfg := &config.RocketPoolConfig{Smartnode: &config.SmartnodeConfig{}}
	cfg.Smartnode.AutoTxGasThreshold.Value = decimal.Zero
	cfg.Smartnode.ManualMaxFee.Value = decimal.Zero
	cfg.Smartnode.PriorityFee.Value = decimal.Zero

	logger := log.NewColorLogger(0)
	gas := LoadAutoTxGas(cfg, nil, &logger)
	if !gas.Threshold.IsZero() {
		t.Fatalf("threshold = %s, want 0", gas.Threshold)
	}
	if gas.MaxFee != nil {
		t.Fatalf("maxFee = %s, want nil", gas.MaxFee)
	}
	wantPrio := DefaultPriorityFee.ToWei().BigInt()
	if gas.MaxPriorityFee.Cmp(wantPrio) != 0 {
		t.Fatalf("maxPriorityFee = %s, want default %s", gas.MaxPriorityFee, wantPrio)
	}
}

func TestAutoTxGasApply(t *testing.T) {
	logger := log.NewColorLogger(0)
	limits := gaslimit.Limits{Estimated: 100_000, Safe: 150_000}
	maxFee := units.NewGwei(10).ToWei().BigInt()
	prio := units.NewGwei(1).ToWei().BigInt()

	// Fee below the threshold: sent with the manual fee, the priority fee and the safe limit
	g := AutoTxGas{Threshold: units.NewGwei(20), MaxFee: maxFee, MaxPriorityFee: prio}
	opts := &bind.TransactOpts{}
	ok, err := g.Apply(opts, limits, &logger)
	if err != nil || !ok {
		t.Fatalf("Apply = %v, %v; want true, nil", ok, err)
	}
	if opts.GasFeeCap.Cmp(maxFee) != 0 || opts.GasTipCap.Cmp(prio) != 0 || opts.GasLimit != limits.Safe {
		t.Fatalf("opts = %s / %s / %d", opts.GasFeeCap, opts.GasTipCap, opts.GasLimit)
	}

	// Fee at the threshold: declined, opts untouched
	g.Threshold = units.NewGwei(10)
	opts = &bind.TransactOpts{}
	ok, err = g.Apply(opts, limits, &logger)
	if err != nil || ok {
		t.Fatalf("Apply = %v, %v; want false, nil", ok, err)
	}
	if opts.GasFeeCap != nil || opts.GasLimit != 0 {
		t.Fatal("declined Apply changed opts")
	}

	// Fee at the threshold with a bypass: sent anyway, with the same fees and limit
	opts = &bind.TransactOpts{}
	ok, err = g.BypassingThreshold("NOTICE: bypassing").Apply(opts, limits, &logger)
	if err != nil || !ok {
		t.Fatalf("bypassing Apply = %v, %v; want true, nil", ok, err)
	}
	if opts.GasFeeCap.Cmp(maxFee) != 0 || opts.GasTipCap.Cmp(prio) != 0 || opts.GasLimit != limits.Safe {
		t.Fatalf("bypassing opts = %s / %s / %d", opts.GasFeeCap, opts.GasTipCap, opts.GasLimit)
	}
}
