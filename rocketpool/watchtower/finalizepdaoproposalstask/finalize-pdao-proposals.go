package finalizepdaoproposalstask

import (
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/rocket-pool/smartnode/bindings/dao/protocol"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/bindings/types"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Finalize PDAO proposals task
type Task struct {
	task.Services
	task.Cooldown
}

// Create finalize PDAO proposals task
const finalizePdaoProposalsColor = color.FgMagenta

var logger = log.NewTaskLogger(finalizePdaoProposalsColor, "finalize-pdao-proposals")

func New(s *task.Services) task.Task {
	return &Task{Services: *s}
}

// Dissolve timed out minipools
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Log
	logger.Println("Checking for vetoable proposals to finalize...")

	// Get timed out minipools
	propIDs := t.getFinalizableProposals(state)
	if len(propIDs) == 0 {
		return nil
	}

	// Log
	logger.Printlnf("%d proposal(s) have been vetoed and will be finalized...", len(propIDs))

	// Finalize proposals
	for _, propID := range propIDs {
		if err := t.finalizeProposal(propID); err != nil {
			logger.Println(fmt.Errorf("Could not finalize proposal %d: %w", propID, err))
		}
	}

	// Return
	return nil
}

// Get timed out minipools
func (t *Task) getFinalizableProposals(state *state.NetworkStateIndex) []uint64 {
	finalizableProps := []uint64{}
	for _, prop := range state.ProtocolDaoProposalDetails {
		if prop.State == types.ProtocolDaoProposalState_Vetoed && !prop.IsFinalized {
			finalizableProps = append(finalizableProps, prop.ID)
		}
	}
	return finalizableProps
}

// Dissolve a minipool
func (t *Task) finalizeProposal(propID uint64) error {

	// Log
	logger.Printlnf("Finalizing proposal %d...", propID)

	sent, err := t.Transact(&logger, "finalize the proposal",
		func(opts *bind.TransactOpts) (gaslimit.Limits, error) {
			return protocol.EstimateFinalizeGas(t.RP, propID, opts)
		},
		func(opts *bind.TransactOpts) (common.Hash, error) {
			return protocol.Finalize(t.RP, propID, opts)
		})
	if err != nil || !sent {
		return err
	}

	// Log
	logger.Printlnf("Successfully finalized proposal %d.", propID)

	// Return
	return nil

}
