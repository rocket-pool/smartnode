package gas

import (
	"testing"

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
	gas := LoadAutoTxGas(cfg, &logger)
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
	gas := LoadAutoTxGas(cfg, &logger)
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
