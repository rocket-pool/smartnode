package services

import (
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"sync"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	rpSettings "github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/units"

	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/contracts"
	"github.com/rocket-pool/smartnode/shared/services/passwords"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	lhkeystore "github.com/rocket-pool/smartnode/shared/services/wallet/keystore/lighthouse"
	lokeystore "github.com/rocket-pool/smartnode/shared/services/wallet/keystore/lodestar"
	nmkeystore "github.com/rocket-pool/smartnode/shared/services/wallet/keystore/nimbus"
	prkeystore "github.com/rocket-pool/smartnode/shared/services/wallet/keystore/prysm"
	tkkeystore "github.com/rocket-pool/smartnode/shared/services/wallet/keystore/teku"
	"github.com/rocket-pool/smartnode/shared/types/eth2"
)

// Config
const (
	dockerAPIVersion string = "1.44"
)

// Service instances & initializers
var (
	cfg                  *config.RocketPoolConfig
	passwordManager      *passwords.PasswordManager
	addressManager       *wallet.AddressManager
	nodeWallet           wallet.Wallet
	ecManager            *ExecutionClientManager
	bcManager            *BeaconClientManager
	rocketPool           *rocketpool.RocketPool
	rocketSignerRegistry *contracts.RocketSignerRegistry
	docker               *client.Client

	initCfg                  successOnce
	initPasswordManager      sync.Once
	initAddressManager       sync.Once
	initNodeWallet           successOnce
	initECManager            successOnce
	initBCManager            successOnce
	initRocketPool           successOnce
	initRocketSignerRegistry successOnce
	initDocker               successOnce
)

//
// Service providers
//

func GetConfig(c *cli.Command) (*config.RocketPoolConfig, error) {
	return getConfig(c)
}

func GetPasswordManager(c *cli.Command) (*passwords.PasswordManager, error) {
	cfg, err := getConfig(c)
	if err != nil {
		return nil, err
	}
	return getPasswordManager(cfg), nil
}

func GetWallet(c *cli.Command) (wallet.Wallet, error) {
	cfg, err := getConfig(c)
	if err != nil {
		return nil, err
	}
	pm := getPasswordManager(cfg)
	am := getAddressManager(cfg)
	return getWallet(c, cfg, pm, am, false)
}

func GetHdWallet(c *cli.Command) (wallet.Wallet, error) {
	cfg, err := getConfig(c)
	if err != nil {
		return nil, err
	}
	pm := getPasswordManager(cfg)
	am := getAddressManager(cfg)
	return getWallet(c, cfg, pm, am, true)
}

func GetEthClient(c *cli.Command) (*ExecutionClientManager, error) {
	cfg, err := getConfig(c)
	if err != nil {
		return nil, err
	}
	ec, err := getEthClient(c, cfg)
	if err != nil {
		return nil, err
	}
	return ec, nil
}

func dialProtectedEthClient(url string) (*EthClient, error) {
	ec, err := ethclient.Dial(url)
	if err != nil {
		return nil, err
	}
	return &EthClient{ec}, nil
}

func GetRocketPool(c *cli.Command) (*rocketpool.RocketPool, error) {
	cfg, err := getConfig(c)
	if err != nil {
		return nil, err
	}
	if err := cfg.RequireRocketPoolContracts(); err != nil {
		return nil, err
	}
	var ec rocketpool.ExecutionClient
	if IsStaticStateMode(c) {
		ec, err = getStaticExecutionClient(c, cfg)
	} else if c.Root().Bool("use-protected-api") {
		url := cfg.Smartnode.GetFlashbotsProtectUrl()
		ec, err = dialProtectedEthClient(url)
	} else {
		ec, err = getEthClient(c, cfg)
	}
	if err != nil {
		return nil, err
	}

	return getRocketPool(cfg, ec)
}

func GetRocketSignerRegistry(c *cli.Command) (*contracts.RocketSignerRegistry, error) {
	cfg, err := getConfig(c)
	if err != nil {
		return nil, err
	}
	ec, err := getEthClient(c, cfg)
	if err != nil {
		return nil, err
	}
	return getRocketSignerRegistry(cfg, ec)
}

func GetBeaconClient(c *cli.Command) (*BeaconClientManager, error) {
	cfg, err := getConfig(c)
	if err != nil {
		return nil, err
	}
	return getBeaconClient(c, cfg)
}

func GetDocker(c *cli.Command) (*client.Client, error) {
	err := initDocker.Do(func() error {
		var err error
		docker, err = client.New(client.WithAPIVersion(dockerAPIVersion))
		return err
	})
	if err != nil {
		return nil, err
	}
	return docker, nil
}

