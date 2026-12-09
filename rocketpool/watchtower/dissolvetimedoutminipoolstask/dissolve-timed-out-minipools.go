package dissolvetimedoutminipoolstask

import (
	"fmt"
	"math/big"
	"time"

	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/minipool"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions"
	rptypes "github.com/rocket-pool/smartnode/bindings/types"

	"github.com/rocket-pool/smartnode/rocketpool/watchtower/utils"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	"github.com/rocket-pool/smartnode/shared/units"
)

// Settings
const MinipoolStatusBatchSize = 20

// Dissolve timed out minipools task
type Task struct {
	c   *cli.Command
	log log.ColorLogger
	cfg *config.RocketPoolConfig
	w   wallet.Wallet
	ec  rocketpool.ExecutionClient
	rp  *rocketpool.RocketPool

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

// Create dissolve timed out minipools task
const dissolveTimedOutMinipoolsColor = color.FgMagenta

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(dissolveTimedOutMinipoolsColor)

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

	*t = Task{
		cooldown: new(5 * time.Second),
		c:        c,
		log:      logger,
		cfg:      cfg,
		w:        w,
		ec:       ec,
		rp:       rp,
	}
	return nil
}

// Dissolve timed out minipools
func (t *Task) Run(state *state.NetworkStateIndex) error {

	// Wait for eth client to sync
	if err := services.WaitEthClientSynced(t.c, true); err != nil {
		return err
	}
	// Log
	t.log.Println("Checking for timed out minipools to dissolve...")

	// Get timed out minipools
	minipools, err := t.getTimedOutMinipools(state)
	if err != nil {
		return err
	}
	if len(minipools) == 0 {
		return nil
	}

	// Log
	t.log.Printlnf("%d minipool(s) have timed out and will be dissolved...", len(minipools))

	// Dissolve minipools
	for _, mp := range minipools {
		if err := t.dissolveMinipool(mp); err != nil {
			t.log.Println(fmt.Errorf("Could not dissolve minipool %s: %w", mp.GetAddress().Hex(), err))
		}
	}

	// Return
	return nil

}

// Get timed out minipools
func (t *Task) getTimedOutMinipools(state *state.NetworkStateIndex) ([]minipool.Minipool, error) {

	opts := &bind.CallOpts{
		BlockNumber: big.NewInt(0).SetUint64(state.ElBlockNumber),
	}

	timedOutMinipools := []minipool.Minipool{}
	genesisTime := time.Unix(int64(state.BeaconConfig.GenesisTime), 0)
	secondsSinceGenesis := time.Duration(state.BeaconSlotNumber*state.BeaconConfig.SecondsPerSlot) * time.Second
	blockTime := genesisTime.Add(secondsSinceGenesis)

	// Filter minipools by status
	launchTimeoutBig := state.NetworkDetails.MinipoolLaunchTimeout
	launchTimeout := time.Duration(launchTimeoutBig.Uint64()) * time.Second
	for _, mpd := range state.MinipoolDetails {
		statusTime := time.Unix(mpd.StatusTime.Int64(), 0)
		if mpd.Status == rptypes.Prelaunch && blockTime.Sub(statusTime) >= launchTimeout {
			mp, err := minipool.NewMinipoolFromVersion(t.rp, mpd.MinipoolAddress, mpd.Version, opts)
			if err != nil {
				return nil, fmt.Errorf("error creating binding for minipool %s: %w", mpd.MinipoolAddress.Hex(), err)
			}
			timedOutMinipools = append(timedOutMinipools, mp)
		}
	}

	// Return
	return timedOutMinipools, nil

}

// Dissolve a minipool
func (t *Task) dissolveMinipool(mp minipool.Minipool) error {

	// Log
	t.log.Printlnf("Dissolving minipool %s...", mp.GetAddress().Hex())

	// Get transactor
	opts, err := t.w.GetNodeAccountTransactor()
	if err != nil {
		return err
	}

	// Get the gas limit
	gasLimits, err := mp.EstimateDissolveGas(opts)
	if err != nil {
		return fmt.Errorf("Could not estimate the gas required to dissolve the minipool: %w", err)
	}

	// Print the gas info
	maxFee := utils.GetWatchtowerMaxFee(t.cfg).ToWei()
	if !gasLimits.PrintAndCheck(false, units.NewGwei(0), &t.log, maxFee, 0) {
		return nil
	}

	// Set the gas settings
	opts.GasFeeCap = maxFee.BigInt()
	opts.GasTipCap = utils.GetWatchtowerPrioFee(t.cfg).ToWei().BigInt()
	opts.GasLimit = gasLimits.Safe

	// Dissolve
	hash, err := mp.Dissolve(opts)
	if err != nil {
		return err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.cfg, hash, t.rp.Client, &t.log)
	if err != nil {
		return err
	}

	// Log
	t.log.Printlnf("Successfully dissolved minipool %s.", mp.GetAddress().Hex())

	// Return
	return nil

}
