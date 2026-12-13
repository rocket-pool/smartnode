package services

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/fatih/color"

	"github.com/rocket-pool/smartnode/bindings/types"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/beacon/client"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/types/api"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

const bnContainerName string = "eth2"

var _ beacon.Client = (*BeaconClientManager)(nil)

// This is a proxy for multiple Beacon clients, providing natural fallback support if one of them fails.
type BeaconClientManager struct {
	primaryBc       beacon.Client
	fallbackBc      beacon.Client
	logger          log.ColorLogger
	primaryReady    bool
	fallbackReady   bool
	ignoreSyncCheck bool
	preferFallback  bool

	// static, when non-nil, satisfies every public method of this manager
	// directly from the provided client instead of dialling a live beacon
	// node. It is set by NewStaticBeaconClientManager and used when the
	// daemon is running in --network-state mode.
	static beacon.Client
}

// NewStaticBeaconClientManager returns a BeaconClientManager whose public
// methods all delegate to the provided beacon.Client. No network
// connections are established.
func NewStaticBeaconClientManager(static beacon.Client) *BeaconClientManager {
	return &BeaconClientManager{
		static:        static,
		primaryReady:  true,
		fallbackReady: false,
	}
}

// This is a signature for a wrapped Beacon client function that only returns an error
type bcFunction0 func(beacon.Client) error

// Creates a new BeaconClientManager instance based on the Rocket Pool config
func NewBeaconClientManager(cfg *config.RocketPoolConfig) (*BeaconClientManager, error) {

	// Primary CC
	var primaryProvider string
	var selectedCC cfgtypes.ConsensusClient
	if cfg.IsNativeMode {
		primaryProvider = cfg.Native.CcHttpUrl.Value.(string)
		selectedCC = cfg.Native.ConsensusClient.Value.(cfgtypes.ConsensusClient)
	} else if cfg.ConsensusClientMode.Value.(cfgtypes.Mode) == cfgtypes.Mode_Local {
		primaryProvider = fmt.Sprintf("http://%s:%d", bnContainerName, cfg.ConsensusCommon.ApiPort.Value.(uint16))
		selectedCC = cfg.ConsensusClient.Value.(cfgtypes.ConsensusClient)
	} else if cfg.ConsensusClientMode.Value.(cfgtypes.Mode) == cfgtypes.Mode_External {
		selectedConsensusConfig, err := cfg.GetSelectedConsensusClientConfig()
		if err != nil {
			return nil, err
		}
		primaryProvider = selectedConsensusConfig.(cfgtypes.ExternalConsensusConfig).GetApiUrl()
		selectedCC = cfg.ExternalConsensusClient.Value.(cfgtypes.ConsensusClient)
	} else {
		return nil, fmt.Errorf("Unknown Consensus client mode '%v'", cfg.ConsensusClientMode.Value)
	}

	// Fallback CC
	var fallbackProvider string
	var preferFallback bool
	if cfg.UseFallbackClients.Value == true {
		if cfg.IsNativeMode {
			fallbackProvider = cfg.FallbackNormal.CcHttpUrl.Value.(string)
		} else {
			switch selectedCC {
			case cfgtypes.ConsensusClient_Prysm:
				fallbackProvider = cfg.FallbackPrysm.CcHttpUrl.Value.(string)
			default:
				fallbackProvider = cfg.FallbackNormal.CcHttpUrl.Value.(string)
			}
		}
		preferFallback = cfg.PreferFallback.Value == true
	}

	var primaryBc beacon.Client
	var fallbackBc beacon.Client
	primaryBc = client.NewStandardHttpClient(primaryProvider)
	if fallbackProvider != "" {
		fallbackBc = client.NewStandardHttpClient(fallbackProvider)
	}

	logger := log.NewColorLogger(color.FgHiBlue)
	if preferFallback {
		logger.Println("Prefer Fallback Clients is enabled; Beacon client requests will use the fallback pair first.")
	}

	return &BeaconClientManager{
		primaryBc:      primaryBc,
		fallbackBc:     fallbackBc,
		logger:         logger,
		primaryReady:   true,
		fallbackReady:  fallbackBc != nil,
		preferFallback: preferFallback,
	}, nil

}

/// ======================
/// BeaconClient Functions
/// ======================

