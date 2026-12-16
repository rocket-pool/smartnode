package respondchallengestask

import (
	"fmt"
	"time"

	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/dao/trustednode"
	"github.com/rocket-pool/smartnode/bindings/transactions"

	"github.com/rocket-pool/smartnode/rocketpool/watchtower/utils"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Respond to challenges task
type Task struct {
	c   *cli.Command
	gas rpgas.Policy

	task.Services
	task.Cooldown
}

var _ task.Task = (*Task)(nil)

// Create respond to challenges task
const respondChallengesColor = color.FgWhite

// logger is shared by every run of the task; ColorLogger is safe for concurrent use
var logger = log.NewColorLogger(respondChallengesColor)

func (t *Task) Init(c *cli.Command, s task.Services) error {

	*t = Task{
		Services: s,
		Cooldown: task.Cooldown{Duration: new(5 * time.Second)},
		c:        c,
		gas:      utils.WatchtowerGas{Cfg: s.Cfg},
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
	nodeAccount, err := t.Wallet.GetNodeAccount()
	if err != nil {
		return err
	}

	// Log
	logger.Println("Checking for challenges to respond to...")

	// Check for active challenges
	isChallenged, err := trustednode.GetMemberIsChallenged(t.RP, nodeAccount.Address, nil)
	if err != nil {
		return err
	}
	if !isChallenged {
		return nil
	}

	// Log
	logger.Printlnf("Node %s has an active challenge against it, responding...", nodeAccount.Address.Hex())

	// Get transactor
	opts, err := t.Wallet.GetNodeAccountTransactor()
	if err != nil {
		return err
	}

	// Get the gas limit
	gasLimits, err := trustednode.EstimateDecideChallengeGas(t.RP, nodeAccount.Address, opts)
	if err != nil {
		return fmt.Errorf("Could not estimate the gas required to respond to the challenge: %w", err)
	}

	// Set the gas settings
	if ok, err := t.gas.Apply(opts, gasLimits, &logger); err != nil || !ok {
		return err
	}

	// Respond to challenge
	hash, err := trustednode.DecideChallenge(t.RP, nodeAccount.Address, opts)
	if err != nil {
		return err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.Cfg, hash, t.RP.Client, &logger)
	if err != nil {
		return err
	}

	// Log & return
	logger.Printlnf("Successfully responded to challenge against node %s.", nodeAccount.Address.Hex())
	return nil

}
