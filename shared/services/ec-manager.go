package services

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/fatih/color"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	clicolor "github.com/rocket-pool/smartnode/rocketpool-cli/cli/color"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/types/api"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
	"github.com/rocket-pool/smartnode/shared/units"
)

var _ rocketpool.ExecutionClient = (*ExecutionClientManager)(nil)

// This is a proxy for multiple ETH clients, providing natural fallback support if one of them fails.
type ExecutionClientManager struct {
	primaryEcUrl    string
	fallbackEcUrl   string
	primaryEc       *EthClient
	fallbackEc      *EthClient
	logger          log.ColorLogger
	primaryReady    bool
	fallbackReady   bool
	ignoreSyncCheck bool
	preferFallback  bool

	// static, when non-nil, satisfies every public method of this manager
	// directly from the provided client instead of dialling a live EC.
	// It is set by NewStaticExecutionClientManager and used when the daemon
	// is running in --network-state mode.
	static rocketpool.ExecutionClient
}

// NewStaticExecutionClientManager returns an ExecutionClientManager whose
// public methods all delegate to the provided ExecutionClient. No network
// connections are established.
func NewStaticExecutionClientManager(static rocketpool.ExecutionClient) *ExecutionClientManager {
	return &ExecutionClientManager{
		static:        static,
		primaryReady:  true,
		fallbackReady: false,
	}
}

// Creates a new ExecutionClientManager instance based on the Rocket Pool config
func NewExecutionClientManager(cfg *config.RocketPoolConfig) (*ExecutionClientManager, error) {

	var primaryEcUrl string
	var fallbackEcUrl string
	var preferFallback bool

	// Get the primary EC url
	if cfg.IsNativeMode {
		primaryEcUrl = cfg.Native.EcHttpUrl.Value.(string)
	} else if cfg.ExecutionClientMode.Value.(cfgtypes.Mode) == cfgtypes.Mode_Local {
		primaryEcUrl = fmt.Sprintf("http://%s:%d", config.Eth1ContainerName, cfg.ExecutionCommon.HttpPort.Value)
	} else {
		primaryEcUrl = cfg.ExternalExecution.HttpUrl.Value.(string)
	}

	// Get the fallback EC url, if applicable
	if cfg.UseFallbackClients.Value == true {
		if cfg.IsNativeMode {
			fallbackEcUrl = cfg.FallbackNormal.EcHttpUrl.Value.(string)
		} else {
			cc, _ := cfg.GetSelectedConsensusClient()
			switch cc {
			case cfgtypes.ConsensusClient_Prysm:
				fallbackEcUrl = cfg.FallbackPrysm.EcHttpUrl.Value.(string)
			default:
				fallbackEcUrl = cfg.FallbackNormal.EcHttpUrl.Value.(string)
			}
		}
		preferFallback = cfg.PreferFallback.Value == true
	}

	primaryEc, err := ethclient.Dial(primaryEcUrl)
	if err != nil {
		return nil, fmt.Errorf("error connecting to primary EC at [%s]: %w", primaryEcUrl, err)
	}

	var fallbackEc *ethclient.Client
	if fallbackEcUrl != "" {
		fallbackEc, err = ethclient.Dial(fallbackEcUrl)
		if err != nil {
			return nil, fmt.Errorf("error connecting to fallback EC at [%s]: %w", fallbackEcUrl, err)
		}
	}

	logger := log.NewColorLogger(color.FgYellow)
	if preferFallback {
		logger.Println("Prefer Fallback Clients is enabled; Execution client requests will use the fallback pair first.")
	}

	out := &ExecutionClientManager{
		primaryEcUrl:   primaryEcUrl,
		fallbackEcUrl:  fallbackEcUrl,
		primaryEc:      &EthClient{primaryEc},
		logger:         logger,
		primaryReady:   true,
		fallbackReady:  fallbackEc != nil,
		preferFallback: preferFallback,
	}
	if fallbackEc != nil {
		out.fallbackEc = &EthClient{fallbackEc}
	}
	return out, nil

}

