package rewards

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fatih/color"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool/assets"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

func rulesetForInterval(t *testing.T, cfg *config.RocketPoolConfig, index uint64) uint64 {
	t.Helper()
	logger := log.NewColorLogger(color.Faint)
	generator, err := NewTreeGenerator(&logger, "", nil, cfg, nil, index, time.Time{}, time.Time{}, &SnapshotEnd{}, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	if generator.GetGeneratorRulesetVersion() != generator.GetApproximatorRulesetVersion() {
		t.Fatalf("interval %d: generator v%d != approximator v%d", index, generator.GetGeneratorRulesetVersion(), generator.GetApproximatorRulesetVersion())
	}
	return generator.GetGeneratorRulesetVersion()
}

func TestRulesetStartIntervals(t *testing.T) {
	cfg, err := config.NewRocketPoolConfig("", false)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		network  string
		interval uint64
		ruleset  uint64
	}{
		{"mainnet", 45, 10},
		{"mainnet", 46, 11},
		{"mainnet", 57, 11},
		{"mainnet", 58, 12},
		{"testnet", 309, 11},
		{"testnet", 310, 12},
		{"devnet", 0, 12},
	}
	for _, c := range cases {
		cfg.ChangeNetwork(cfgtypes.Network(c.network))
		if got := rulesetForInterval(t, cfg, c.interval); got != c.ruleset {
			t.Errorf("%s interval %d: got ruleset v%d, want v%d", c.network, c.interval, got, c.ruleset)
		}
	}
}

// An on-disk networks-default.yml from before v12 replaces the embedded one; it must keep v11 instead of
// switching every interval to v12 (a ruleset without a start interval would otherwise start at 0)
func TestRulesetMissingFromNetworksFile(t *testing.T) {
	var lines []string
	skip := 0
	for _, line := range strings.Split(strings.ReplaceAll(string(assets.NetworksDefaultYAML()), "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) == "- version: 12" {
			skip = 2
		}
		if skip > 0 {
			skip--
			continue
		}
		lines = append(lines, line)
	}
	rpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(rpDir, "networks-default.yml"), []byte(strings.Join(lines, "\n")), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.NewRocketPoolConfig(rpDir, false)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ChangeNetwork(cfgtypes.Network("mainnet"))
	if got := rulesetForInterval(t, cfg, 100); got != 11 {
		t.Fatalf("got ruleset v%d, want v11", got)
	}
}
