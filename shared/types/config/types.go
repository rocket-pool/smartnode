package config

type ContainerID string
type Network string
type Mode string
type ParameterType string
type ExecutionClient string
type ConsensusClient string
type RewardsMode string
type MevRelayID string
type MevSelectionMode string
type NimbusPruningMode string
type PBSubmissionRef int

// Enum to describe which container(s) a parameter impacts, so the Smart Node knows which
// ones to restart upon a settings change
const (
	ContainerID_Unknown      ContainerID = ""
	ContainerID_Node         ContainerID = "node"
	ContainerID_Watchtower   ContainerID = "watchtower"
	ContainerID_Eth1         ContainerID = "eth1"
	ContainerID_Eth2         ContainerID = "eth2"
	ContainerID_Validator    ContainerID = "validator"
	ContainerID_Grafana      ContainerID = "grafana"
	ContainerID_Prometheus   ContainerID = "prometheus"
	ContainerID_Alertmanager ContainerID = "alertmanager"
	ContainerID_Exporter     ContainerID = "exporter"
	ContainerID_MevBoost     ContainerID = "mev-boost"
	ContainerID_CommitBoost  ContainerID = "commit-boost"
)

// Enum to describe which network the system is on
const (
	Network_Unknown Network = ""
	Network_All     Network = "all" // Parameter.Default fallback only; never a selectable network
)

// Enum to describe the mode for a client - local (Docker Mode) or external (Hybrid Mode)
const (
	Mode_Unknown  Mode = ""
	Mode_Local    Mode = "local"
	Mode_External Mode = "external"
)

// APITokenScope controls whether Read routes may be called without a token.
// Write routes always require a write-scoped token. This is server policy,
// not the privilege of an individual token.
type APITokenScope string

const (
	APITokenScope_All       APITokenScope = "all"       // Read and Write require a token
	APITokenScope_Sensitive APITokenScope = "sensitive" // unauthenticated reads; Write still requires a write token
)

// Enum to describe the mode for a client - local (Docker Mode) or external (Hybrid Mode)
const (
	PruningMode_HistoryExpiry        Mode = "historyExpiry"
	PruningMode_RollingHistoryExpiry Mode = "rollingHistoryExpiry"
	PruningMode_FullNode             Mode = "fullNode"
	PruningMode_Archive              Mode = "archive"

	// RollingHistoryBlockRetention is about one year of post-merge slots
	// (82125 epochs * 32 slots)
	RollingHistoryBlockRetention uint64 = 2628000
)

// Enum to describe which data type a parameter's value will have, which
// informs the corresponding UI element and value validation
const (
	ParameterType_Unknown ParameterType = ""
	ParameterType_Int     ParameterType = "int"
	ParameterType_Uint16  ParameterType = "uint16"
	ParameterType_Uint    ParameterType = "uint"
	ParameterType_String  ParameterType = "string"
	ParameterType_Bool    ParameterType = "bool"
	ParameterType_Choice  ParameterType = "choice"
	// An exact, non-negative decimal number, stored as a decimal.Decimal.
	// Parameters of this type must set DecimalPlaces.
	ParameterType_Decimal ParameterType = "decimal"
)

// Enum to describe the Execution client options
const (
	ExecutionClient_Unknown    ExecutionClient = ""
	ExecutionClient_Geth       ExecutionClient = "geth"
	ExecutionClient_Nethermind ExecutionClient = "nethermind"
	ExecutionClient_Besu       ExecutionClient = "besu"
	ExecutionClient_Reth       ExecutionClient = "reth"
	ExecutionClient_Erigon     ExecutionClient = "erigon"
	ExecutionClient_Ethrex     ExecutionClient = "ethrex"
)

// Enum to describe the Consensus client options
const (
	ConsensusClient_Unknown    ConsensusClient = ""
	ConsensusClient_Lighthouse ConsensusClient = "lighthouse"
	ConsensusClient_Lodestar   ConsensusClient = "lodestar"
	ConsensusClient_Nimbus     ConsensusClient = "nimbus"
	ConsensusClient_Prysm      ConsensusClient = "prysm"
	ConsensusClient_Teku       ConsensusClient = "teku"
)

// Enum to describe the rewards tree acquisition modes
const (
	RewardsMode_Unknown  RewardsMode = ""
	RewardsMode_Download RewardsMode = "download"
	RewardsMode_Generate RewardsMode = "generate"
)

const (
	PBSubmission_6AM PBSubmissionRef = 1713420000
)

// Enum to identify MEV-boost relays
const (
	MevRelayID_Unknown            MevRelayID = ""
	MevRelayID_Flashbots          MevRelayID = "flashbots"
	MevRelayID_BloxrouteEthical   MevRelayID = "bloxrouteEthical"
	MevRelayID_BloxrouteRegulated MevRelayID = "bloxrouteRegulated"
	MevRelayID_Ultrasound         MevRelayID = "ultrasound"
	MevRelayID_UltrasoundFiltered MevRelayID = "ultrasoundFiltered"
	MevRelayID_Aestus             MevRelayID = "aestus"
	MevRelayID_TitanGlobal        MevRelayID = "titanGlobal"
	MevRelayID_TitanRegional      MevRelayID = "titanRegional"
	MevRelayID_BTCSOfac           MevRelayID = "btcsOfac"
)

// Enum to describe MEV-Boost relay selection mode
const (
	MevSelectionMode_Profile MevSelectionMode = "profile"
	MevSelectionMode_Relay   MevSelectionMode = "relay"
)

// Enum to describe Nimbus pruning modes
const (
	NimbusPruningMode_Archive NimbusPruningMode = "archive"
	NimbusPruningMode_Prune   NimbusPruningMode = "prune"
)

type Config interface {
	GetConfigTitle() string
	GetParameters() []*Parameter
}

// Interface for common Consensus configurations
type ConsensusConfig interface {
	GetBeaconNodeImage() string
	GetValidatorImage() string
	GetName() string
}

// Interface for Local Consensus configurations
type LocalConsensusConfig interface {
	GetUnsupportedCommonParams() []string
}

// Interface for External Consensus configurations
type ExternalConsensusConfig interface {
	GetApiUrl() string
	GetSuggestedBlockGasLimit() string
}

// A setting that has changed
type ChangedSetting struct {
	Name               string
	OldValue           string
	NewValue           string
	AffectedContainers map[ContainerID]bool
}

type UrlMap map[Network]string

func (urlMap UrlMap) UrlExists(network Network) bool {
	if url, exists := urlMap[network]; exists && url != "" {
		return true
	}
	return false
}

// A MEV relay
type MevRelay struct {
	ID          MevRelayID
	Name        string
	Description string
	Urls        UrlMap
	Regulated   bool
}