/// ========================
/// ContractCaller Functions
/// ========================

// CodeAt returns the code of the given account. This is needed to differentiate
// between contract internal errors and the local chain being out of sync.
func (p *ExecutionClientManager) CodeAt(ctx context.Context, contract common.Address, blockNumber *big.Int) ([]byte, error) {
	if p.static != nil {
		return p.static.CodeAt(ctx, contract, blockNumber)
	}
	return p.runFunction(func(client *EthClient) ([]byte, error) {
		return client.CodeAt(ctx, contract, blockNumber)
	})
}

// CallContract executes an Ethereum contract call with the specified data as the
// input.
func (p *ExecutionClientManager) CallContract(ctx context.Context, call ethereum.CallMsg, blockNumber *big.Int) ([]byte, error) {
	if p.static != nil {
		return p.static.CallContract(ctx, call, blockNumber)
	}
	return p.runFunction(func(client *EthClient) ([]byte, error) {
		return client.CallContract(ctx, call, blockNumber)
	})
}

/// ============================
/// ContractTransactor Functions
/// ============================

// HeaderByHash returns the block header with the given hash.
func (p *ExecutionClientManager) HeaderByHash(ctx context.Context, hash common.Hash) (*types.Header, error) {
	if p.static != nil {
		return p.static.HeaderByHash(ctx, hash)
	}
	return p.runFunction(func(client *EthClient) (*types.Header, error) {
		return client.HeaderByHash(ctx, hash)
	})
}

// HeaderByNumber returns a block header from the current canonical chain. If number is
// nil, the latest known header is returned.
func (p *ExecutionClientManager) HeaderByNumber(ctx context.Context, number *big.Int) (*types.Header, error) {
	if p.static != nil {
		return p.static.HeaderByNumber(ctx, number)
	}
	return p.runFunction(func(client *EthClient) (*types.Header, error) {
		return client.HeaderByNumber(ctx, number)
	})
}

// BlockByNumber returns a block from the current canonical chain. If number is nil, the latest known block is
// returned.
func (p *ExecutionClientManager) BlockByNumber(ctx context.Context, number *big.Int) (*types.Block, error) {
	if p.static != nil {
		return nil, fmt.Errorf("BlockByNumber is not supported by the static execution client")
	}
	return p.runFunction(func(client *EthClient) (*types.Block, error) {
		return client.BlockByNumber(ctx, number)
	})
}

// PendingCodeAt returns the code of the given account in the pending state.
func (p *ExecutionClientManager) PendingCodeAt(ctx context.Context, account common.Address) ([]byte, error) {
	if p.static != nil {
		return p.static.PendingCodeAt(ctx, account)
	}
	return p.runFunction(func(client *EthClient) ([]byte, error) {
		return client.PendingCodeAt(ctx, account)
	})
}

// PendingNonceAt retrieves the current pending nonce associated with an account.
func (p *ExecutionClientManager) PendingNonceAt(ctx context.Context, account common.Address) (uint64, error) {
	if p.static != nil {
		return p.static.PendingNonceAt(ctx, account)
	}
	return p.runFunction(func(client *EthClient) (uint64, error) {
		return client.PendingNonceAt(ctx, account)
	})
}

// SuggestGasPrice retrieves the currently suggested gas price to allow a timely
// execution of a transaction.
func (p *ExecutionClientManager) SuggestGasPrice(ctx context.Context) (*big.Int, error) {
	if p.static != nil {
		return p.static.SuggestGasPrice(ctx)
	}
	return p.runFunction(func(client *EthClient) (*big.Int, error) {
		return client.SuggestGasPrice(ctx)
	})
}

// SuggestGasTipCap retrieves the currently suggested 1559 priority fee to allow
// a timely execution of a transaction.
func (p *ExecutionClientManager) SuggestGasTipCap(ctx context.Context) (*big.Int, error) {
	if p.static != nil {
		return p.static.SuggestGasTipCap(ctx)
	}
	return p.runFunction(func(client *EthClient) (*big.Int, error) {
		return client.SuggestGasTipCap(ctx)
	})
}