// Get the client's process mode
func (m *BeaconClientManager) GetClientType() (beacon.BeaconClientType, error) {
	result, err := m.runFunction1(func(client beacon.Client) (beacon.BeaconClientType, error) {
		return client.GetClientType()
	})
	if err != nil {
		return beacon.Unknown, err
	}
	return result, nil
}

// Get the client's sync status
func (m *BeaconClientManager) GetSyncStatus() (beacon.SyncStatus, error) {
	return m.runFunction1(func(client beacon.Client) (beacon.SyncStatus, error) {
		return client.GetSyncStatus()
	})
}

// Get the Beacon configuration
func (m *BeaconClientManager) GetEth2Config() (beacon.Eth2Config, error) {
	return m.runFunction1(func(client beacon.Client) (beacon.Eth2Config, error) {
		return client.GetEth2Config()
	})
}

// Get the eth2 deposit contract info
func (m *BeaconClientManager) GetEth2DepositContract() (beacon.Eth2DepositContract, error) {
	return m.runFunction1(func(client beacon.Client) (beacon.Eth2DepositContract, error) {
		return client.GetEth2DepositContract()
	})
}

// Get the attestations in a Beacon chain block
func (m *BeaconClientManager) GetAttestations(blockId string) ([]beacon.AttestationInfo, bool, error) {
	return m.runFunction2(func(client beacon.Client) ([]beacon.AttestationInfo, bool, error) {
		return client.GetAttestations(blockId)
	})
}

// Get a Beacon chain block
func (m *BeaconClientManager) GetBeaconBlock(blockId string) (beacon.BeaconBlock, bool, error) {
	return m.runFunction2(func(client beacon.Client) (beacon.BeaconBlock, bool, error) {
		return client.GetBeaconBlock(blockId)
	})
}

func (m *BeaconClientManager) GetBeaconBlockHeader(blockId string) (beacon.BeaconBlockHeader, bool, error) {
	return m.runFunction2(func(client beacon.Client) (beacon.BeaconBlockHeader, bool, error) {
		return client.GetBeaconBlockHeader(blockId)
	})
}

// Get the Beacon chain's head information
func (m *BeaconClientManager) GetBeaconHead() (beacon.BeaconHead, error) {
	return m.runFunction1(func(client beacon.Client) (beacon.BeaconHead, error) {
		return client.GetBeaconHead()
	})
}

// Get the Beacon State information
func (m *BeaconClientManager) GetBeaconStateSSZ(slot uint64) (*beacon.BeaconStateSSZ, error) {
	return m.runFunction1(func(client beacon.Client) (*beacon.BeaconStateSSZ, error) {
		return client.GetBeaconStateSSZ(slot)
	})
}

// Get deneb beacon block by slot
func (m *BeaconClientManager) GetBeaconBlockSSZ(slot uint64) (*beacon.BeaconBlockSSZ, bool, error) {
	return m.runFunction2(func(client beacon.Client) (*beacon.BeaconBlockSSZ, bool, error) {
		return client.GetBeaconBlockSSZ(slot)
	})
}

// Get a validator's status by its index
func (m *BeaconClientManager) GetValidatorStatusByIndex(index string, opts *beacon.ValidatorStatusOptions) (beacon.ValidatorStatus, error) {
	return m.runFunction1(func(client beacon.Client) (beacon.ValidatorStatus, error) {
		return client.GetValidatorStatusByIndex(index, opts)
	})
}

// Get a validator's status by its pubkey
func (m *BeaconClientManager) GetValidatorStatus(pubkey types.ValidatorPubkey, opts *beacon.ValidatorStatusOptions) (beacon.ValidatorStatus, error) {
	return m.runFunction1(func(client beacon.Client) (beacon.ValidatorStatus, error) {
		return client.GetValidatorStatus(pubkey, opts)
	})
}

func (m *BeaconClientManager) GetAllValidators() ([]beacon.ValidatorStatus, error) {
	return m.runFunction1(func(client beacon.Client) ([]beacon.ValidatorStatus, error) {
		return client.GetAllValidators()
	})
}

// Get the statuses of multiple validators by their pubkeys
func (m *BeaconClientManager) GetValidatorStatuses(pubkeys []types.ValidatorPubkey, opts *beacon.ValidatorStatusOptions) (map[types.ValidatorPubkey]beacon.ValidatorStatus, error) {
	return m.runFunction1(func(client beacon.Client) (map[types.ValidatorPubkey]beacon.ValidatorStatus, error) {
		return client.GetValidatorStatuses(pubkeys, opts)
	})
}

