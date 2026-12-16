package node

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/rocket-pool/smartnode/rocketpool/node/checkmegapoolexitrequeststask"
	"github.com/rocket-pool/smartnode/rocketpool/node/checkminipoolexitrequeststask"
	"github.com/rocket-pool/smartnode/rocketpool/node/checkportconnectivitytask"
	"github.com/rocket-pool/smartnode/rocketpool/node/defendchallengeexittask"
	"github.com/rocket-pool/smartnode/rocketpool/node/defendchallengeperformancetask"
	"github.com/rocket-pool/smartnode/rocketpool/node/defendpdaopropstask"
	"github.com/rocket-pool/smartnode/rocketpool/node/distributeminipoolstask"
	"github.com/rocket-pool/smartnode/rocketpool/node/downloadrewardstreestask"
	"github.com/rocket-pool/smartnode/rocketpool/node/managefeerecipienttask"
	"github.com/rocket-pool/smartnode/rocketpool/node/notifyfinalbalancetask"
	"github.com/rocket-pool/smartnode/rocketpool/node/notifyvalidatorexittask"
	"github.com/rocket-pool/smartnode/rocketpool/node/prestakemegapoolvalidatortask"
	"github.com/rocket-pool/smartnode/rocketpool/node/provisionexpressticketstask"
	"github.com/rocket-pool/smartnode/rocketpool/node/setlatestdelegatetask"
	"github.com/rocket-pool/smartnode/rocketpool/node/stakemegapoolvalidatortask"
	"github.com/rocket-pool/smartnode/rocketpool/node/validateprestakedvalidatorstask"
	"github.com/rocket-pool/smartnode/rocketpool/node/verifypdaopropstask"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/fatih/color"
	"github.com/hashicorp/go-version"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/utils"
	"github.com/rocket-pool/smartnode/rocketpool/node/collectors"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/alerting"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	"github.com/rocket-pool/smartnode/shared/services/wallet/keystore/lighthouse"
	"github.com/rocket-pool/smartnode/shared/services/wallet/keystore/nimbus"
	"github.com/rocket-pool/smartnode/shared/services/wallet/keystore/prysm"
	"github.com/rocket-pool/smartnode/shared/services/wallet/keystore/teku"
)

// Config
var (
	tasksInterval, _ = time.ParseDuration("5m")
	taskCooldown, _  = time.ParseDuration("1s")
)

const (
	MaxConcurrentEth1Requests = 200

	MetricsColor        = color.FgHiYellow
	ErrorColor          = color.FgRed
	WarningColor        = color.FgYellow
	ObserveWarningColor = color.FgHiRed
	UpdateColor         = color.FgHiWhite
)

// Register node command
func RegisterCommands(app *cli.Command, name string, aliases []string) {
	app.Commands = append(app.Commands, &cli.Command{
		Name:    name,
		Aliases: aliases,
		Usage:   "Run Rocket Pool node activity daemon",
		Action: func(ctx context.Context, c *cli.Command) error {
			return run(c)
		},
	})
}

