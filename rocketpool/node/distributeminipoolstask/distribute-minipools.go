package distributeminipoolstask

import (
	"fmt"
	"math/big"
	"time"

	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/minipool"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions"
	rptypes "github.com/rocket-pool/smartnode/bindings/types"
	rpstate "github.com/rocket-pool/smartnode/bindings/utils/state"
	"github.com/rocket-pool/smartnode/shared/units"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/alerting"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

// Distribute minipools task
type Task struct {
	c                   *cli.Command
	log                 log.ColorLogger
	cfg                 *config.RocketPoolConfig
	w                   wallet.Wallet
	rp                  *rocketpool.RocketPool
	bc                  beacon.Client
	d                   *client.Client
	gasThreshold        units.Gwei
	distributeThreshold units.Wei
	disabled            bool
	eight               units.Wei
	maxFee              *big.Int
	maxPriorityFee      *big.Int
	gasLimit            uint64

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

// Create distribute minipools task
const distributeMinipoolsColor = color.FgHiGreen

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(distributeMinipoolsColor)

	// Get services
	cfg, err := services.GetConfig(c)
	if err != nil {
		return err
	}
	w, err := services.GetWallet(c)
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
	d, err := services.GetDocker(c)
	if err != nil {
		return err
	}

	gas := rpgas.LoadAutoTxGas(cfg, &logger)
	distributeThreshold := cfg.Smartnode.GetDistributeThreshold().ToWei()
	eight := units.NewEth(8).ToWei()
	disabled := false
	if gas.Threshold.IsZero() {
		logger.Println("Automatic tx gas threshold is 0, disabling auto-distribute.")
		disabled = true
	} else if distributeThreshold.Cmp(eight) >= 0 {
		logger.Printlnf("WARNING: Auto-distribute threshold is more than 8 ETH (%s ETH), reducing to 7.5 ETH for safety", distributeThreshold.ToEth())
		distributeThreshold = units.NewMilliEth(7500).ToWei()
	} else if distributeThreshold.IsZero() {
		logger.Println("Auto-distribute threshold is 0, disabling auto-distribute.")
		disabled = true
	}

	*t = Task{
		c:                   c,
		log:                 logger,
		cfg:                 cfg,
		w:                   w,
		rp:                  rp,
		bc:                  bc,
		d:                   d,
		gasThreshold:        gas.Threshold,
		distributeThreshold: distributeThreshold,
		disabled:            disabled,
		eight:               eight,
		maxFee:              gas.MaxFee,
		maxPriorityFee:      gas.MaxPriorityFee,
		gasLimit:            0,
	}
	return nil
}

// Distribute minipools
func (t *Task) Run(state *state.NetworkStateIndex) error {

	// Check if auto-distribute is disabled
	if t.disabled {
		return nil
	}

	// Log
	t.log.Println("Checking for minipools to distribute...")

	// Get the latest state
	opts := &bind.CallOpts{
		BlockNumber: big.NewInt(0).SetUint64(state.ElBlockNumber),
	}

	// Get node account
	nodeAccount, err := t.w.GetNodeAccount()
	if err != nil {
		return err
	}

	// Get prelaunch minipools
	minipools, err := t.getDistributableMinipools(nodeAccount.Address, state, opts)
	if err != nil {
		return err
	}
	if len(minipools) == 0 {
		return nil
	}

	// Log
	t.log.Printlnf("%d minipool(s) can have their balances distributed...", len(minipools))

	// Distribute minipools
	successCount := 0
	for _, mpd := range minipools {
		success, err := t.distributeMinipool(mpd, opts)
		err = alerting.AlertMinipoolBalanceDistributed(t.cfg, mpd.MinipoolAddress, err == nil)
		if err != nil {
			t.log.Printlnf("error alerting minipool balance distributed: %v", err)
		}
		if err != nil {
			t.log.Println(fmt.Errorf("Could not distribute balance of minipool %s: %w", mpd.MinipoolAddress.Hex(), err))
			return err
		}
		if success {
			successCount++
		}
	}

	// Return
	return nil

}

// Get distributable minipools
func (t *Task) getDistributableMinipools(nodeAddress common.Address, state *state.NetworkStateIndex, opts *bind.CallOpts) ([]*rpstate.NativeMinipoolDetails, error) {

	// Filter minipools by status
	distributableMinipools := []*rpstate.NativeMinipoolDetails{}
	for _, mpd := range state.MinipoolDetailsByNode[nodeAddress] {
		if mpd.Status != rptypes.Staking || mpd.Finalised {
			// Ignore minipools that aren't staking and non-finalized
			continue
		}
		if mpd.Version < 3 {
			// Ignore minipools with legacy delegates
			continue
		}
		if mpd.DistributableBalance.Cmp(t.eight) >= 0 {
			// Ignore minipools with distributable balances >= 8 ETH
			continue
		}
		if mpd.DistributableBalance.Cmp(t.distributeThreshold) >= 0 {
			distributableMinipools = append(distributableMinipools, mpd)
		}
	}

	// Return
	return distributableMinipools, nil

}

// Distribute a minipool
func (t *Task) distributeMinipool(mpd *rpstate.NativeMinipoolDetails, callOpts *bind.CallOpts) (bool, error) {

	// Log
	t.log.Printlnf("Distributing minipool %s (total balance of %.6f ETH)...", mpd.MinipoolAddress.Hex(), mpd.Balance.ToEth())

	mp, err := minipool.NewMinipoolFromVersion(t.rp, mpd.MinipoolAddress, mpd.Version, callOpts)
	if err != nil {
		return false, fmt.Errorf("cannot create binding for minipool %s: %w", mpd.MinipoolAddress.Hex(), err)
	}

	// Get transactor
	opts, err := t.w.GetNodeAccountTransactor()
	if err != nil {
		return false, err
	}

	// Get the gas limit
	mpv3, success := minipool.GetMinipoolAsV3(mp)
	if !success {
		return false, fmt.Errorf("minipool %s cannot be converted to v3 (current version: %d)", mpd.MinipoolAddress.Hex(), mp.GetVersion())
	}
	gasLimits, err := mpv3.EstimateDistributeBalanceGas(true, opts)
	if err != nil {
		return false, fmt.Errorf("Could not estimate the gas required to distribute minipool %s: %w", mpd.MinipoolAddress.Hex(), err)
	}
	var gas *big.Int
	if t.gasLimit != 0 {
		gas = new(big.Int).SetUint64(t.gasLimit)
	} else {
		gas = new(big.Int).SetUint64(gasLimits.Safe)
	}

	// Get the max fee
	maxFee := t.maxFee
	if maxFee == nil || maxFee.Uint64() == 0 {
		maxFee, err = rpgas.GetHeadlessMaxFeeWeiWithLatestBlock(t.cfg, t.rp)
		if err != nil {
			return false, err
		}
	}

	// Print the gas info
	if !gasLimits.PrintAndCheck(true, t.gasThreshold, &t.log, units.NewWei(maxFee), t.gasLimit) {
		return false, nil
	}

	opts.GasFeeCap = maxFee
	opts.GasTipCap = rpgas.GetPriorityFee(t.maxPriorityFee, maxFee)
	opts.GasLimit = gas.Uint64()

	// Distribute minipool
	hash, err := mpv3.DistributeBalance(true, opts)
	if err != nil {
		return false, err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.cfg, hash, t.rp.Client, &t.log)
	if err != nil {
		return false, err
	}

	// Log
	t.log.Printlnf("Successfully distributed balance of minipool %s.", mp.GetAddress().Hex())

	// Return
	return true, nil

}
