package finalizepdaoproposalstask

import (
	"fmt"
	"time"

	"github.com/fatih/color"
	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/dao/protocol"
	"github.com/rocket-pool/smartnode/bindings/transactions"
	"github.com/rocket-pool/smartnode/bindings/types"

	"github.com/rocket-pool/smartnode/rocketpool/watchtower/utils"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Finalize PDAO proposals task
type Task struct {
	c   *cli.Command
	log log.ColorLogger
	gas rpgas.Policy

	task.Services
	task.Cooldown
}

var _ task.Task = (*Task)(nil)

// Create finalize PDAO proposals task
const finalizePdaoProposalsColor = color.FgMagenta

func (t *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(finalizePdaoProposalsColor)

	// Get services
	s, err := task.LoadServices(c)
	if err != nil {
		return err
	}

	*t = Task{
		Services: s,
		Cooldown: task.Cooldown{Duration: new(5 * time.Second)},
		c:        c,
		log:      logger,
		gas:      utils.WatchtowerGas{Cfg: s.Cfg},
	}
	return nil
}

// Dissolve timed out minipools
func (t *Task) Run(state *state.NetworkStateIndex) error {

	// Wait for eth client to sync
	if err := services.WaitEthClientSynced(t.c, true); err != nil {
		return err
	}
	// Log
	t.log.Println("Checking for vetoable proposals to finalize...")

	// Get timed out minipools
	propIDs := t.getFinalizableProposals(state)
	if len(propIDs) == 0 {
		return nil
	}

	// Log
	t.log.Printlnf("%d proposal(s) have been vetoed and will be finalized...", len(propIDs))

	// Finalize proposals
	for _, propID := range propIDs {
		if err := t.finalizeProposal(propID); err != nil {
			t.log.Println(fmt.Errorf("Could not finalize proposal %d: %w", propID, err))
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
	t.log.Printlnf("Finalizing proposal %d...", propID)

	// Get transactor
	opts, err := t.Wallet.GetNodeAccountTransactor()
	if err != nil {
		return err
	}

	// Get the gas limit
	gasLimits, err := protocol.EstimateFinalizeGas(t.RP, propID, opts)
	if err != nil {
		return fmt.Errorf("Could not estimate the gas required to finalize the proposal: %w", err)
	}

	// Set the gas settings
	if ok, err := t.gas.Apply(opts, gasLimits, &t.log); err != nil || !ok {
		return err
	}

	// Dissolve
	hash, err := protocol.Finalize(t.RP, propID, opts)
	if err != nil {
		return err
	}

	// Print TX info and wait for it to be included in a block
	err = transactions.PrintAndWaitForTransaction(t.Cfg, hash, t.RP.Client, &t.log)
	if err != nil {
		return err
	}

	// Log
	t.log.Printlnf("Successfully finalized proposal %d.", propID)

	// Return
	return nil

}