// EstimateGas tries to estimate the gas needed to execute a specific
// transaction based on the current pending state of the backend blockchain.
// There is no guarantee that this is the true gas limit requirement as other
// transactions may be added or removed by miners, but it should provide a basis
// for setting a reasonable default.
func (p *ExecutionClientManager) EstimateGas(ctx context.Context, call ethereum.CallMsg) (gas uint64, err error) {
	if p.static != nil {
		return p.static.EstimateGas(ctx, call)
	}
	return p.runFunction(func(client *EthClient) (uint64, error) {
		return client.EstimateGas(ctx, call)
	})
}

// SendTransaction injects the transaction into the pending pool for execution.
func (p *ExecutionClientManager) SendTransaction(ctx context.Context, tx *types.Transaction) error {
	if p.static != nil {
		return p.static.SendTransaction(ctx, tx)
	}
	return p.runFunction0(func(client *EthClient) error {
		return client.SendTransaction(ctx, tx)
	})
}

/// ==========================
/// ContractFilterer Functions
/// ==========================

// FilterLogs executes a log filter operation, blocking during execution and
// returning all the results in one batch.
//
// TODO(karalabe): Deprecate when the subscription one can return past data too.
func (p *ExecutionClientManager) FilterLogs(ctx context.Context, query ethereum.FilterQuery) ([]types.Log, error) {
	if p.static != nil {
		return p.static.FilterLogs(ctx, query)
	}
	return p.runFunction(func(client *EthClient) ([]types.Log, error) {
		return client.FilterLogs(ctx, query)
	})
}

// SubscribeFilterLogs creates a background log filtering operation, returning
// a subscription immediately, which can be used to stream the found events.
func (p *ExecutionClientManager) SubscribeFilterLogs(ctx context.Context, query ethereum.FilterQuery, ch chan<- types.Log) (ethereum.Subscription, error) {
	if p.static != nil {
		return p.static.SubscribeFilterLogs(ctx, query, ch)
	}
	return p.runFunction(func(client *EthClient) (ethereum.Subscription, error) {
		return client.SubscribeFilterLogs(ctx, query, ch)
	})
}

/// =======================
/// DeployBackend Functions
/// =======================

// TransactionReceipt returns the receipt of a transaction by transaction hash.
// Note that the receipt is not available for pending transactions.
func (p *ExecutionClientManager) TransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error) {
	if p.static != nil {
		return p.static.TransactionReceipt(ctx, txHash)
	}
	return p.runFunction(func(client *EthClient) (*types.Receipt, error) {
		return client.TransactionReceipt(ctx, txHash)
	})
}

/// ================
/// Client functions
/// ================

// BlockNumber returns the most recent block number
func (p *ExecutionClientManager) BlockNumber(ctx context.Context) (uint64, error) {
	if p.static != nil {
		return p.static.BlockNumber(ctx)
	}
	return p.runFunction(func(client *EthClient) (uint64, error) {
		return client.BlockNumber(ctx)
	})
}

// BalanceAt returns the wei balance of the given account.
// The block number can be nil, in which case the balance is taken from the latest known block.
func (p *ExecutionClientManager) BalanceAt(ctx context.Context, account common.Address, blockNumber *big.Int) (units.Wei, error) {
	if p.static != nil {
		return p.static.BalanceAt(ctx, account, blockNumber)
	}
	return p.runFunction(func(client *EthClient) (units.Wei, error) {
		return client.BalanceAt(ctx, account, blockNumber)
	})
}

// TransactionByHash returns the transaction with the given hash.
func (p *ExecutionClientManager) TransactionByHash(ctx context.Context, hash common.Hash) (tx *types.Transaction, isPending bool, err error) {
	if p.static != nil {
		return p.static.TransactionByHash(ctx, hash)
	}
	err = p.runFunction0(func(client *EthClient) error {
		var callErr error
		tx, isPending, callErr = client.TransactionByHash(ctx, hash)
		return callErr
	})
	if err != nil {
		return nil, false, err
	}
	return tx, isPending, nil
}