// Run daemon
func run(c *cli.Command) error {
	// Create a context that is cancelled on SIGINT/SIGTERM so the HTTP server
	// and other background goroutines can shut down gracefully.
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Initialize loggers
	errorLog := log.NewColorLogger(ErrorColor)
	updateLog := log.NewColorLogger(UpdateColor)
	observeLog := log.NewColorLogger(ObserveWarningColor)

	// Startup problems are logged and retried rather than returned: exiting
	// would only put the container into a restart loop, and would take down
	// the HTTP API the CLI needs to fix whatever is missing.
	cfg, err := services.RetryUntilReady(ctx, &errorLog, "loading the node configuration", func() (*config.RocketPoolConfig, error) {
		return loadConfig(c)
	})
	if err != nil {
		return err
	}

	// Configure
	configureHTTP()

	// Print the current mode
	if cfg.IsNativeMode {
		fmt.Println("Starting node daemon in Native Mode.")
	} else {
		fmt.Println("Starting node daemon in Docker Mode.")
	}

	// Start the HTTP API server immediately so the CLI can reach it while
	// the daemon waits for the wallet and services to become ready.
	startHTTP(ctx, c, cfg)

	if apiOnlyMode(c) {
		fmt.Println("API-only mode: the HTTP API is running and node background tasks will not run.")
		<-ctx.Done()
		return ctx.Err()
	}

	if !cfg.HasRocketPoolContracts() {
		fmt.Println("Rocket Pool contracts are not configured; running the HTTP API without node background tasks.")
		<-ctx.Done()
		return ctx.Err()
	}

	d, err := services.RetryUntilReady(ctx, &errorLog, "starting the node daemon", func() (*nodeDaemon, error) {
		return newNodeDaemon(ctx, c, cfg, &updateLog)
	})
	if err != nil {
		return err
	}
	rp := d.rp
	nodeAccount := d.nodeAccount
	protocolVersion := d.protocolVersion
	isObserveMode := d.isObserveMode
	m := d.stateProvider
	stateLocker := collectors.NewStateLocker()

	// Wait group to handle the various threads
	wg := new(sync.WaitGroup)
	wg.Add(2)

	// Run task loop
	go func() {
		defer wg.Done()
		// we assume clients are synced on startup so that we don't send unnecessary alerts
		wasExecutionClientSynced := true
		wasBeaconClientSynced := true
		for {
			// Exit if the process received SIGINT/SIGTERM
			select {
			case <-ctx.Done():
				return
			default:
			}

			// Check the EC status
			err := services.WaitEthClientSynced(c, false) // Force refresh the primary / fallback EC status
			if err != nil {
				wasExecutionClientSynced = false
				errorLog.Printlnf("Execution client not synced: %s. Waiting for sync...", err.Error())
				if !sleepWithContext(ctx, taskCooldown) {
					return
				}
				continue
			}

			if !wasExecutionClientSynced {
				updateLog.Println("Execution client is now synced.")
				wasExecutionClientSynced = true
				err := alerting.AlertExecutionClientSyncComplete(cfg)
				if err != nil {
					errorLog.Printlnf("error alerting execution client sync complete: %v", err)
				}
			}

			// Check the BC status
			err = services.WaitBeaconClientSynced(c, false) // Force refresh the primary / fallback BC status
			if err != nil {
				// NOTE: if not synced, it returns an error - so there isn't necessarily an underlying issue
				wasBeaconClientSynced = false
				errorLog.Printlnf("Beacon client not synced: %s. Waiting for sync...", err.Error())
				if !sleepWithContext(ctx, taskCooldown) {
					return
				}
				continue
			}

			if !wasBeaconClientSynced {
				updateLog.Println("Beacon client is now synced.")
				wasBeaconClientSynced = true
				err := alerting.AlertBeaconClientSyncComplete(cfg)
				if err != nil {
					errorLog.Printlnf("error alerting beacon client sync complete: %v", err)
				}
			}

			// Check if the protocol version has changed
			newProtocolVersion, err := utils.GetCurrentVersion(rp, nil)
			if err != nil {
				errorLog.Println(err)
				if !sleepWithContext(ctx, taskCooldown) {
					return
				}
				continue
			}
			if newProtocolVersion.Compare(protocolVersion) != 0 {
				updateLog.Printlnf("Protocol version changed to: %s\n", newProtocolVersion)
				updateLog.Println("Exiting daemon to load the new contracts...")
				os.Exit(0)
			}

			// Update the network state
			state, err := updateNetworkState(m, &updateLog, nodeAccount.Address)
			if err != nil {
				errorLog.Println(err)
				if !sleepWithContext(ctx, taskCooldown) {
					return
				}
				continue
			}
			stateLocker.UpdateState(state)

			// Keep the observe mode warning visible in the logs and the alert active for as long as observe mode is in effect
			if isObserveMode {
				observeLog.Println("Node daemon is observing address " + nodeAccount.Address.Hex() + ".")
				observeLog.Println("Transactions will not be submitted. Fee recipient management targets your real node address.")
				observeLog.Println("Run `rocketpool wallet end-masquerade` and restart the node/watchtower daemons when you have finished observing.")
				if err := alerting.AlertObserveModeActive(cfg, nodeAccount.Address); err != nil {
					errorLog.Println(err)
				}
			}

			// Run the node tasks
			for _, t := range d.tasks {
				if err := t.Run(state); err != nil {
					errorLog.Println(err)
				}
				if !sleepWithContext(ctx, t.GetCooldown(taskCooldown)) {
					return
				}
			}

			if !sleepWithContext(ctx, tasksInterval) {
				return
			}
		}
	}()

	// Run metrics loop
	go func() {
		defer wg.Done()
		if err := runMetricsServer(ctx, &d.services, log.NewColorLogger(MetricsColor), stateLocker); err != nil {
			errorLog.Println(err)
		}
	}()

	// Wait for both threads to stop
	wg.Wait()
	return nil
}

