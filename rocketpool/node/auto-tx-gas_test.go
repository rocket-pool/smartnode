package node

import (
	"testing"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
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
	gas := loadAutoTxGas(cfg, &logger)
	if !gas.threshold.Equal(decimal.RequireFromString("12.5")) {
		t.Fatalf("threshold = %s, want 12.5", gas.threshold)
	}
	if gas.maxFee.Cmp(units.NewGwei(30).ToWei().BigInt()) != 0 {
		t.Fatalf("maxFee = %s, want 30 gwei", gas.maxFee)
	}
	g := units.GweiFromDecimal(decimal.RequireFromString("1.5"))
	if gas.maxPriorityFee.Cmp(g.ToWei().BigInt()) != 0 {
		t.Fatalf("maxPriorityFee = %s, want 1.5 gwei", gas.maxPriorityFee)
	}
}

func TestLoadAutoTxGasDefaults(t *testing.T) {
	cfg := &config.RocketPoolConfig{Smartnode: &config.SmartnodeConfig{}}
	cfg.Smartnode.AutoTxGasThreshold.Value = decimal.Zero
	cfg.Smartnode.ManualMaxFee.Value = decimal.Zero
	cfg.Smartnode.PriorityFee.Value = decimal.Zero

	logger := log.NewColorLogger(0)
	gas := loadAutoTxGas(cfg, &logger)
	if !gas.threshold.IsZero() {
		t.Fatalf("threshold = %s, want 0", gas.threshold)
	}
	if gas.maxFee != nil {
		t.Fatalf("maxFee = %s, want nil", gas.maxFee)
	}
	wantPrio := rpgas.DefaultPriorityFee.ToWei().BigInt()
	if gas.maxPriorityFee.Cmp(wantPrio) != 0 {
		t.Fatalf("maxPriorityFee = %s, want default %s", gas.maxPriorityFee, wantPrio)
	}
}
