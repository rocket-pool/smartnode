package respondchallengestask

import (
	"fmt"
	"time"

	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/dao/trustednode"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions"

	"github.com/rocket-pool/smartnode/rocketpool/watchtower/utils"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/math"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

// Respond to challenges task
type Task struct {
	c   *cli.Command
	log log.ColorLogger
	cfg *config.RocketPoolConfig
	w   wallet.Wallet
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

// Create respond to challenges task
const respondChallengesColor = color.FgWhite

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(respondChallengesColor)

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

	*t = Task{
		cooldown: new(5 * time.Second),
		c:        c,
		log:      logger,
		cfg:      cfg,
		w:        w,
		rp:       rp,
	}
	return nil
}

// Respond to challenges
func (t *Task) Run(_ *state.NetworkStateIndex) error {

	// Wait for eth client to sync
	if err := services.WaitEthClientSynced(t.c, true); err != nil {
		return err
	}

	// Get node account
	nodeAccount, err := t.w.GetNodeAccount()
	if err != nil {
		return err
	}

	// Log
	t.log.Println("Checking for challenges to respond to...")

	// Check for active challenges
	isChallenged, err := trustednode.GetMemberIsChallenged(t.rp, nodeAccount.Address, nil)
	if err != nil {
		return err
	}
	if !isChallenged {
		return nil
	}

	// Log
	t.log.Printlnf("Node %s has an active challenge against it, responding...", nodeAccount.Address.Hex())

	// Get transactor
	opts, err := t.w.GetNodeAccountTransactor()
	if err != nil {
		return err
	}

	// Get the gas limit
	gasLimits, err := trustednode.EstimateDecideChallengeGas(t.rp, nodeAccount.Address, opts)
	if err != nil {
		return fmt.Errorf("Could not estimate the gas required to respond to the challenge: %w", err)
	}

	// Print the gas info
	maxFee := math.GweiToWei(utils.GetWatchtowerMaxFee(t.cfg))
	if !gasLimits.PrintAndCheck(false, 0, &t.log, maxFee, 0) {
		return nil
	}

	// Set the gas settings
	opts.GasFeeCap = maxFee
	opts.GasTipCap = math.GweiToWei(utils.GetWatchtowerPrioFee(t.cfg))
	opts.GasLimit = gasLimits.Safe

	// Respond to challenge
	hash, err := trustednode.DecideChallenge(t.rp, nodeAccount.Address, opts)
	if err != nil {
		return err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.cfg, hash, t.rp.Client, &t.log)
	if err != nil {
		return err
	}

	// Log & return
	t.log.Printlnf("Successfully responded to challenge against node %s.", nodeAccount.Address.Hex())
	return nil

}
