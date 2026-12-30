package config

import (
	"runtime"

	"github.com/rocket-pool/smartnode/shared/types/config"
)

// Constants
const (
	ethrexEventLogInterval int    = 1000
	ethrexStopSignal       string = "SIGTERM"
)

// Configuration for Ethrex
type EthrexConfig struct {
	Title string `yaml:"-"`

	// Common config.Parameters that Ethrex doesn't support and should be hidden
	UnsupportedCommonParams []string `yaml:"-"`

	// Compatible consensus clients
	CompatibleConsensusClients []config.ConsensusClient `yaml:"-"`

	// The max number of events to query in a single event log query
	EventLogInterval int `yaml:"-"`

	// Size of Ethrex's RocksDB shared block cache in MB (0 = auto)
	CacheSize config.Parameter `yaml:"cacheSize,omitempty"`

	// Max number of P2P peers to connect to
	MaxPeers config.Parameter `yaml:"maxPeers,omitempty"`

	// The container image tag for Ethrex
	ContainerTag config.Parameter `yaml:"containerTag,omitempty"`

	// Custom command line flags
	AdditionalFlags config.Parameter `yaml:"additionalFlags,omitempty"`
}

// Generates a new Ethrex configuration
func NewEthrexConfig(cfg *RocketPoolConfig) *EthrexConfig {
	return &EthrexConfig{
		Title: "Ethrex Settings",

		UnsupportedCommonParams: []string{
			"ethstatsLabel",
			"ethstatsLogin",
		},

		CompatibleConsensusClients: []config.ConsensusClient{
			config.ConsensusClient_Lighthouse,
			config.ConsensusClient_Lodestar,
			config.ConsensusClient_Nimbus,
			config.ConsensusClient_Prysm,
			config.ConsensusClient_Teku,
		},

		EventLogInterval: ethrexEventLogInterval,

		CacheSize: config.Parameter{
			ID:                 "cache",
			Name:               "RocksDB Block Cache Size",
			Description:        "The amount of RAM (in MB) to allocate to Ethrex's RocksDB shared block cache (applies to RocksDB datadirs; new EthrexDB datadirs auto-size their own page cache). Set to 0 to let Ethrex automatically size the cache (40% of available RAM/cgroup limit, clamped to 512 MiB–12 GiB, capped at 8.5 GiB on 8–32 GiB hosts).",
			Type:               config.ParameterType_Uint,
			Default:            map[config.Network]interface{}{config.Network_All: uint64(0)},
			AffectsContainers:  []config.ContainerID{config.ContainerID_Eth1},
			CanBeBlank:         false,
			OverwriteOnUpgrade: false,
		},

		MaxPeers: config.Parameter{
			ID:                 "maxPeers",
			Name:               "Max Peers",
			Description:        "The target maximum number of peers Ethrex should connect to. This can be lowered to improve performance on low-power systems or constrained networks. We recommend keeping it at 12 or higher.",
			Type:               config.ParameterType_Uint16,
			Default:            map[config.Network]interface{}{config.Network_All: calculateEthrexPeers()},
			AffectsContainers:  []config.ContainerID{config.ContainerID_Eth1},
			CanBeBlank:         false,
			OverwriteOnUpgrade: false,
		},

		ContainerTag: config.Parameter{
			ID:                 "containerTag",
			Name:               "Container Tag",
			Description:        "The tag name of the Ethrex container image you want to use.",
			Type:               config.ParameterType_String,
			Default:            cfg.imageTagDefaults(ImageEthrex),
			AffectsContainers:  []config.ContainerID{config.ContainerID_Eth1},
			CanBeBlank:         false,
			OverwriteOnUpgrade: true,
		},

		AdditionalFlags: config.Parameter{
			ID:                 "additionalFlags",
			Name:               "Additional Flags",
			Description:        "Additional custom command line flags you want to pass to Ethrex, to take advantage of other settings that the Smart Node's configuration doesn't cover.",
			Type:               config.ParameterType_String,
			Default:            map[config.Network]interface{}{config.Network_All: ""},
			AffectsContainers:  []config.ContainerID{config.ContainerID_Eth1},
			CanBeBlank:         true,
			OverwriteOnUpgrade: false,
		},
	}
}

// Calculate the default number of Ethrex peers
func calculateEthrexPeers() uint16 {
	if runtime.GOARCH == "arm64" {
		return 50
	}
	return 100
}

// Get the config.Parameters for this config
func (cfg *EthrexConfig) GetParameters() []*config.Parameter {
	return []*config.Parameter{
		&cfg.CacheSize,
		&cfg.MaxPeers,
		&cfg.ContainerTag,
		&cfg.AdditionalFlags,
	}
}

// The title for the config
func (cfg *EthrexConfig) GetConfigTitle() string {
	return cfg.Title
}
