package watchtower

import (
	"context"
	"fmt"
	"math/big"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/fatih/color"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/dao/trustednode"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/utils"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/collectors"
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

	RespondChallengesColor          = color.FgWhite
	ClaimRplRewardsColor            = color.FgGreen
	SubmitRplPriceColor             = color.FgYellow
	SubmitNetworkBalancesColor      = color.FgYellow
	DissolveTimedOutMinipoolsColor  = color.FgMagenta
	DissolveTimedOutMegapoolsColor  = color.FgCyan
	DissolveInvalidCredentialsColor = color.FgHiRed
	ChallengeValidatorsExitingColor = color.FgHiBlue
	SubmitScrubMinipoolsColor       = color.FgHiGreen
	ErrorColor                      = color.FgRed
	MetricsColor                    = color.FgHiYellow
	SubmitRewardsTreeColor          = color.FgHiCyan
	WarningColor                    = color.FgYellow
	ObserveWarningColor             = color.FgHiRed
	ProcessPenaltiesColor           = color.FgHiMagenta
	CancelBondsColor                = color.FgGreen
	CheckSoloMigrationsColor        = color.FgCyan
	FinalizeProposalsColor          = color.FgMagenta
	UpdateColor                     = color.FgHiWhite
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

	cfg, err := services.GetConfig(c)
	if err != nil {
		return err
	}
	if err := cfg.ValidateNetworkForStart(); err != nil {
		return err
	}
	if err := cfg.RequireRocketPoolContracts(); err != nil {
		return err
	}

	// Configure
	configureHTTP()

	// Create a context that is cancelled on SIGINT/SIGTERM so the HTTP server
	// and other background goroutines can shut down gracefully.
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	for {
		// Exit if the process received SIGINT/SIGTERM
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Check the EC status
		err := services.WaitEthClientSynced(c, false) // Force refresh the primary / fallback EC status
		if err != nil {
			if !sleepWithContext(ctx, taskCooldown) {
				return err
			}
			continue
		}

		// Check the BC status
		err = services.WaitBeaconClientSynced(c, false) // Force refresh the primary / fallback BC status
		if err != nil {
			if !sleepWithContext(ctx, taskCooldown) {
				return err
			}
			continue
		}

		break
	}

	// Wait for the real wallet before selecting the daemon's effective identity.
	if err := services.WaitNodeHdWallet(ctx, c, true); err != nil {
		return err
	}

	// Get services
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return err
	}
	isObserveMode := wallet.CheckObserveMode(cfg.Smartnode.GetNodeAddressPath())
	var w wallet.Wallet
	if isObserveMode {
		w, err = services.GetWallet(c)
	} else {
		w, err = services.GetHdWallet(c)
	}
	if err != nil {
		return err
	}
	// In observe mode, registration applies to the observed node, not the real wallet.
	if err := services.WaitNodeRegisteredWithWallet(ctx, c, w, true); err != nil {
		return err
	}
	bc, err := services.GetBeaconClient(c)
	if err != nil {
		return err
	}

	protocolVersion, err := utils.GetCurrentVersion(rp, nil)
	if err != nil {
		return fmt.Errorf("error getting protocol version: %w", err)
	}

	fmt.Printf("Protocol version: %s\n", protocolVersion)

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

	// Initialize error logger
	errorLog := log.NewColorLogger(ErrorColor)
	updateLog := log.NewColorLogger(UpdateColor)
	observeLog := log.NewColorLogger(ObserveWarningColor)

	// Create the state manager
	m := state.NewNetworkStateManager(rp, cfg.Smartnode.GetStateManagerContracts(), bc, &updateLog)

	// Get the node address
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return fmt.Errorf("error getting node account: %w", err)
	}

	// Initialize tasks
	respondChallenges, err := newRespondChallenges(c, log.NewColorLogger(RespondChallengesColor), m)
	if err != nil {
		return fmt.Errorf("error during respond-to-challenges check: %w", err)
	}
	submitRplPrice, err := newSubmitRplPrice(c, log.NewColorLogger(SubmitRplPriceColor), errorLog)
	if err != nil {
		return fmt.Errorf("error during rpl price check: %w", err)
	}
	submitNetworkBalances, err := newSubmitNetworkBalances(c, log.NewColorLogger(SubmitNetworkBalancesColor), errorLog)
	if err != nil {
		return fmt.Errorf("error during network balances check: %w", err)
	}
	dissolveTimedOutMinipools, err := newDissolveTimedOutMinipools(c, log.NewColorLogger(DissolveTimedOutMinipoolsColor))
	if err != nil {
		return fmt.Errorf("error during timed-out minipools check: %w", err)
	}
	dissolveTimedOutMegapoolValidators, err := newDissolveTimedOutMegapoolValidators(c, log.NewColorLogger(DissolveTimedOutMinipoolsColor))
	if err != nil {
		return fmt.Errorf("error during timed-out minipools check: %w", err)
	}
	challengeValidatorsExiting, err := newChallengeValidatorsExiting(c, log.NewColorLogger(ChallengeValidatorsExitingColor))
	if err != nil {
		return fmt.Errorf("error during flag validators exiting: %w", err)
	}
	dissolveInvalidCredentials, err := newDissolveInvalidCredentials(c, log.NewColorLogger(DissolveInvalidCredentialsColor))
	if err != nil {
		return fmt.Errorf("error during invalid credentials check: %w", err)
	}
	submitScrubMinipools, err := newSubmitScrubMinipools(c, log.NewColorLogger(SubmitScrubMinipoolsColor), errorLog, scrubCollector)
	if err != nil {
		return fmt.Errorf("error during scrub check: %w", err)
	}
	var submitRewardsTree_Stateless *submitRewardsTree_Stateless
	submitRewardsTree_Stateless, err = newSubmitRewardsTree_Stateless(c, log.NewColorLogger(SubmitRewardsTreeColor), errorLog, m)
	if err != nil {
		return fmt.Errorf("error during stateless rewards tree check: %w", err)
	}
	/*processPenalties, err := newProcessPenalties(c, log.NewColorLogger(ProcessPenaltiesColor), errorLog)
	if err != nil {
		return fmt.Errorf("error during penalties check: %w", err)
	}*/
	generateRewardsTree, err := newGenerateRewardsTree(c, log.NewColorLogger(SubmitRewardsTreeColor), errorLog)
	if err != nil {
		return fmt.Errorf("error during manual tree generation check: %w", err)
	}
	checkSoloMigrations, err := newCheckSoloMigrations(c, log.NewColorLogger(CheckSoloMigrationsColor), errorLog, soloMigrationCollector)
	if err != nil {
		return fmt.Errorf("error during solo migration check: %w", err)
	}
	finalizePdaoProposals, err := newFinalizePdaoProposals(c, log.NewColorLogger(FinalizeProposalsColor))
	if err != nil {
		return fmt.Errorf("error creating finalize-pdao-proposals task: %w", err)
	}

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

			// Run the manual rewards tree generation
			if err := generateRewardsTree.run(); err != nil {
				errorLog.Println(err)
			}
			time.Sleep(taskCooldown)

			if isOnOdao {
				// Run the challenge check
				if err := respondChallenges.run(); err != nil {
					errorLog.Println(err)
				}
				time.Sleep(taskCooldown)

				// Update the network state
				state, err := updateNetworkState(m, &updateLog, latestBlock)
				if err != nil {
					errorLog.Println(err)
					time.Sleep(taskCooldown)
					continue
				}

				// Flag validators that are exiting and didn't notify the exit
				if err := challengeValidatorsExiting.run(state); err != nil {
					errorLog.Println(err)
				}
				time.Sleep(taskCooldown)

				// Run the megapool validator dissolve check
				if err := dissolveTimedOutMegapoolValidators.run(state); err != nil {
					errorLog.Println(err)
				}
				time.Sleep(taskCooldown)

				// Run the invalid credentials dissolve check
				if err := dissolveInvalidCredentials.run(state); err != nil {
					errorLog.Println(err)
				}
				time.Sleep(taskCooldown)

				// Run the network balance submission check
				if err := submitNetworkBalances.run(state); err != nil {
					errorLog.Println(err)
				}
				time.Sleep(taskCooldown)

				// Run the rewards tree submission check
				if err := submitRewardsTree_Stateless.Run(isOnOdao, state, latestBlock.Slot); err != nil {
					errorLog.Println(err)
				}
				time.Sleep(taskCooldown)

				// Run the price submission check
				if err := submitRplPrice.run(state); err != nil {
					errorLog.Println(err)
				}
				time.Sleep(taskCooldown)

				// Run the minipool dissolve check
				if err := dissolveTimedOutMinipools.run(state); err != nil {
					errorLog.Println(err)
				}
				time.Sleep(taskCooldown)

				// Run the finalize proposals check
				if err := finalizePdaoProposals.run(state); err != nil {
					errorLog.Println(err)
				}
				time.Sleep(taskCooldown)

				// Run the minipool scrub check
				if err := submitScrubMinipools.run(state); err != nil {
					errorLog.Println(err)
				}
				time.Sleep(taskCooldown)

				// Run the solo migration check
				if err := checkSoloMigrations.run(state); err != nil {
					errorLog.Println(err)
				}
				/*time.Sleep(taskCooldown)

				// Run the fee recipient penalty check
				if err := processPenalties.run(); err != nil {
					errorLog.Println(err)
				}*/
				// DISABLED until MEV-Boost can support it
			} else {
				// Run the rewards tree submission check
				if err := submitRewardsTree_Stateless.Run(isOnOdao, nil, latestBlock.Slot); err != nil {
					errorLog.Println(err)
				}
			}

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

// sleepWithContext sleeps for d or until ctx is cancelled, returning false if cancelled.
func sleepWithContext(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
