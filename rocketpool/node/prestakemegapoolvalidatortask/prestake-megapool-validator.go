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
	"github.com/rocket-pool/smartnode/bindings/transactions"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Prestake megapool validator task
type Task struct {
	c                   *cli.Command
	log                 log.ColorLogger
	d                   *client.Client
	gas                 rpgas.Policy
	autoAssignmentDelay uint16

	task.Services
	task.Cooldown
}

var _ task.Task = (*Task)(nil)

// Create prestake megapool validator task
const prestakeMegapoolValidatorColor = color.FgHiGreen

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(prestakeMegapoolValidatorColor)

	// Get services
	s, err := task.LoadServices(c)
	if err != nil {
		return err
	}

	d, err := services.GetDocker(c)
	if err != nil {
		return err
	}

	gas := rpgas.LoadAutoTxGas(s.Cfg, s.RP, &logger)
	autoAssignmentDelay := s.Cfg.Smartnode.AutoAssignmentDelay.Value.(uint16)

	*t = Task{
		Services:            s,
		c:                   c,
		log:                 logger,
		d:                   d,
		gas:                 gas,
		autoAssignmentDelay: autoAssignmentDelay,
	}
	return nil
}

// Prestake megapool validator
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Log
	t.log.Println("Checking for megapool validators to pre-stake...")

	// Get node account
	nodeAccount, err := t.Wallet.GetNodeAccount()
	if err != nil {
		return err
	}

	// Check if the megapool is deployed
	deployed, err := megapool.GetMegapoolDeployed(t.RP, nodeAccount.Address, nil)
	if err != nil {
		return err
	}
	if !deployed {
		return nil
	}

	// Get the megapool address
	megapoolAddress, err := megapool.GetMegapoolExpectedAddress(t.RP, nodeAccount.Address, nil)
	if err != nil {
		return err
	}

	// Check the next megapool address to be assigned (at the top of the queue)
	nextAssignment, err := deposit.GetQueueTop(t.RP, nil)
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
	block, err := t.RP.Client.HeaderByNumber(context.Background(), nextAssignment.HeadMovedBlock)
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
	opts, err := t.Wallet.GetNodeAccountTransactor()
	if err != nil {
		return err
	}

	// Get the gas limit
	gasLimits, err := deposit.EstimateAssignDepositsGas(t.RP, big.NewInt(1), opts)
	if err != nil {
		t.log.Printlnf("error estimating assignment %v", err)
		return err
	}
	// Set the gas settings
	if ok, err := t.gas.Apply(opts, gasLimits, &t.log); err != nil || !ok {
		return err
	}

	// Call assign
	hash, err := deposit.AssignDeposits(t.RP, big.NewInt(1), opts)
	if err != nil {
		return err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.Cfg, hash, t.RP.Client, &t.log)
	if err != nil {
		return err
	}

	// Log
	t.log.Println("Successfully assigned ETH to the next megapool validator.")

	// Return
	return nil
}