// NonceAt returns the account nonce of the given account.
// The block number can be nil, in which case the nonce is taken from the latest known block.
func (p *ExecutionClientManager) NonceAt(ctx context.Context, account common.Address, blockNumber *big.Int) (uint64, error) {
	if p.static != nil {
		return p.static.NonceAt(ctx, account, blockNumber)
	}
	return p.runFunction(func(client *EthClient) (uint64, error) {
		return client.NonceAt(ctx, account, blockNumber)
	})
}

// SyncProgress retrieves the current progress of the sync algorithm. If there's
// no sync currently running, it returns nil.
func (p *ExecutionClientManager) SyncProgress(ctx context.Context) (*ethereum.SyncProgress, error) {
	if p.static != nil {
		return p.static.SyncProgress(ctx)
	}
	return p.runFunction(func(client *EthClient) (*ethereum.SyncProgress, error) {
		return client.SyncProgress(ctx)
	})
}

func (p *ExecutionClientManager) LatestBlockTime(ctx context.Context) (time.Time, error) {
	if p.static != nil {
		return p.static.LatestBlockTime(ctx)
	}
	return p.runFunction(func(client *EthClient) (time.Time, error) {
		return client.LatestBlockTime(ctx)
	})
}

// ChainID returns the chain ID of the execution client
func (p *ExecutionClientManager) ChainID(ctx context.Context) (*big.Int, error) {
	if p.static != nil {
		return p.static.ChainID(ctx)
	}
	return p.runFunction(func(client *EthClient) (*big.Int, error) {
		return client.ChainID(ctx)
	})
}

/// ==================
/// Internal functions
/// ==================

func (p *ExecutionClientManager) CheckStatus(cfg *config.RocketPoolConfig) *api.ClientManagerStatus {

	// In static mode we have no real clients to probe; report the synthetic
	// "primary is working and synced" status.
	if p.static != nil {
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
		FallbackEnabled: p.fallbackEc != nil,
	}

	// Ignore the sync check and just use the predefined settings if requested
	if p.ignoreSyncCheck {
		status.PrimaryClientStatus.IsWorking = p.primaryReady
		status.PrimaryClientStatus.IsSynced = p.primaryReady
		if status.FallbackEnabled {
			status.FallbackClientStatus.IsWorking = p.fallbackReady
			status.FallbackClientStatus.IsSynced = p.fallbackReady
		}
		return status
	}

	// Get the primary EC status
	status.PrimaryClientStatus = checkEcStatus(p.primaryEc)

	// Flag if primary client is ready
	p.primaryReady = (status.PrimaryClientStatus.IsWorking && status.PrimaryClientStatus.IsSynced)

	// Get the fallback EC status if applicable
	if status.FallbackEnabled {
		status.FallbackClientStatus = checkEcStatus(p.fallbackEc)
		// Check if fallback is using the expected network
		expectedChainID := cfg.Smartnode.GetChainID()
		if status.FallbackClientStatus.Error == "" && status.FallbackClientStatus.NetworkId != expectedChainID {
			p.fallbackReady = false
			status.FallbackClientStatus.Error = fmt.Sprintf("The fallback client is using a different chain [%s, Chain ID %d] than what your node is configured for [%s, Chain ID %d]", clicolor.Yellow(getNetworkNameFromId(status.FallbackClientStatus.NetworkId)), status.FallbackClientStatus.NetworkId, getNetworkNameFromId(expectedChainID), expectedChainID)
			return status
		}
	}

	p.fallbackReady = (status.FallbackEnabled && status.FallbackClientStatus.IsWorking && status.FallbackClientStatus.IsSynced)

	return status
}

