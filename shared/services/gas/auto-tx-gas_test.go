package gas

import (
	"testing"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/math"
	"github.com/rocket-pool/smartnode/shared/services/config"
)

func TestLoadAutoTxGas(t *testing.T) {
	cfg := &config.RocketPoolConfig{Smartnode: &config.SmartnodeConfig{}}
	cfg.Smartnode.AutoTxGasThreshold.ID = "autoTx"
	cfg.Smartnode.AutoTxGasThreshold.Value = 12.5
	cfg.Smartnode.ManualMaxFee.ID = "maxFee"
	cfg.Smartnode.ManualMaxFee.Value = 30.0
	cfg.Smartnode.PriorityFee.ID = "prio"
	cfg.Smartnode.PriorityFee.Value = 1.5

	logger := log.NewColorLogger(0)
	gas := LoadAutoTxGas(cfg, &logger)
	if gas.ThresholdGwei != 12.5 {
		t.Fatalf("threshold = %v, want 12.5", gas.ThresholdGwei)
	}
	if gas.MaxFee.Cmp(math.GweiToWei(30)) != 0 {
		t.Fatalf("maxFee = %s, want 30 gwei", gas.MaxFee)
	}
	if gas.MaxPriorityFee.Cmp(math.GweiToWei(1.5)) != 0 {
		t.Fatalf("maxPriorityFee = %s, want 1.5 gwei", gas.MaxPriorityFee)
	}
}

func TestLoadAutoTxGasDefaults(t *testing.T) {
	cfg := &config.RocketPoolConfig{Smartnode: &config.SmartnodeConfig{}}
	cfg.Smartnode.AutoTxGasThreshold.Value = 0.0
	cfg.Smartnode.ManualMaxFee.Value = 0.0
	cfg.Smartnode.PriorityFee.Value = 0.0

	logger := log.NewColorLogger(0)
	gas := LoadAutoTxGas(cfg, &logger)
	if gas.ThresholdGwei != 0 {
		t.Fatalf("threshold = %v, want 0", gas.ThresholdGwei)
	}
	if gas.MaxFee != nil {
		t.Fatalf("maxFee = %s, want nil", gas.MaxFee)
	}
	wantPrio := math.GweiToWei(DefaultPriorityFeeGwei)
	if gas.MaxPriorityFee.Cmp(wantPrio) != 0 {
		t.Fatalf("maxPriorityFee = %s, want default %s", gas.MaxPriorityFee, wantPrio)
	}
}
