package provisionexpressticketstask

import (
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/node"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Provision Express Tickets task
type Task struct {
	task.Services
	task.Cooldown
}

// Create provision express tickets task
const provisionExpressTicketsColor = color.FgMagenta

var logger = log.NewTaskLogger(provisionExpressTicketsColor, "provision-express-tickets")

// New returns nil when auto-provision is off.
func New(s *task.Services) task.Task {
	if s.Cfg.Smartnode.GetAutoTxGasThreshold().IsZero() {
		logger.Println("Automatic tx gas threshold is 0, disabling auto-provision.")
		return nil
	}
	return &Task{Services: *s}
}

// Provision Express tickets
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Log
	logger.Println("Checking for express tickets to provision...")

	// Check if express tickets have been provisioned
	provisioned, err := node.GetExpressTicketsProvisioned(t.RP, t.NodeAddress, nil)
	if err != nil {
		return err
	}

	if provisioned {
		return nil
	}

	// GetExpressTicketCount will provide the expected number of express tickets since the node is not provisioned
	expressTicketCount, err := node.GetExpressTicketCount(t.RP, t.NodeAddress, nil)
	if err != nil {
		return err
	}

	if expressTicketCount > 0 {
		err = t.provisionExpress(t.NodeAddress)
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
	logger.Printlnf("Provisioning express tickets for %s...", nodeAddress.Hex())

	sent, err := t.Transact(&logger, "provision express tickets",
		func(opts *bind.TransactOpts) (gaslimit.Limits, error) {
			return node.EstimateProvisionExpressTicketsGas(t.RP, nodeAddress, opts)
		},
		func(opts *bind.TransactOpts) (common.Hash, error) {
			return node.ProvisionExpressTickets(t.RP, nodeAddress, opts)
		})
	if err != nil || !sent {
		return err
	}

	// Log
	logger.Printlnf("Successfully provisioned express tickets for node address %s.", nodeAddress.Hex())

	// Return
	return nil

}