func GetBeaconState(bc beacon.Client) (eth2.BeaconState, error) {
	blockToRequest := "finalized"
	var block beacon.BeaconBlock
	var err error
	const maxAttempts = 10
	for attempts := 0; attempts < maxAttempts; attempts++ {
		block, _, err = bc.GetBeaconBlock(blockToRequest)
		if err != nil {
			return nil, err
		}

		if block.HasExecutionPayload {
			break
		}
		if attempts == maxAttempts-1 {
			return nil, fmt.Errorf("failed to find a block with execution payload after %d attempts", maxAttempts)
		}
		blockToRequest = fmt.Sprintf("%d", block.Slot-1)
	}

	// Get the beacon state for that slot
	beaconStateResponse, err := bc.GetBeaconStateSSZ(block.Slot)
	if err != nil {
		return nil, err
	}

	beaconState, err := eth2.NewBeaconState(beaconStateResponse.Data, beaconStateResponse.Size, beaconStateResponse.Fork)
	if err != nil {
		return nil, err
	}
	return beaconState, nil
}

//
// Service instance getters
//

func getConfig(c *cli.Command) (*config.RocketPoolConfig, error) {
	err := initCfg.Do(func() error {
		settingsFile := c.Root().String("settings")
		if settingsFile == "" {
			configDir := c.Root().String("config-path")
			if configDir != "" {
				settingsFile = filepath.Join(configDir, rpSettings.SettingsFile)
			}
		}
		expanded := os.ExpandEnv(settingsFile)
		var err error
		cfg, err = config.LoadFromFile(expanded)
		if err != nil {
			return err
		}
		if cfg == nil {
			return fmt.Errorf("settings file [%s] not found", expanded)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func getPasswordManager(cfg *config.RocketPoolConfig) *passwords.PasswordManager {
	initPasswordManager.Do(func() {
		passwordManager = passwords.NewPasswordManager(os.ExpandEnv(cfg.Smartnode.GetPasswordPath()))
	})
	return passwordManager
}

func getAddressManager(cfg *config.RocketPoolConfig) *wallet.AddressManager {
	initAddressManager.Do(func() {
		addressManager = wallet.NewAddressManager(os.ExpandEnv(cfg.Smartnode.GetNodeAddressPath()))
	})
	return addressManager
}

func getWallet(c *cli.Command, cfg *config.RocketPoolConfig, pm *passwords.PasswordManager, am *wallet.AddressManager, ignoreMasquerade bool) (wallet.Wallet, error) {
	// The --maxFee and --maxPrioFee flags take precedence over the config file
	maxFeeGwei, err := gweiFlagOrDefault(c, "maxFee", cfg.Smartnode.GetManualMaxFee())
	if err != nil {
		return nil, err
	}
	var maxFee *big.Int
	if maxFeeGwei.IsPositive() {
		maxFee = maxFeeGwei.ToWei().BigInt()
	}

	maxPriorityFeeGwei, err := gweiFlagOrDefault(c, "maxPrioFee", cfg.Smartnode.GetPriorityFee())
	if err != nil {
		return nil, err
	}
	var maxPriorityFee *big.Int
	if maxPriorityFeeGwei.IsPositive() {
		maxPriorityFee = maxPriorityFeeGwei.ToWei().BigInt()
	}

	chainId := cfg.Smartnode.GetChainID()
	keychainPath := os.ExpandEnv(cfg.Smartnode.GetValidatorKeychainPath())

	if ignoreMasquerade {
		// Node/watchtower path: cached once for the daemon lifetime, always real HD-derived address.
		err := initNodeWallet.Do(func() error {
			var err error
			nodeWallet, err = wallet.NewHdWallet(os.ExpandEnv(cfg.Smartnode.GetWalletPath()), chainId, maxFee, maxPriorityFee, 0, pm, am)
			if err != nil {
				return err
			}
			nodeWallet.AddKeystore("lighthouse", lhkeystore.NewKeystore(keychainPath, pm))
			nodeWallet.AddKeystore("lodestar", lokeystore.NewKeystore(keychainPath, pm))
			nodeWallet.AddKeystore("nimbus", nmkeystore.NewKeystore(keychainPath, pm))
			nodeWallet.AddKeystore("prysm", prkeystore.NewKeystore(keychainPath, pm))
			nodeWallet.AddKeystore("teku", tkkeystore.NewKeystore(keychainPath, pm))
			return nil
		})
		if err != nil {
			return nil, err
		}
		return nodeWallet, nil
	}

	// CLI path: fresh call so masquerade state is always current.
	w, err := wallet.NewWallet(os.ExpandEnv(cfg.Smartnode.GetNodeAddressPath()), os.ExpandEnv(cfg.Smartnode.GetWalletPath()), chainId, maxFee, maxPriorityFee, 0, pm, am)
	if err != nil {
		return nil, err
	}
	w.AddKeystore("lighthouse", lhkeystore.NewKeystore(keychainPath, pm))
	w.AddKeystore("lodestar", lokeystore.NewKeystore(keychainPath, pm))
	w.AddKeystore("nimbus", nmkeystore.NewKeystore(keychainPath, pm))
	w.AddKeystore("prysm", prkeystore.NewKeystore(keychainPath, pm))
	w.AddKeystore("teku", tkkeystore.NewKeystore(keychainPath, pm))
	return w, nil
}

func getEthClient(c *cli.Command, cfg *config.RocketPoolConfig) (*ExecutionClientManager, error) {
	err := initECManager.Do(func() error {
		if IsStaticStateMode(c) {
			staticEc, err := getStaticExecutionClient(c, cfg)
			if err != nil {
				return err
			}
			ecManager = NewStaticExecutionClientManager(staticEc)
			return nil
		}

		// Create a new client manager
		var err error
		ecManager, err = NewExecutionClientManager(cfg)
		if err == nil {
			// Check if the manager should ignore sync checks and/or default to using the fallback (used by the API container when driven by the CLI)
			if c.Root().Bool("ignore-sync-check") {
				ecManager.ignoreSyncCheck = true
			}
			if c.Root().Bool("force-fallbacks") {
				ecManager.primaryReady = false
			}
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return ecManager, nil
}

// getStaticExecutionClient returns a StaticExecutionClient backed by the
// --network-state snapshot and configured with the chain ID from the current
// SmartnodeConfig.
func getStaticExecutionClient(c *cli.Command, cfg *config.RocketPoolConfig) (*state.StaticExecutionClient, error) {
	ns, err := getStaticState(c)
	if err != nil {
		return nil, err
	}
	chainID := new(big.Int).SetUint64(uint64(cfg.Smartnode.GetChainID()))
	return state.NewStaticExecutionClient(ns, chainID), nil
}

func getRocketPool(cfg *config.RocketPoolConfig, client rocketpool.ExecutionClient) (*rocketpool.RocketPool, error) {
	if err := cfg.RequireRocketPoolContracts(); err != nil {
		return nil, err
	}
	err := initRocketPool.Do(func() error {
		rp, err := rocketpool.NewRocketPool(client, common.HexToAddress(cfg.Smartnode.GetStorageAddress()))
		if err != nil {
			return err
		}
		rp.MulticallAddress = common.HexToAddress(cfg.Smartnode.GetMulticallAddress())
		rocketPool = rp
		return nil
	})
	if err != nil {
		return nil, err
	}
	return rocketPool, nil
}

func getRocketSignerRegistry(cfg *config.RocketPoolConfig, client rocketpool.ExecutionClient) (*contracts.RocketSignerRegistry, error) {
	err := initRocketSignerRegistry.Do(func() error {
		address := cfg.Smartnode.GetRocketSignerRegistryAddress()
		if address == "" {
			return nil
		}
		var err error
		rocketSignerRegistry, err = contracts.NewRocketSignerRegistry(common.HexToAddress(address), client)
		return err
	})
	if err != nil {
		return nil, err
	}
	return rocketSignerRegistry, nil
}

func getBeaconClient(c *cli.Command, cfg *config.RocketPoolConfig) (*BeaconClientManager, error) {
	err := initBCManager.Do(func() error {
		if IsStaticStateMode(c) {
			ns, err := getStaticState(c)
			if err != nil {
				return err
			}
			bcManager = NewStaticBeaconClientManager(state.NewStaticBeaconClient(ns))
			return nil
		}

		// Create a new client manager
		var err error
		bcManager, err = NewBeaconClientManager(cfg)
		if err == nil {
			// Check if the manager should ignore sync checks and/or default to using the fallback (used by the API container when driven by the CLI)
			if c.Root().Bool("ignore-sync-check") {
				bcManager.ignoreSyncCheck = true
			}
			if c.Root().Bool("force-fallbacks") {
				bcManager.primaryReady = false
			}
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return bcManager, nil
}

// Get a gwei amount from a root flag, or the default if the flag is unset or zero
func gweiFlagOrDefault(c *cli.Command, name string, def units.Gwei) (units.Gwei, error) {
	raw := c.Root().String(name)
	if raw == "" {
		return def, nil
	}
	value, err := units.ParseGwei(raw)
	if err != nil {
		return units.Gwei{}, fmt.Errorf("invalid --%s '%s': %w", name, raw, err)
	}
	if value.IsNegative() {
		return units.Gwei{}, fmt.Errorf("invalid --%s '%s': must not be negative", name, raw)
	}
	if value.IsZero() {
		return def, nil
	}
	return value, nil
}

// successOnce is like sync.Once, but a failed initialization is not cached:
// the next call runs f again. This lets the daemons retry when a dependency
// is not ready yet instead of being stuck with a nil service.
type successOnce struct {
	mu   sync.Mutex
	done bool
}

func (o *successOnce) Do(f func() error) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.done {
		return nil
	}
	if err := f(); err != nil {
		return err
	}
	o.done = true
	return nil
}
