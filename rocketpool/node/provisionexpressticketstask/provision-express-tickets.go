package provisionexpressticketstask

import (
	"math/big"
	"time"

	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/ethereum/go-ethereum/common"
	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/node"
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

// Provision Express Tickets task
type Task struct {
	c              *cli.Command
	log            log.ColorLogger
	cfg            *config.RocketPoolConfig
	w              wallet.Wallet
	rp             *rocketpool.RocketPool
	d              *client.Client
	gasThreshold   units.Gwei
	disabled       bool
	maxFee         *big.Int
	maxPriorityFee *big.Int
	gasLimit       uint64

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

// Create provision express tickets task
const provisionExpressTicketsColor = color.FgMagenta

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(provisionExpressTicketsColor)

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
	disabled := false
	if gas.Threshold.IsZero() {
		logger.Println("Automatic tx gas threshold is 0, disabling auto-provision.")
		disabled = true
	}

	*t = Task{
		c:              c,
		log:            logger,
		cfg:            cfg,
		w:              w,
		rp:             rp,
		d:              d,
		gasThreshold:   gas.Threshold,
		disabled:       disabled,
		maxFee:         gas.MaxFee,
		maxPriorityFee: gas.MaxPriorityFee,
		gasLimit:       0,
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
	nodeAccount, err := t.w.GetNodeAccount()
	if err != nil {
		return err
	}

	// Check if express tickets have been provisioned
	provisioned, err := node.GetExpressTicketsProvisioned(t.rp, nodeAccount.Address, nil)
	if err != nil {
		return err
	}

	if provisioned {
		return nil
	}

	// GetExpressTicketCount will provide the expected number of express tickets since the node is not provisioned
	expressTicketCount, err := node.GetExpressTicketCount(t.rp, nodeAccount.Address, nil)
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
	opts, err := t.w.GetNodeAccountTransactor()
	if err != nil {
		return err
	}

	// Get the gas limit
	gasLimits, err := node.EstimateProvisionExpressTicketsGas(t.rp, nodeAddress, opts)
	if err != nil {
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

	// Provision Express Tickets
	hash, err := node.ProvisionExpressTickets(t.rp, nodeAddress, opts)
	if err != nil {
		return err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.cfg, hash, t.rp.Client, &t.log)
	if err != nil {
		return err
	}

	// Log
	t.log.Printlnf("Successfully provisioned express tickets for node address %s.", nodeAddress.Hex())

	// Return
	return nil

}
