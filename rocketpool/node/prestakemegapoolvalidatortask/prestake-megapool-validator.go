package prestakemegapoolvalidatortask

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/deposit"
	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	"github.com/rocket-pool/smartnode/shared/units"
)

// Prestake megapool validator task
type Task struct {
	c                   *cli.Command
	log                 log.ColorLogger
	cfg                 *config.RocketPoolConfig
	w                   wallet.Wallet
	rp                  *rocketpool.RocketPool
	d                   *client.Client
	gasThreshold        units.Gwei
	maxFee              *big.Int
	maxPriorityFee      *big.Int
	gasLimit            uint64
	autoAssignmentDelay uint16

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

// Create prestake megapool validator task
const prestakeMegapoolValidatorColor = color.FgHiGreen

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(prestakeMegapoolValidatorColor)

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
	d, err := services.GetDocker(c)
	if err != nil {
		return err
	}

	gas := rpgas.LoadAutoTxGas(cfg, &logger)
	autoAssignmentDelay := cfg.Smartnode.AutoAssignmentDelay.Value.(uint16)

	*t = Task{
		c:                   c,
		log:                 logger,
		cfg:                 cfg,
		w:                   w,
		rp:                  rp,
		d:                   d,
		gasThreshold:        gas.Threshold,
		maxFee:              gas.MaxFee,
		maxPriorityFee:      gas.MaxPriorityFee,
		gasLimit:            0,
		autoAssignmentDelay: autoAssignmentDelay,
	}
	return nil
}

// Prestake megapool validator
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Log
	t.log.Println("Checking for megapool validators to pre-stake...")

	// Get node account
	nodeAccount, err := t.w.GetNodeAccount()
	if err != nil {
		return err
	}

	// Check if the megapool is deployed
	deployed, err := megapool.GetMegapoolDeployed(t.rp, nodeAccount.Address, nil)
	if err != nil {
		return err
	}
	if !deployed {
		return nil
	}

	// Get the megapool address
	megapoolAddress, err := megapool.GetMegapoolExpectedAddress(t.rp, nodeAccount.Address, nil)
	if err != nil {
		return err
	}

	// Check the next megapool address to be assigned (at the top of the queue)
	nextAssignment, err := deposit.GetQueueTop(t.rp, nil)
	if err != nil {
		return err
	}

	// Check if the next megapool address is the same as the deployed megapool address
	if nextAssignment.Receiver.Cmp(megapoolAddress) != 0 {
		return nil
	}

	// Log
	t.log.Printlnf("The next validator to be assigned belongs to this node's megapool")

	// Check when the last assignment happened and wait autoAssignmentDelay hours
	// Get the head moved block
	block, err := t.rp.Client.HeaderByNumber(context.Background(), nextAssignment.HeadMovedBlock)
	if err != nil {
		return fmt.Errorf("Can't get the block time when the last assignment happened: %w", err)
	}
	lastAssignment := time.Unix(int64(block.Time), 0)

	remainingTime := time.Until(lastAssignment.Add(time.Duration(t.autoAssignmentDelay) * time.Hour))
	if remainingTime < 0 {
		t.log.Printlnf("%d hours have passed since the last assignment. Trying to assign", t.autoAssignmentDelay)

		// Check if the assignment is possible
		if nextAssignment.AssignmentPossible {
			// Call assign
			err := t.assignDeposit(nil)
			if err != nil {
				t.log.Printlnf("error assigning the deposit: %v", err)
				return err
			}
		}
	} else {
		t.log.Printlnf("Time left until the automatic stake %s", remainingTime)
	}

	// Return
	return nil

}

func (t *Task) assignDeposit(callopts *bind.CallOpts) error {

	// Get transactor
	opts, err := t.w.GetNodeAccountTransactor()
	if err != nil {
		return err
	}

	// Get the gas limit
	gasLimits, err := deposit.EstimateAssignDepositsGas(t.rp, big.NewInt(1), opts)
	if err != nil {
		t.log.Printlnf("error estimating assignment %v", err)
		return err
	}
	gas := big.NewInt(int64(gasLimits.Safe))
	// Get the max fee
	maxFee := t.maxFee
	if maxFee == nil || maxFee.Uint64() == 0 {
		maxFee, err = rpgas.GetHeadlessMaxFeeWeiWithLatestBlock(t.cfg, t.rp)
		if err != nil {
			return err
		}
	}

	// Print the gas info
	if !gasLimits.PrintAndCheck(true, t.gasThreshold, &t.log, units.NewWei(maxFee), t.gasLimit) {
		return nil
	}

	opts.GasFeeCap = maxFee
	opts.GasTipCap = rpgas.GetPriorityFee(t.maxPriorityFee, maxFee)
	opts.GasLimit = gas.Uint64()

	// Call assign
	hash, err := deposit.AssignDeposits(t.rp, big.NewInt(1), opts)
	if err != nil {
		return err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.cfg, hash, t.rp.Client, &t.log)
	if err != nil {
		return err
	}

	// Log
	t.log.Println("Successfully assigned ETH to the next megapool validator.")

	// Return
	return nil
}
