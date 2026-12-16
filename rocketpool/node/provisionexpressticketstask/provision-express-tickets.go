package provisionexpressticketstask

import (
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/ethereum/go-ethereum/common"
	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/node"
	"github.com/rocket-pool/smartnode/bindings/transactions"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Provision Express Tickets task
type Task struct {
	c        *cli.Command
	log      log.ColorLogger
	d        *client.Client
	gas      rpgas.Policy
	disabled bool

	task.Services
	task.Cooldown
}

var _ task.Task = (*Task)(nil)

// Create provision express tickets task
const provisionExpressTicketsColor = color.FgMagenta

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(provisionExpressTicketsColor)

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
	disabled := false
	if gas.Threshold.IsZero() {
		logger.Println("Automatic tx gas threshold is 0, disabling auto-provision.")
		disabled = true
	}

	*t = Task{
		Services: s,
		c:        c,
		log:      logger,
		d:        d,
		gas:      gas,
		disabled: disabled,
	}
	return nil
}

// Provision Express tickets
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Check if automatic transactions are disabled
	if t.disabled {
		return nil
	}

	// Log
	t.log.Println("Checking for express tickets to provision...")

	// Get node account
	nodeAccount, err := t.Wallet.GetNodeAccount()
	if err != nil {
		return err
	}

	// Check if express tickets have been provisioned
	provisioned, err := node.GetExpressTicketsProvisioned(t.RP, nodeAccount.Address, nil)
	if err != nil {
		return err
	}

	if provisioned {
		return nil
	}

	// GetExpressTicketCount will provide the expected number of express tickets since the node is not provisioned
	expressTicketCount, err := node.GetExpressTicketCount(t.RP, nodeAccount.Address, nil)
	if err != nil {
		return err
	}

	if expressTicketCount > 0 {
		err = t.provisionExpress(nodeAccount.Address)
		if err != nil {
			return err
		}
	}

	// Return
	return nil

}

// Provision Express tickets for the node
func (t *Task) provisionExpress(nodeAddress common.Address) error {

	// Log
	t.log.Printlnf("Provisioning express tickets for %s...", nodeAddress.Hex())

	// Get transactor
	opts, err := t.Wallet.GetNodeAccountTransactor()
	if err != nil {
		return err
	}

	// Get the gas limit
	gasLimits, err := node.EstimateProvisionExpressTicketsGas(t.RP, nodeAddress, opts)
	if err != nil {
		return err
	}
	// Set the gas settings
	if ok, err := t.gas.Apply(opts, gasLimits, &t.log); err != nil || !ok {
		return err
	}

	// Provision Express Tickets
	hash, err := node.ProvisionExpressTickets(t.RP, nodeAddress, opts)
	if err != nil {
		return err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.Cfg, hash, t.RP.Client, &t.log)
	if err != nil {
		return err
	}

	// Log
	t.log.Printlnf("Successfully provisioned express tickets for node address %s.", nodeAddress.Hex())

	// Return
	return nil

}