// loadConfig loads and validates the config, and deploys the files the
// validator clients need from it.
func loadConfig(c *cli.Command) (*config.RocketPoolConfig, error) {
	cfg, err := services.GetConfig(c)
	if err != nil {
		return nil, err
	}
	if err := cfg.ValidateNetworkForStart(); err != nil {
		return nil, err
	}

	if cfg.HasRocketPoolContracts() {
		// Handle the initial fee recipient file deployment
		err = deployDefaultFeeRecipientFile(c)
		if err != nil {
			return nil, err
		}

		// Clean up old fee recipient files
		err = removeLegacyFeeRecipientFiles(c)
		if err != nil {
			return nil, err
		}
	}
	return cfg, nil
}

// nodeDaemon holds the services and tasks the node daemon needs once startup
// has completed.
type nodeDaemon struct {
	rp              *rocketpool.RocketPool
	nodeAccount     accounts.Account
	protocolVersion *version.Version
	isObserveMode   bool
	stateProvider   state.NetworkStateProvider
	services        task.Services

	tasks []task.Task
}

// newNodeDaemon waits for the clients, wallet and node registration, then
// creates the daemon's services and tasks. Any error is returned so the
// caller can retry.
func newNodeDaemon(ctx context.Context, c *cli.Command, cfg *config.RocketPoolConfig, updateLog *log.ColorLogger) (*nodeDaemon, error) {
	// Check the EC status
	if err := services.WaitEthClientSynced(c, false); err != nil { // Force refresh the primary / fallback EC status
		return nil, fmt.Errorf("execution client not ready: %w", err)
	}

	// Check the BC status
	if err := services.WaitBeaconClientSynced(c, false); err != nil { // Force refresh the primary / fallback BC status
		return nil, fmt.Errorf("beacon client not ready: %w", err)
	}

	// The real wallet is still required for fee recipient management in observe mode.
	if err := services.WaitNodeHdWallet(ctx, c, true); err != nil {
		return nil, err
	}

	// Get services
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}
	isObserveMode := wallet.CheckObserveMode(cfg.Smartnode.GetNodeAddressPath())
	var w wallet.Wallet
	if isObserveMode {
		w, err = services.GetWallet(c)
	} else {
		w, err = services.GetHdWallet(c)
	}
	if err != nil {
		return nil, err
	}
	// In observe mode, registration applies to the observed node, not the real wallet.
	if err := services.WaitNodeRegisteredWithWallet(ctx, c, w, true); err != nil {
		return nil, err
	}
	bc, err := services.GetBeaconClient(c)
	if err != nil {
		return nil, err
	}

	protocolVersion, err := utils.GetCurrentVersion(rp, nil)
	if err != nil {
		return nil, fmt.Errorf("error getting protocol version: %w", err)
	}

	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, fmt.Errorf("error getting node account: %w", err)
	}

	d := &nodeDaemon{
		rp:              rp,
		nodeAccount:     nodeAccount,
		protocolVersion: protocolVersion,
		isObserveMode:   isObserveMode,
	}

	// Create the state provider. In live mode this is a NetworkStateManager
	// backed by the real EC/BC; in --network-state mode it is a
	// StaticNetworkStateProvider that serves from the pre-loaded snapshot.
	if services.IsStaticStateMode(c) {
		d.stateProvider, err = services.GetNetworkStateProvider(c)
		if err != nil {
			return nil, fmt.Errorf("error getting network state provider: %w", err)
		}
	} else {
		d.stateProvider = state.NewNetworkStateManager(rp, cfg.Smartnode.GetStateManagerContracts(), bc, updateLog)
	}

	eventLogInterval, err := cfg.GetEventLogInterval()
	if err != nil {
		return nil, err
	}
	docker, err := services.GetDocker(c)
	if err != nil {
		return nil, err
	}
	hdWallet, err := services.GetHdWallet(c)
	if err != nil {
		return nil, err
	}

	// Every task shares these services
	s := task.Services{
		Cmd:              c,
		Cfg:              cfg,
		Wallet:           w,
		NodeAddress:      nodeAccount.Address,
		RP:               rp,
		BC:               bc,
		Saturn2Deployed:  state.IsSaturn2Version(protocolVersion),
		EventLogInterval: eventLogInterval,
		Docker:           docker,
		HdWallet:         hdWallet,
		Gas:              rpgas.LoadAutoTxGas(cfg, rp, updateLog),
	}
	d.services = s

	// Make the tasks, in the order they run, and drop the disabled ones
	d.tasks = []task.Task{
		managefeerecipienttask.New(&s),
		defendchallengeexittask.New(&s),
		defendchallengeperformancetask.New(&s),
		downloadrewardstreestask.New(&s),
		defendpdaopropstask.New(&s),
		verifypdaopropstask.New(&s),
		prestakemegapoolvalidatortask.New(&s),
		validateprestakedvalidatorstask.New(&s),
		stakemegapoolvalidatortask.New(&s),
		notifyvalidatorexittask.New(&s),
		notifyfinalbalancetask.New(&s),
		checkminipoolexitrequeststask.New(&s),
		checkmegapoolexitrequeststask.New(&s),
		provisionexpressticketstask.New(&s),
		distributeminipoolstask.New(&s),
		setlatestdelegatetask.New(&s),
		checkportconnectivitytask.New(&s),
	}
	d.tasks = slices.DeleteFunc(d.tasks, func(t task.Task) bool { return t == nil })

	fmt.Printf("Protocol version: %s\n", protocolVersion)
	return d, nil
}