// Get a validator's index
func (m *BeaconClientManager) GetValidatorIndex(pubkey types.ValidatorPubkey) (string, error) {
	return m.runFunction1(func(client beacon.Client) (string, error) {
		return client.GetValidatorIndex(pubkey)
	})
}

// Get a validator's sync duties
func (m *BeaconClientManager) GetValidatorSyncDuties(indices []string, epoch uint64) (map[string]bool, error) {
	return m.runFunction1(func(client beacon.Client) (map[string]bool, error) {
		return client.GetValidatorSyncDuties(indices, epoch)
	})
}

// Get a validator's proposer duties
func (m *BeaconClientManager) GetValidatorProposerDuties(indices []string, epoch uint64) (map[string]uint64, error) {
	return m.runFunction1(func(client beacon.Client) (map[string]uint64, error) {
		return client.GetValidatorProposerDuties(indices, epoch)
	})
}

// Get the Beacon chain's domain data
func (m *BeaconClientManager) GetDomainData(domainType []byte, epoch uint64, useGenesisFork bool) ([]byte, error) {
	return m.runFunction1(func(client beacon.Client) ([]byte, error) {
		return client.GetDomainData(domainType, epoch, useGenesisFork)
	})
}

// Voluntarily exit a validator
func (m *BeaconClientManager) ExitValidator(validatorIndex string, epoch uint64, signature types.ValidatorSignature) error {
	err := m.runFunction0(func(client beacon.Client) error {
		return client.ExitValidator(validatorIndex, epoch, signature)
	})
	return err
}

// Close the connection to the Beacon client
func (m *BeaconClientManager) Close() error {
	err := m.runFunction0(func(client beacon.Client) error {
		return client.Close()
	})
	return err
}

// Get the EL data for a CL block
func (m *BeaconClientManager) GetEth1DataForEth2Block(blockId string) (beacon.Eth1Data, bool, error) {
	return m.runFunction2(func(client beacon.Client) (beacon.Eth1Data, bool, error) {
		return client.GetEth1DataForEth2Block(blockId)
	})
}

// Get the attestation committees for an epoch
func (m *BeaconClientManager) GetCommitteesForEpoch(epoch *uint64) (beacon.Committees, error) {
	return m.runFunction1(func(client beacon.Client) (beacon.Committees, error) {
		return client.GetCommitteesForEpoch(epoch)
	})
}

func (m *BeaconClientManager) GetHistoricalCommitteesForEpoch(epoch uint64) (beacon.Committees, error) {
	return m.runFunction1(func(client beacon.Client) (beacon.Committees, error) {
		return client.GetHistoricalCommitteesForEpoch(epoch)
	})
}

// Change the withdrawal credentials for a validator
func (m *BeaconClientManager) ChangeWithdrawalCredentials(validatorIndex string, fromBlsPubkey types.ValidatorPubkey, toExecutionAddress common.Address, signature types.ValidatorSignature) error {
	err := m.runFunction0(func(client beacon.Client) error {
		return client.ChangeWithdrawalCredentials(validatorIndex, fromBlsPubkey, toExecutionAddress, signature)
	})
	if err != nil {
		return err
	}
	return nil
}

// Get the validator balances for a set of validators at a given slot, with backoff.
func (m *BeaconClientManager) GetValidatorBalancesSafe(indices []string, opts *beacon.ValidatorStatusOptions) (map[string]*big.Int, error) {
	return m.runFunction1(func(client beacon.Client) (map[string]*big.Int, error) {
		return client.GetValidatorBalancesSafe(indices, opts)
	})
}

// Get the validator balances for a set of validators at a given slot
func (m *BeaconClientManager) GetValidatorBalances(indices []string, opts *beacon.ValidatorStatusOptions) (map[string]*big.Int, error) {
	return m.runFunction1(func(client beacon.Client) (map[string]*big.Int, error) {
		return client.GetValidatorBalances(indices, opts)
	})
}

/// ==================
/// Internal Functions
/// ==================

