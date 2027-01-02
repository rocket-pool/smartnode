package config

import (
	"testing"

	"github.com/rocket-pool/smartnode/shared/services/config/migration"
)

// New configs must start with the gas defaults that the v1.18.9 migration
// moves old configs to.
func TestGasDefaultsMatchMigration(t *testing.T) {
	serialized := map[string]map[string]string{
		"root": {
			"version":  "v1.18.8",
			"isNative": "false",
			"rpDir":    "/tmp",
		},
		"smartnode": {
			"network":                   "mainnet",
			"priorityFee":               "2",
			"minipoolStakeGasThreshold": "150",
		},
	}
	if err := migration.UpdateConfig(serialized); err != nil {
		t.Fatal(err)
	}

	cfg := mustNewRocketPoolConfig(t, "/tmp/rp-test", false)
	if got, want := cfg.Smartnode.GetPriorityFee().String(), serialized["smartnode"]["priorityFee"]; got != want {
		t.Fatalf("default priority fee %s gwei, migrated configs get %s", got, want)
	}
	if got, want := cfg.Smartnode.GetAutoTxGasThreshold().String(), serialized["smartnode"]["minipoolStakeGasThreshold"]; got != want {
		t.Fatalf("default auto-tx gas threshold %s gwei, migrated configs get %s", got, want)
	}
}
