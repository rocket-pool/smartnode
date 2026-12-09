package checksolomigrationstask

import (
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/rocket-pool/smartnode/rocketpool/watchtower/collectors"

	"github.com/ethereum/go-ethereum/common"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/minipool"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions"
	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/rocketpool/watchtower/utils"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/math"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

const (
	soloMigrationCheckThreshold float64 = 0.85 // Fraction of PromotionStakePeriod that can go before a minipool gets scrubbed for not having changed to 0x01
	blsPrefix                   byte    = 0x00
	elPrefix                    byte    = 0x01
	migrationBalanceBuffer      float64 = 0.01
)

type Task struct {
	c      *cli.Command
	log    log.ColorLogger
	errLog log.ColorLogger
	cfg    *config.RocketPoolConfig
	w      wallet.Wallet
	rp     *rocketpool.RocketPool
	ec     rocketpool.ExecutionClient
	bc     beacon.Client

	// Collector receives the task's metrics; set by the daemon before Init
	Collector        *collectors.SoloMigrationCollector
	lock             *sync.Mutex
	isRunning        bool
	generationPrefix string

	// Wait after Run; nil means task.DefaultCooldown
	cooldown *time.Duration
}

var _ task.Task = (*Task)(nil)

// GetCooldown returns how long the task loop waits after running this task.
func (t *Task) GetCooldown() time.Duration {
	if t.cooldown == nil {
		return task.DefaultCooldown
	}
	return *t.cooldown
}

// Create check solo migrations task
const checkSoloMigrationsColor = color.FgCyan
const errorColor = color.FgRed

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(checkSoloMigrationsColor)
	errorLogger := log.NewColorLogger(errorColor)

	// Get services
	cfg, err := services.GetConfig(c)
	if err != nil {
		return err
	}
	w, err := services.GetWallet(c)
	if err != nil {
		return err
	}
	ec, err := services.GetEthClient(c)
	if err != nil {
		return err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return err
	}
	bc, err := services.GetBeaconClient(c)
	if err != nil {
		return err
	}

	lock := &sync.Mutex{}
	*t = Task{
		cooldown:         new(5 * time.Second),
		c:                c,
		log:              logger,
		errLog:           errorLogger,
		cfg:              cfg,
		w:                w,
		rp:               rp,
		ec:               ec,
		bc:               bc,
		Collector:        t.Collector,
		lock:             lock,
		isRunning:        false,
		generationPrefix: "[Solo Migration]",
	}
	return nil
}

// Start the solo migration checking thread
func (t *Task) Run(state *state.NetworkStateIndex) error {

	// Wait for eth clients to sync
	if err := services.WaitEthClientSynced(t.c, true); err != nil {
		return err
	}
	if err := services.WaitBeaconClientSynced(t.c, true); err != nil {
		return err
	}

	// Log
	t.log.Println("Checking for solo migrations...")

	// Check if the check is already running
	t.lock.Lock()
	if t.isRunning {
		t.log.Println("Solo migration check is already running in the background.")
		t.lock.Unlock()
		return nil
	}
	t.lock.Unlock()

	// Run the check
	go func() {
		t.lock.Lock()
		t.isRunning = true
		t.lock.Unlock()
		t.printMessage("Starting solo migration check in a separate thread.")

		err := t.checkSoloMigrations(state)
		if err != nil {
			t.handleError(fmt.Errorf("%s %w", t.generationPrefix, err))
			return
		}

		t.lock.Lock()
		t.isRunning = false
		t.lock.Unlock()
	}()

	// Return
	return nil

}

