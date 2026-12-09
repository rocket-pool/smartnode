package config

import (
	"bytes"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"text/template"

	"github.com/rocket-pool/smartnode/shared/services/rocketpool/assets"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
	"gopkg.in/yaml.v2"
)

func TestEthrexNetworkScoping(t *testing.T) {
	cfg := mustNewRocketPoolConfig(t, "", false)
	cfg.ExecutionClientMode.Value = cfgtypes.Mode_Local
	cfg.ConsensusClientMode.Value = cfgtypes.Mode_Local
	cfg.ConsensusClient.Value = cfgtypes.ConsensusClient_Lighthouse

	// Allowed on Mainnet and Hoodi (testnet)
	for _, net := range []cfgtypes.Network{"mainnet", "testnet"} {
		cfg.ChangeNetwork(net)
		found := false
		for _, opt := range cfg.ExecutionClient.Options {
			if opt.Value == cfgtypes.ExecutionClient_Ethrex {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected Ethrex to be available on %s", net)
		}
		cfg.ExecutionClient.Value = cfgtypes.ExecutionClient_Ethrex
		if err := cfg.ValidateNetworkClients(); err != nil {
			t.Fatalf("expected Ethrex to validate on %s, got: %v", net, err)
		}
	}

	// Restricted on devnet and plataberget
	for _, net := range []cfgtypes.Network{"devnet", "plataberget"} {
		cfg.ChangeNetwork(net)
		for _, opt := range cfg.ExecutionClient.Options {
			if opt.Value == cfgtypes.ExecutionClient_Ethrex {
				t.Fatalf("did not expect Ethrex in ExecutionClient.Options on %s", net)
			}
		}
		cfg.ExecutionClient.Value = cfgtypes.ExecutionClient_Ethrex
		if err := cfg.ValidateNetworkClients(); err == nil {
			t.Fatalf("expected ValidateNetworkClients to reject Ethrex on %s", net)
		}
	}
}

func TestEthrexConfigAccessorsAndRoundTrip(t *testing.T) {
	cfg := mustNewRocketPoolConfig(t, "", false)
	cfg.ChangeNetwork(cfgtypes.Network("testnet"))
	cfg.ExecutionClientMode.Value = cfgtypes.Mode_Local
	cfg.ExecutionClient.Value = cfgtypes.ExecutionClient_Ethrex
	cfg.ConsensusClientMode.Value = cfgtypes.Mode_Local
	cfg.ConsensusClient.Value = cfgtypes.ConsensusClient_Lighthouse
	cfg.Ethrex.AdditionalFlags.Value = "--p2p.target-peers 40"
	cfg.Ethrex.CacheSize.Value = uint64(2048)

	tag, err := cfg.GetECContainerTag()
	if err != nil {
		t.Fatalf("GetECContainerTag failed: %v", err)
	}
	if !strings.HasPrefix(tag, "ghcr.io/lambdaclass/ethrex:") {
		t.Fatalf("unexpected Ethrex container tag: %q", tag)
	}

	sig, err := cfg.GetECStopSignal()
	if err != nil || sig != "SIGTERM" {
		t.Fatalf("GetECStopSignal = (%q, %v), want (SIGTERM, nil)", sig, err)
	}

	maxPeers, err := cfg.GetECMaxPeers()
	if err != nil || maxPeers == 0 {
		t.Fatalf("GetECMaxPeers = (%d, %v), want non-zero", maxPeers, err)
	}

	flags, err := cfg.GetECAdditionalFlags()
	if err != nil || flags != "--p2p.target-peers 40" {
		t.Fatalf("GetECAdditionalFlags = (%q, %v)", flags, err)
	}

	interval, err := cfg.GetEventLogInterval()
	if err != nil || interval != ethrexEventLogInterval {
		t.Fatalf("GetEventLogInterval = (%d, %v), want %d", interval, err, ethrexEventLogInterval)
	}

	for _, hidden := range []string{"ethstatsLabel", "ethstatsLogin"} {
		if !slices.Contains(cfg.Ethrex.UnsupportedCommonParams, hidden) {
			t.Fatalf("expected %q in Ethrex.UnsupportedCommonParams", hidden)
		}
	}

	serialized := cfg.Serialize()
	restored := mustNewRocketPoolConfig(t, "", false)
	if err := restored.Deserialize(serialized); err != nil {
		t.Fatalf("Deserialize failed: %v", err)
	}
	if restored.ExecutionClient.Value != cfgtypes.ExecutionClient_Ethrex {
		t.Fatalf("restored ExecutionClient = %v, want ethrex", restored.ExecutionClient.Value)
	}
	if restored.Ethrex.CacheSize.Value != uint64(2048) {
		t.Fatalf("restored CacheSize = %v, want 2048", restored.Ethrex.CacheSize.Value)
	}
	if restored.Ethrex.AdditionalFlags.Value != "--p2p.target-peers 40" {
		t.Fatalf("restored AdditionalFlags = %v", restored.Ethrex.AdditionalFlags.Value)
	}
}

func TestEthrexArchiveModeValidation(t *testing.T) {
	cfg := mustNewRocketPoolConfig(t, "", false)
	cfg.ChangeNetwork(cfgtypes.Network("testnet"))
	cfg.ExecutionClientMode.Value = cfgtypes.Mode_Local
	cfg.ExecutionClient.Value = cfgtypes.ExecutionClient_Ethrex
	cfg.ConsensusClientMode.Value = cfgtypes.Mode_Local
	cfg.ConsensusClient.Value = cfgtypes.ConsensusClient_Lighthouse
	cfg.EnableMevBoost.Value = false

	cfg.ExecutionCommon.PruningMode.Value = cfgtypes.PruningMode_Archive
	errs := cfg.Validate()
	hasArchiveErr := false
	for _, e := range errs {
		if strings.Contains(strings.ToLower(e), "archive") {
			hasArchiveErr = true
			break
		}
	}
	if !hasArchiveErr {
		t.Fatalf("expected Validate() to reject Ethrex Archive mode, got: %v", errs)
	}

	for _, mode := range []cfgtypes.Mode{
		cfgtypes.PruningMode_RollingHistoryExpiry,
		cfgtypes.PruningMode_HistoryExpiry,
		cfgtypes.PruningMode_FullNode,
	} {
		cfg.ExecutionCommon.PruningMode.Value = mode
		if errs := cfg.Validate(); len(errs) != 0 {
			t.Fatalf("expected Ethrex with mode %s to pass Validate(), got: %v", mode, errs)
		}
	}
}

func TestEthrexEth1TemplateRender(t *testing.T) {
	cfg := mustNewRocketPoolConfig(t, "", false)
	cfg.ChangeNetwork(cfgtypes.Network("testnet"))
	cfg.ExecutionClientMode.Value = cfgtypes.Mode_Local
	cfg.ExecutionClient.Value = cfgtypes.ExecutionClient_Ethrex
	cfg.ConsensusClientMode.Value = cfgtypes.Mode_Local
	cfg.ConsensusClient.Value = cfgtypes.ConsensusClient_Lighthouse
	cfg.ExecutionCommon.OpenRpcPorts.Value = cfgtypes.RPC_Closed
	cfg.Ethrex.CacheSize.Value = uint64(1024)

	tmplBytes, err := fs.ReadFile(assets.InstallScript().Context, "install/templates/eth1.tmpl")
	if err != nil {
		t.Fatalf("failed to read eth1.tmpl: %v", err)
	}
	tmpl, err := template.New("eth1.tmpl").Parse(string(tmplBytes))
	if err != nil {
		t.Fatalf("failed to parse eth1.tmpl: %v", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, cfg); err != nil {
		t.Fatalf("failed to render eth1.tmpl for Ethrex: %v", err)
	}
	rendered := buf.String()

	for _, want := range []string{
		"stop_signal: SIGTERM",
		"BEACON_NETWORK=hoodi",
		"CLIENT=ethrex",
		"EC_CACHE_SIZE=1024",
	} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("rendered eth1.tmpl missing %q:\n%s", want, rendered)
		}
	}

	var parsed map[string]interface{}
	if err := yaml.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("rendered eth1.tmpl is not valid YAML: %v\n%s", err, rendered)
	}
}