func (m *BeaconClientManager) CheckStatus() *api.ClientManagerStatus {

	// In static mode we have no real beacon clients to probe; report the
	// synthetic "primary is working and synced" status.
	if m.static != nil {
		return &api.ClientManagerStatus{
			FallbackEnabled: false,
			PrimaryClientStatus: api.ClientStatus{
				IsWorking:    true,
				IsSynced:     true,
				SyncProgress: 1,
			},
		}
	}

	status := &api.ClientManagerStatus{
		FallbackEnabled: m.fallbackBc != nil,
	}

	// Ignore the sync check and just use the predefined settings if requested
	if m.ignoreSyncCheck {
		status.PrimaryClientStatus.IsWorking = m.primaryReady
		status.PrimaryClientStatus.IsSynced = m.primaryReady
		if status.FallbackEnabled {
			status.FallbackClientStatus.IsWorking = m.fallbackReady
			status.FallbackClientStatus.IsSynced = m.fallbackReady
		}
		return status
	}

	// Get the primary BC status
	status.PrimaryClientStatus = checkBcStatus(m.primaryBc)

	// Get the fallback BC status if applicable
	if status.FallbackEnabled {
		status.FallbackClientStatus = checkBcStatus(m.fallbackBc)
	}

	// Flag the ready clients
	m.primaryReady = (status.PrimaryClientStatus.IsWorking && status.PrimaryClientStatus.IsSynced)
	m.fallbackReady = (status.FallbackEnabled && status.FallbackClientStatus.IsWorking && status.FallbackClientStatus.IsSynced)

	return status

}

// Check the client status
func checkBcStatus(client beacon.Client) api.ClientStatus {

	status := api.ClientStatus{}

	// Get the fallback's sync progress
	syncStatus, err := client.GetSyncStatus()
	if err != nil {
		status.Error = fmt.Sprintf("Sync progress check failed with [%s]", err.Error())
		status.IsSynced = false
		status.IsWorking = false
		return status
	}

	// Return the sync status
	if !syncStatus.Syncing {
		status.IsWorking = true
		status.IsSynced = true
		status.SyncProgress = 1
	} else {
		status.IsWorking = true
		status.IsSynced = false
		status.SyncProgress = syncStatus.Progress
	}
	return status

}

func (m *BeaconClientManager) clientForRole(role clientRole) beacon.Client {
	if role == primaryClient {
		return m.primaryBc
	}
	return m.fallbackBc
}

func (m *BeaconClientManager) logDisconnect(failedName, nextName string, hasNext bool, err error) {
	if hasNext {
		m.logger.Printlnf("WARNING: %s Beacon client disconnected (%s), using %s...", failedName, err.Error(), nextName)
		return
	}
	m.logger.Printlnf("WARNING: %s Beacon client disconnected (%s)", failedName, err.Error())
}

// Attempts to run a function progressively through each client in the preferred order until one succeeds or they all fail.
func (m *BeaconClientManager) runFunction0(function bcFunction0) error {

	// Delegate directly to the static backend when the manager is running in
	// --network-state mode; there are no primary/fallback clients to route
	// through.
	if m.static != nil {
		return function(m.static)
	}

	return tryClients(m.preferFallback, &m.primaryReady, &m.fallbackReady, m.isDisconnected, m.logDisconnect, "Beacon", func(role clientRole) error {
		return function(m.clientForRole(role))
	})
}

// Attempts to run a function progressively through each client in the preferred order until one succeeds or they all fail.
func (m *BeaconClientManager) runFunction1[T any](function func(beacon.Client) (T, error)) (T, error) {
	var result T
	err := m.runFunction0(func(client beacon.Client) error {
		var callErr error
		result, callErr = function(client)
		return callErr
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return result, nil
}

// Attempts to run a function progressively through each client in the preferred order until one succeeds or they all fail.
func (m *BeaconClientManager) runFunction2[T1, T2 any](function func(beacon.Client) (T1, T2, error)) (T1, T2, error) {
	var result1 T1
	var result2 T2
	err := m.runFunction0(func(client beacon.Client) error {
		var callErr error
		result1, result2, callErr = function(client)
		return callErr
	})
	if err != nil {
		var zero1 T1
		var zero2 T2
		return zero1, zero2, err
	}
	return result1, result2, nil
}

// Returns true if the error was a connection failure and a backup client is available
func (m *BeaconClientManager) isDisconnected(err error) bool {
	return strings.Contains(err.Error(), "dial tcp")
}