// apiOnlyMode reports whether the daemon was started with --api-only.
// The flag is defined on the rocketpoold root command and is persistent, so
// both "rocketpoold --api-only node" and "rocketpoold node --api-only" set it.
func apiOnlyMode(c *cli.Command) bool {
	return c.Bool("api-only")
}

// sleepWithContext sleeps for d or until ctx is cancelled, returning false if cancelled.
func sleepWithContext(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}

// Configure HTTP transport settings
func configureHTTP() {
	// The daemon makes a large number of concurrent RPC requests to the Eth1 client
	// The HTTP transport is set to cache connections for future re-use equal to the maximum expected number of concurrent requests
	// This prevents issues related to memory consumption and address allowance from repeatedly opening and closing connections
	http.DefaultTransport.(*http.Transport).MaxIdleConnsPerHost = MaxConcurrentEth1Requests
}

// Copy the default fee recipient file into the proper location
func deployDefaultFeeRecipientFile(c *cli.Command) error {
	cfg, err := services.GetConfig(c)
	if err != nil {
		return err
	}

	feeRecipientPath := cfg.Smartnode.GetGlobalFeeRecipientFilePath()
	_, err = os.Stat(feeRecipientPath)
	if os.IsNotExist(err) {
		// Make sure the validators dir is created
		validatorsFolder := filepath.Dir(feeRecipientPath)
		err = os.MkdirAll(validatorsFolder, 0o755)
		if err != nil {
			return fmt.Errorf("could not create validators directory: %w", err)
		}

		// Create the file
		var defaultFeeRecipientFileContents string
		if cfg.IsNativeMode {
			// Native mode needs an environment variable definition
			defaultFeeRecipientFileContents = fmt.Sprintf("FEE_RECIPIENT=%s", cfg.Smartnode.GetRethAddress().Hex())
		} else {
			// Docker and Hybrid just need the address itself
			defaultFeeRecipientFileContents = cfg.Smartnode.GetRethAddress().Hex()
		}
		err := os.WriteFile(feeRecipientPath, []byte(defaultFeeRecipientFileContents), 0o664)
		if err != nil {
			return fmt.Errorf("could not write default fee recipient file to %s: %w", feeRecipientPath, err)
		}
	} else if err != nil {
		return fmt.Errorf("Error checking fee recipient file status: %w", err)
	}

	return nil
}

// Remove the old fee recipient files that were created in v1.5.0
func removeLegacyFeeRecipientFiles(c *cli.Command) error {
	legacyFeeRecipientFile := "rp-fee-recipient.txt"

	cfg, err := services.GetConfig(c)
	if err != nil {
		return err
	}

	validatorsFolder := cfg.Smartnode.GetValidatorKeychainPath()

	// Remove the legacy files
	keystoreDirs := []string{lighthouse.KeystoreDir, nimbus.KeystoreDir, prysm.KeystoreDir, teku.KeystoreDir}
	for _, keystoreDir := range keystoreDirs {
		oldFile := filepath.Join(validatorsFolder, keystoreDir, legacyFeeRecipientFile)
		_, err = os.Stat(oldFile)
		if !os.IsNotExist(err) {
			err = os.Remove(oldFile)
			if err != nil {
				fmt.Printf("NOTE: Couldn't remove old fee recipient file (%s): %s\nThis file is no longer used, you may remove it manually if you wish.\n", oldFile, err.Error())
			}
		}
	}

	return nil
}

// Update the latest network state at each cycle
func updateNetworkState(m state.NetworkStateProvider, log *log.ColorLogger, nodeAddress common.Address) (*state.NetworkStateIndex, error) {
	// Get the state of the network
	state, err := m.GetHeadStateForNode(nodeAddress)
	if err != nil {
		return nil, fmt.Errorf("error updating network state: %w", err)
	}
	return state, nil
}