// Check for solo staker migration validity
func (t *Task) checkSoloMigrations(state *state.NetworkStateIndex) error {

	t.printMessage(fmt.Sprintf("Checking for Beacon slot %d (EL block %d)", state.BeaconSlotNumber, state.ElBlockNumber))
	oneGwei := math.GweiToWei(1)
	scrubThreshold := time.Duration(state.NetworkDetails.PromotionScrubPeriod.Seconds()*soloMigrationCheckThreshold) * time.Second

	genesisTime := time.Unix(int64(state.BeaconConfig.GenesisTime), 0)
	secondsForSlot := time.Duration(state.BeaconSlotNumber*state.BeaconConfig.SecondsPerSlot) * time.Second
	blockTime := genesisTime.Add(secondsForSlot)

	// Metrics
	totalCount := float64(0)
	doesntExistCount := float64(0)
	invalidStateCount := float64(0)
	timedOutCount := float64(0)
	invalidCredentialsCount := float64(0)
	balanceTooLowCount := float64(0)

	// Go through each minipool
	threshold := uint64(32000000000)
	buffer := uint64(migrationBalanceBuffer * math.WeiPerGwei)
	for _, mpd := range state.MinipoolDetails {
		if mpd.Status == types.Dissolved {
			// Ignore minipools that are already dissolved
			continue
		}

		if !mpd.IsVacant {
			// Ignore minipools that aren't vacant
			continue
		}

		totalCount++

		// Scrub minipools that aren't seen on Beacon yet
		validator := state.MinipoolValidatorDetails[mpd.Pubkey]
		if !validator.Exists {
			t.scrubVacantMinipool(mpd.MinipoolAddress, fmt.Sprintf("minipool %s (pubkey %s) did not exist on Beacon yet, but is required to be active_ongoing for migration", mpd.MinipoolAddress.Hex(), mpd.Pubkey.Hex()))
			doesntExistCount++
			continue
		}

		// Scrub minipools that are in the wrong state
		if validator.Status != beacon.ValidatorState_ActiveOngoing {
			t.scrubVacantMinipool(mpd.MinipoolAddress, fmt.Sprintf("minipool %s (pubkey %s) was in state %v, but is required to be active_ongoing for migration", mpd.MinipoolAddress.Hex(), mpd.Pubkey.Hex(), validator.Status))
			invalidStateCount++
			continue
		}

		// Check the withdrawal credentials
		withdrawalCreds := validator.WithdrawalCredentials
		switch withdrawalCreds[0] {
		case blsPrefix:
			creationTime := time.Unix(mpd.StatusTime.Int64(), 0)
			remainingTime := creationTime.Add(scrubThreshold).Sub(blockTime)
			if remainingTime < 0 {
				t.scrubVacantMinipool(mpd.MinipoolAddress, fmt.Sprintf("minipool timed out (created %s, current time %s, scrubbed after %s)", creationTime, blockTime, scrubThreshold))
				timedOutCount++
				continue
			}
			continue
		case elPrefix:
			if withdrawalCreds != mpd.WithdrawalCredentials {
				t.scrubVacantMinipool(mpd.MinipoolAddress, fmt.Sprintf("withdrawal credentials do not match (expected %s, actual %s)", mpd.WithdrawalCredentials.Hex(), withdrawalCreds.Hex()))
				invalidCredentialsCount++
				continue
			}
		default:
			t.scrubVacantMinipool(mpd.MinipoolAddress, fmt.Sprintf("unexpected prefix in withdrawal credentials: %s", withdrawalCreds.Hex()))
			invalidCredentialsCount++
			continue
		}

		// Check the balance
		creationBalanceGwei := big.NewInt(0).Div(mpd.PreMigrationBalance, oneGwei).Uint64()
		currentBalance := validator.Balance

		// Add the minipool balance to the Beacon balance in case it already got skimmed
		minipoolBalanceGwei := big.NewInt(0).Div(mpd.Balance, oneGwei).Uint64()
		currentBalance += minipoolBalanceGwei

		if currentBalance < threshold {
			t.scrubVacantMinipool(mpd.MinipoolAddress, fmt.Sprintf("current balance of %d is lower than the threshold of %d", currentBalance, threshold))
			balanceTooLowCount++
			continue
		}
		if currentBalance < (creationBalanceGwei - buffer) {
			t.scrubVacantMinipool(mpd.MinipoolAddress, fmt.Sprintf("current balance of %d is lower than the creation balance of %d, and below the acceptable buffer threshold of %d", currentBalance, creationBalanceGwei, buffer))
			balanceTooLowCount++
			continue
		}

	}

	// Update the metrics collector
	if t.Collector != nil {
		t.Collector.UpdateLock.Lock()
		defer t.Collector.UpdateLock.Unlock()

		// Get the time of the state's EL block
		genesisTime := time.Unix(int64(state.BeaconConfig.GenesisTime), 0)
		secondsSinceGenesis := time.Duration(state.BeaconSlotNumber*state.BeaconConfig.SecondsPerSlot) * time.Second
		stateBlockTime := genesisTime.Add(secondsSinceGenesis)

		t.Collector.LatestBlockTime = float64(stateBlockTime.Unix())
		t.Collector.TotalMinipools = totalCount

		t.Collector.DoesntExist = doesntExistCount
		t.Collector.InvalidState = invalidStateCount
		t.Collector.TimedOut = timedOutCount
		t.Collector.InvalidCredentials = invalidCredentialsCount
		t.Collector.BalanceTooLow = balanceTooLowCount
	}

	return nil

}

// Scrub a vacant minipool
func (t *Task) scrubVacantMinipool(address common.Address, reason string) {

	// Log
	t.printMessage("=== SCRUBBING SOLO MIGRATION ===")
	t.printMessage(fmt.Sprintf("Minipool: %s", address.Hex()))
	t.printMessage(fmt.Sprintf("Reason:   %s", reason))
	t.printMessage("================================")

	// Make the binding
	mp, err := minipool.NewMinipool(t.rp, address, nil)
	if err != nil {
		t.printMessage(fmt.Sprintf("error scrubbing migration of minipool %s: %s", address.Hex(), err.Error()))
		return
	}

	// Get transactor
	opts, err := t.w.GetNodeAccountTransactor()
	if err != nil {
		t.printMessage(fmt.Sprintf("error getting node account transactor: %s", err.Error()))
		return
	}

	// Get the gas limit
	gasLimits, err := mp.EstimateVoteScrubGas(opts)
	if err != nil {
		t.printMessage(fmt.Sprintf("could not estimate the gas required to scrub the minipool: %s", err.Error()))
		return
	}

	// Print the gas info
	maxFee := math.GweiToWei(utils.GetWatchtowerMaxFee(t.cfg))
	if !gasLimits.PrintAndCheck(false, 0, &t.log, maxFee, 0) {
		return
	}

	// Set the gas settings
	opts.GasFeeCap = maxFee
	opts.GasTipCap = math.GweiToWei(utils.GetWatchtowerPrioFee(t.cfg))
	opts.GasLimit = gasLimits.Safe

	// Cancel the reduction
	hash, err := mp.VoteScrub(opts)
	if err != nil {
		t.printMessage(fmt.Sprintf("could not vote to scrub the minipool: %s", err.Error()))
		return
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.cfg, hash, t.rp.Client, &t.log)
	if err != nil {
		t.printMessage(fmt.Sprintf("error waiting for scrub transaction: %s", err.Error()))
		return
	}

	// Log
	t.log.Printlnf("Successfully voted to scrub minipool %s.", mp.GetAddress().Hex())

}

func (t *Task) handleError(err error) {
	t.errLog.Println(err)
	t.errLog.Println("*** Solo migration check failed. ***")
	t.lock.Lock()
	t.isRunning = false
	t.lock.Unlock()
}

// Print a message from the tree generation goroutine
func (t *Task) printMessage(message string) {
	t.log.Printlnf("%s %s", t.generationPrefix, message)
}
