package respondchallengestask

import (
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/rocket-pool/smartnode/bindings/dao/trustednode"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Respond to challenges task
type Task struct {
	task.Services
	task.Cooldown
}

// Create respond to challenges task
const respondChallengesColor = color.FgWhite

var logger = log.NewTaskLogger(respondChallengesColor, "respond-challenges")

func New(s *task.Services) task.Task {
	return &Task{Services: *s}
}

// Respond to challenges
func (t *Task) Run(_ *state.NetworkStateIndex) error {
	// Log
	logger.Println("Checking for challenges to respond to...")

	// Check for active challenges
	isChallenged, err := trustednode.GetMemberIsChallenged(t.RP, t.NodeAddress, nil)
	if err != nil {
		return err
	}
	if !isChallenged {
		return nil
	}

	// Log
	logger.Printlnf("Node %s has an active challenge against it, responding...", t.NodeAddress.Hex())

	sent, err := t.Transact(&logger, "respond to the challenge",
		func(opts *bind.TransactOpts) (gaslimit.Limits, error) {
			return trustednode.EstimateDecideChallengeGas(t.RP, t.NodeAddress, opts)
		},
		func(opts *bind.TransactOpts) (common.Hash, error) {
			return trustednode.DecideChallenge(t.RP, t.NodeAddress, opts)
		})
	if err != nil || !sent {
		return err
	}

	// Log & return
	logger.Printlnf("Successfully responded to challenge against node %s.", t.NodeAddress.Hex())
	return nil

}
