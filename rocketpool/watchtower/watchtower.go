package watchtower

import (
	"context"
	"fmt"
	"math/big"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/hashicorp/go-version"
	"github.com/rocket-pool/smartnode/rocketpool/task"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/challengevalidatorsexitingtask"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/checksolomigrationstask"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/dissolveinvalidcredentialstask"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/dissolvetimedoutmegapoolvalidatorstask"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/dissolvetimedoutminipoolstask"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/finalizepdaoproposalstask"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/generaterewardstreetask"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/respondchallengestask"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/submitnetworkbalancestask"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/submitrewardstreetask"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/submitrplpricetask"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/submitscrubminipoolstask"
	"github.com/rocket-pool/smartnode/shared/services/config"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/fatih/color"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/dao/trustednode"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/utils"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/collectors"
	wtutils "github.com/rocket-pool/smartnode/rocketpool/watchtower/utils"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/alerting"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

// Config
var minTasksInterval, _ = time.ParseDuration("4m")
var maxTasksInterval, _ = time.ParseDuration("6m")
var taskCooldown, _ = time.ParseDuration("5s")

const (
	MaxConcurrentEth1Requests = 200

	ErrorColor          = color.FgRed
	MetricsColor        = color.FgHiYellow
	ObserveWarningColor = color.FgHiRed
	UpdateColor         = color.FgHiWhite
)

// Register watchtower command
func RegisterCommands(app *cli.Command, name string, aliases []string) {
	app.Commands = append(app.Commands, &cli.Command{
		Name:    name,
		Aliases: aliases,
		Usage:   "Run Rocket Pool watchtower activity daemon",
		Action: func(ctx context.Context, c *cli.Command) error {
			return run(c)
		},
	})
}

// Run daemon
func run(c *cli.Command) error {
	if c.Bool("api-only") {
		return fmt.Errorf("--api-only starts the node HTTP API without background tasks and does not apply to the watchtower")
	}

	// Create a context that is cancelled on SIGINT/SIGTERM so the HTTP server
	// and other background goroutines can shut down gracefully.
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Initialize loggers
	errorLog := log.NewColorLogger(ErrorColor)
	updateLog := log.NewColorLogger(UpdateColor)
	observeLog := log.NewColorLogger(ObserveWarningColor)

	// Startup problems are logged and retried rather than returned: exiting
	// would only put the container into a restart loop.
	cfg, err := services.RetryUntilReady(ctx, &errorLog, "loading the watchtower configuration", func() (*config.RocketPoolConfig, error) {
		return loadConfig(c)
	})
	if err != nil {
		return err
	}

	// Configure
	if err := log.Configure(cfg.Smartnode.GetLogFormat(), cfg.Smartnode.GetLogLevel()); err != nil {
		errorLog.Println(err)
	}
	configureHTTP()

	// Print the current mode
	if cfg.IsNativeMode {
		fmt.Println("Starting watchtower daemon in Native Mode.")
	} else {
		fmt.Println("Starting watchtower daemon in Docker Mode.")
	}

	// Initialize the metrics reporters
	scrubCollector := collectors.NewScrubCollector()
	bondReductionCollector := collectors.NewBondReductionCollector()
	soloMigrationCollector := collectors.NewSoloMigrationCollector()

	d, err := services.RetryUntilReady(ctx, &errorLog, "starting the watchtower daemon", func() (*watchtowerDaemon, error) {
		return newWatchtowerDaemon(ctx, c, cfg, &updateLog, scrubCollector, soloMigrationCollector)
	})
	if err != nil {
		return err
	}
	rp := d.rp
	nodeAccount := d.nodeAccount
	protocolVersion := d.protocolVersion
	isObserveMode := d.isObserveMode
	m := d.stateManager

	intervalDelta := maxTasksInterval - minTasksInterval
	secondsDelta := intervalDelta.Seconds()

	// Run task loop forever
	go func() {
		for {
			// Randomize the next interval
			randomSeconds := rand.Intn(int(secondsDelta))
			interval := time.Duration(randomSeconds)*time.Second + minTasksInterval

			// Check the EC status
			err := services.WaitEthClientSynced(c, false) // Force refresh the primary / fallback EC status
			if err != nil {
				errorLog.Println(err)
				time.Sleep(taskCooldown)
				continue
			}

			// Check the BC status
			err = services.WaitBeaconClientSynced(c, false) // Force refresh the primary / fallback BC status
			if err != nil {
				errorLog.Println(err)
				time.Sleep(taskCooldown)
				continue
			}

			// Check if the protocol version has changed
			newProtocolVersion, err := utils.GetCurrentVersion(rp, nil)
			if err != nil {
				errorLog.Println(err)
				time.Sleep(taskCooldown)
				continue
			}
			if newProtocolVersion.Compare(protocolVersion) != 0 {
				updateLog.Printlnf("Protocol version changed to: %s\n", newProtocolVersion)
				updateLog.Println("Exiting daemon to load the new contracts...")
				os.Exit(0)
			}

			// Get the Beacon block
			//latestBlock, err := m.GetLatestFinalizedBeaconBlock()
			latestBlock, err := m.GetLatestBeaconBlock()
			if err != nil {
				errorLog.Println(fmt.Errorf("error getting latest Beacon block: %w", err))
				time.Sleep(taskCooldown)
				continue
			}

			// Check if on the Oracle DAO
			isOnOdao, err := isOnOracleDAO(rp, nodeAccount.Address, latestBlock)
			if err != nil {
				errorLog.Println(err)
				time.Sleep(taskCooldown)
				continue
			}

			// Keep the observe mode warning visible in the logs and the alert active for as long as observe mode is in effect
			if isObserveMode {
				observeLog.Println("Watchtower daemon is observing address " + nodeAccount.Address.Hex() + ".")
				observeLog.Println("Transactions will not be submitted.")
				observeLog.Println("Run `rocketpool wallet end-masquerade` and restart the node/watchtower daemons when you have finished observing.")
				if err := alerting.AlertObserveModeActive(cfg, nodeAccount.Address); err != nil {
					errorLog.Println(err)
				}
			}

			// Run the tasks that don't use the network state first, so they
			// aren't held up by building it, or skipped if that fails
			d.runTasks(false, isOnOdao, nil, &errorLog)

			// The network state is only built for Oracle DAO members; tasks that
			// every node runs get nil otherwise.
			var networkState *state.NetworkStateIndex
			if isOnOdao {
				networkState, err = updateNetworkState(m, &updateLog, latestBlock)
				if err != nil {
					errorLog.Println(err)
					time.Sleep(taskCooldown)
					continue
				}
			}
			d.runTasks(true, isOnOdao, networkState, &errorLog)

			time.Sleep(interval)
		}
	}()

	// Run metrics loop
	go func() {
		err := runMetricsServer(c, log.NewColorLogger(MetricsColor), scrubCollector, bondReductionCollector, soloMigrationCollector)
		if err != nil {
			errorLog.Println(err)
		}
	}()

	// Block until SIGINT/SIGTERM is received.
	<-ctx.Done()
	return nil
}

// loadConfig loads the config and checks it can run the watchtower.
func loadConfig(c *cli.Command) (*config.RocketPoolConfig, error) {
	cfg, err := services.GetConfig(c)
	if err != nil {
		return nil, err
	}
	if err := cfg.ValidateNetworkForStart(); err != nil {
		return nil, err
	}
	if err := cfg.RequireRocketPoolContracts(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// watchtowerDaemon holds the services and tasks the watchtower needs once
// startup has completed.
type watchtowerDaemon struct {
	rp              *rocketpool.RocketPool
	nodeAccount     accounts.Account
	protocolVersion *version.Version
	isObserveMode   bool
	stateManager    *state.NetworkStateManager

	tasks []watchtowerTask
}

// watchtowerTask is a task plus the conditions the watchtower runs it under.
type watchtowerTask struct {
	task.Task

	// Only run while the node is on the Oracle DAO
	odaoOnly bool

	// Run after the network state is built. The state is nil when the node
	// is not on the Oracle DAO; tasks that don't need it run first.
	needsState bool
}

// runTasks runs, in order, the tasks in one phase of a pass.
func (d *watchtowerDaemon) runTasks(needsState bool, isOnOdao bool, networkState *state.NetworkStateIndex, errorLog *log.ColorLogger) {
	for _, t := range d.tasks {
		if t.needsState != needsState || (t.odaoOnly && !isOnOdao) {
			continue
		}
		if err := t.Run(networkState); err != nil {
			errorLog.Println(err)
		}
		time.Sleep(t.GetCooldown(taskCooldown))
	}
}

// newWatchtowerDaemon waits for the clients, wallet and node registration,
// then creates the daemon's services and tasks. Any error is returned so the
// caller can retry.
func newWatchtowerDaemon(ctx context.Context, c *cli.Command, cfg *config.RocketPoolConfig, updateLog *log.ColorLogger, scrubCollector *collectors.ScrubCollector, soloMigrationCollector *collectors.SoloMigrationCollector) (*watchtowerDaemon, error) {
	// Check the EC status
	if err := services.WaitEthClientSynced(c, false); err != nil { // Force refresh the primary / fallback EC status
		return nil, fmt.Errorf("execution client not ready: %w", err)
	}

	// Check the BC status
	if err := services.WaitBeaconClientSynced(c, false); err != nil { // Force refresh the primary / fallback BC status
		return nil, fmt.Errorf("beacon client not ready: %w", err)
	}

	// Wait for the real wallet before selecting the daemon's effective identity.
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

	// Get the node address
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, fmt.Errorf("error getting node account: %w", err)
	}

	eventLogInterval, err := cfg.GetEventLogInterval()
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
		Gas:              wtutils.WatchtowerGas{Cfg: cfg},
	}

	d := &watchtowerDaemon{
		rp:              rp,
		nodeAccount:     nodeAccount,
		protocolVersion: protocolVersion,
		isObserveMode:   isObserveMode,
		stateManager:    state.NewNetworkStateManager(rp, cfg.Smartnode.GetStateManagerContracts(), bc, updateLog),

		tasks: []watchtowerTask{
			{Task: generaterewardstreetask.New(&s)},
			{Task: respondchallengestask.New(&s), odaoOnly: true},
			{Task: challengevalidatorsexitingtask.New(&s), odaoOnly: true, needsState: true},
			{Task: dissolvetimedoutmegapoolvalidatorstask.New(&s), odaoOnly: true, needsState: true},
			{Task: dissolveinvalidcredentialstask.New(&s), odaoOnly: true, needsState: true},
			{Task: submitnetworkbalancestask.New(&s), odaoOnly: true, needsState: true},
			{Task: submitrewardstreetask.New(&s), needsState: true},
			{Task: submitrplpricetask.New(&s), odaoOnly: true, needsState: true},
			{Task: dissolvetimedoutminipoolstask.New(&s), odaoOnly: true, needsState: true},
			{Task: finalizepdaoproposalstask.New(&s), odaoOnly: true, needsState: true},
			{Task: submitscrubminipoolstask.New(&s, scrubCollector), odaoOnly: true, needsState: true},
			{Task: checksolomigrationstask.New(&s, soloMigrationCollector), odaoOnly: true, needsState: true},
		},
	}

	// Drop the disabled tasks
	d.tasks = slices.DeleteFunc(d.tasks, func(t watchtowerTask) bool { return t.Task == nil })

	fmt.Printf("Protocol version: %s\n", protocolVersion)
	return d, nil
}

// Configure HTTP transport settings
func configureHTTP() {

	// The daemon makes a large number of concurrent RPC requests to the Eth1 client
	// The HTTP transport is set to cache connections for future re-use equal to the maximum expected number of concurrent requests
	// This prevents issues related to memory consumption and address allowance from repeatedly opening and closing connections
	http.DefaultTransport.(*http.Transport).MaxIdleConnsPerHost = MaxConcurrentEth1Requests

}

// Update the latest network state at each cycle
func updateNetworkState(m *state.NetworkStateManager, log *log.ColorLogger, block beacon.BeaconBlock) (*state.NetworkStateIndex, error) {
	log.Print("Getting latest network state... ")
	// Get the state of the network
	state, err := m.GetStateForSlot(block.Slot)
	if err != nil {
		return nil, fmt.Errorf("error getting network state: %w", err)
	}
	return state, nil
}

// Check if this node is on the Oracle DAO
func isOnOracleDAO(rp *rocketpool.RocketPool, nodeAddress common.Address, block beacon.BeaconBlock) (bool, error) {
	opts := &bind.CallOpts{
		BlockNumber: big.NewInt(0).SetUint64(block.ExecutionBlockNumber),
	}

	nodeTrusted, err := trustednode.GetMemberExists(rp, nodeAddress, opts)
	if err != nil {
		return false, fmt.Errorf("error checking if node is in the Oracle DAO for Beacon block %d, EL block %d: %w", block.Slot, block.ExecutionBlockNumber, err)
	}
	return nodeTrusted, nil
}