func getNetworkNameFromId(networkId uint) string {
	switch networkId {
	case 1:
		return "Ethereum Mainnet"
	case 560048:
		return "Hoodi Testnet"
	case 7091047534:
		return "Platåberget Devnet"
	default:
		return "Unknown Network"
	}

}

// ecStatusTimeout is the per-call deadline used when probing an EC for its
// network ID, sync progress, or latest block.  10 seconds is long enough to
// tolerate transient load on a healthy client while still returning quickly
// when the client is unresponsive.
const ecStatusTimeout = 10 * time.Second

// Check the client status
func checkEcStatus(client *EthClient) api.ClientStatus {

	status := api.ClientStatus{}

	// Get the NetworkId
	ctx, cancel := context.WithTimeout(context.Background(), ecStatusTimeout)
	networkId, err := client.NetworkID(ctx)
	cancel()
	if err != nil {
		status.Error = fmt.Sprintf("Sync progress check failed with [%s]", err.Error())
		status.IsSynced = false
		status.IsWorking = false
		return status
	}

	if networkId != nil {
		status.NetworkId = uint(networkId.Uint64())
	}

	// Get the sync progress
	ctx, cancel = context.WithTimeout(context.Background(), ecStatusTimeout)
	progress, err := client.SyncProgress(ctx)
	cancel()
	if err != nil {
		status.Error = fmt.Sprintf("Sync progress check failed with [%s]", err.Error())
		status.IsSynced = false
		status.IsWorking = false
		return status
	}

	// Make sure it's up to date
	if progress == nil {

		isUpToDate, blockTime, err := IsSyncWithinThreshold(client)
		if err != nil {
			status.Error = fmt.Sprintf("Error checking if client's sync progress is up to date: [%s]", err.Error())
			status.IsSynced = false
			status.IsWorking = false
			return status
		}

		status.IsWorking = true
		if !isUpToDate {
			status.Error = fmt.Sprintf("Client claims to have finished syncing, but its last block was from %s ago. It likely doesn't have enough peers", time.Since(blockTime))
			status.IsSynced = false
			status.SyncProgress = 0
			return status
		}

		// It's synced and it works!
		status.IsSynced = true
		status.SyncProgress = 1
		return status

	}

	// It's not synced yet, print the progress
	status.IsWorking = true
	status.IsSynced = false

	status.SyncProgress = float64(progress.CurrentBlock) / float64(progress.HighestBlock)
	if status.SyncProgress > 1 {
		status.SyncProgress = 1
	}
	if math.IsNaN(status.SyncProgress) {
		status.SyncProgress = 0
	}

	return status

}

func (p *ExecutionClientManager) clientForRole(role clientRole) *EthClient {
	if role == primaryClient {
		return p.primaryEc
	}
	return p.fallbackEc
}

func (p *ExecutionClientManager) logDisconnect(failedName, nextName string, hasNext bool, err error) {
	if hasNext {
		p.logger.Printlnf("WARNING: %s Execution client disconnected (%s), using %s...", failedName, err.Error(), nextName)
		return
	}
	p.logger.Printlnf("WARNING: %s Execution client disconnected (%s)", failedName, err.Error())
}

// Attempts to run a function progressively through each client in the preferred order until one succeeds or they all fail.
func (p *ExecutionClientManager) runFunction0(function func(*EthClient) error) error {
	return tryClients(p.preferFallback, &p.primaryReady, &p.fallbackReady, p.isDisconnected, p.logDisconnect, "Execution", func(role clientRole) error {
		return function(p.clientForRole(role))
	})
}

// Attempts to run a function progressively through each client in the preferred order until one succeeds or they all fail.
func (p *ExecutionClientManager) runFunction[T any](function func(*EthClient) (T, error)) (T, error) {
	var result T
	err := p.runFunction0(func(client *EthClient) error {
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

// Returns true if the error was a connection failure and a backup client is available
func (p *ExecutionClientManager) isDisconnected(err error) bool {
	return strings.Contains(err.Error(), "dial tcp")
}
