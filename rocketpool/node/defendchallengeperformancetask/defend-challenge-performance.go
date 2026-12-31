package defendchallengeperformancetask

import (
	"fmt"
	"math/big"
	"time"

	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Defend this node's validators and optionally enforce community challenges.
type Task struct {
	intervalSize  *big.Int
	discovery     performanceChallengeDiscovery
	bondDiscovery challengeBondDiscovery
	defenseGas    rpgas.Policy

	task.Services
	task.Cooldown
}

type megapoolPerformanceChallenge struct {
	challengeId           *big.Int
	megapoolAddress       common.Address
	nodeAddress           common.Address
	minipoolAddresses     []common.Address
	validatorIds          []uint32
	startEpoch            uint64
	participationCallData []*big.Int
	responseDeadline      *big.Int
	proposer              common.Address
}

// participationCallData word (a Solidity uint256).
const bitsPerParticipationWord = 256

func (c *megapoolPerformanceChallenge) getChallengedEpochs() []uint64 {
	// The challenged epochs are represented as 1s in the bitmaps in the
	// participationCallData. The words are concatenated into a single bit
	// stream starting at startEpoch
	challengedEpochs := []uint64{}
	for wordIndex, participationCallData := range c.participationCallData {
		wordOffset := uint64(wordIndex) * bitsPerParticipationWord
		for i := 0; i < participationCallData.BitLen(); i++ {
			if participationCallData.Bit(i) == 1 {
				challengedEpochs = append(challengedEpochs, c.startEpoch+wordOffset+uint64(i))
			}
		}
	}
	return challengedEpochs
}

// Create the performance challenge defense task
const defendChallengePerformanceColor = color.FgHiBlue

var logger = log.NewTaskLogger(defendChallengePerformanceColor, "defend-challenge-performance")

// New returns nil before Saturn 2.
func New(s *task.Services) task.Task {
	if !s.Saturn2Deployed {
		return nil
	}
	t := &Task{Services: *s, intervalSize: big.NewInt(int64(s.EventLogInterval))}
	// An undefended challenge is finalised after its response deadline (24 hours
	// by default) and exits the challenged validators, so defenses go out
	// whatever the gas price. Finalisations and bond settlements can wait. The
	// node daemon's policy is always an AutoTxGas.
	t.defenseGas = t.Gas.(rpgas.AutoTxGas).BypassingThreshold("NOTICE: Performance challenge defenses bypass the automatic TX gas threshold, responding for safety.")
	return t
}

// Check for performance challenges
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Log
	logger.Println("Checking for performance challenges ...")

	// Settlement applies to challenges of either pool type, including those
	// against other nodes. It must run even when this node has no megapool.
	if err := t.settleChallengeBonds(t.NodeAddress, state.ElBlockNumber); err != nil {
		logger.Errorlnf("error checking performance challenge bonds: %v", err)
	}

	ownMegapool := common.Address{}
	if nodeDetails, ok := state.NodeDetailsByAddress[t.NodeAddress]; ok && nodeDetails.MegapoolDeployed {
		ownMegapool = nodeDetails.MegapoolAddress
	}
	challenges, timestamp, err := t.discovery.discover(onchainPerformanceChallenges{rp: t.RP, interval: t.intervalSize}, common.Address{}, state.ElBlockNumber)
	if err != nil {
		return err
	}
	enforcer := t.Cfg.Smartnode.EnableEnforcerTasks.Value.(bool)
	for _, challenge := range challenges {
		own := challenge.nodeAddress == t.NodeAddress || (ownMegapool != (common.Address{}) && challenge.megapoolAddress == ownMegapool)
		if !shouldHandlePerformanceChallenge(own, challenge.proposer == t.NodeAddress, enforcer, challenge.expired(timestamp)) {
			continue
		}
		if len(challenge.minipoolAddresses) > 0 {
			logger.Printlnf("Challenge %s: node %s, minipools %v.", challenge.challengeId, challenge.nodeAddress, challenge.minipoolAddresses)
		} else {
			logger.Printlnf("Challenge %s: megapool %s, validator IDs %v.", challenge.challengeId, challenge.megapoolAddress, challenge.validatorIds)
		}
		logger.Printlnf("Challenge %s: proposer %s, start epoch %d, %d claimed missed epochs, response deadline %s.", challenge.challengeId, challenge.proposer, challenge.startEpoch, len(challenge.getChallengedEpochs()), time.Unix(challenge.responseDeadline.Int64(), 0).UTC().Format(time.RFC3339))
		if challenge.expired(timestamp) {
			logger.Printlnf("Challenge %s: response deadline has passed; preparing finalisation.", challenge.challengeId)
			if err := t.finaliseChallenge(challenge); err != nil {
				logger.Errorlnf("error finalising challenge %s: %v", challenge.challengeId, err)
			}
			continue
		}
		if challenge.proposer == t.NodeAddress {
			continue
		}
		// Recheck live status before potentially expensive proofs; final submission
		// is simulated again to catch responses mined before submission.
		status, err := megapool.GetPerformanceChallengeStatus(t.RP, challenge.challengeId, nil)
		if err != nil {
			logger.Errorlnf("error reading challenge %s: %v", challenge.challengeId, err)
			continue
		}
		if !status.CanDefend(t.NodeAddress, timestamp) {
			logger.Printlnf("Challenge %s: no longer eligible for defense; skipping.", challenge.challengeId)
			continue
		}
		logger.Printlnf("Challenge %s: building a defense proof.", challenge.challengeId)
		defense, err := services.BuildPerformanceChallengeDefense(t.Cmd, challenge.binding())
		if err != nil {
			logger.Printlnf("challenge %s: %v", challenge.challengeId, err)
			continue
		}
		if err := t.submitDefense(challenge, defense); err != nil {
			logger.Errorlnf("error defending challenge %s: %v", challenge.challengeId, err)
		}
	}
	return nil
}

func shouldHandlePerformanceChallenge(own, proposed, enforcer, expired bool) bool {
	if expired {
		return own || proposed || enforcer
	}
	return !proposed && (own || enforcer)
}

func (c megapoolPerformanceChallenge) binding() megapool.PerformanceChallenge {
	return megapool.PerformanceChallenge{
		ChallengeId:       c.challengeId,
		MegapoolAddress:   c.megapoolAddress,
		NodeAddress:       c.nodeAddress,
		MinipoolAddresses: c.minipoolAddresses,
		ValidatorIds:      c.validatorIds,
		StartEpoch:        c.startEpoch,
		Participation:     c.participationCallData,
	}
}

// finaliseChallenge requests exits after the challenge's stored response deadline.
func (t *Task) finaliseChallenge(challenge megapoolPerformanceChallenge) error {
	return t.submitChallengeTransaction(t.Gas, challenge.challengeId, "finalisation",
		func(opts *bind.TransactOpts) (gaslimit.Limits, error) {
			return megapool.EstimateFinaliseChallengeGas(t.RP, challenge.challengeId, opts)
		},
		func(opts *bind.TransactOpts) (common.Hash, error) {
			return megapool.FinaliseChallenge(t.RP, challenge.challengeId, opts)
		})
}

func (t *Task) submitDefense(challenge megapoolPerformanceChallenge, defense megapool.PerformanceChallengeDefense) error {
	if defense.MinipoolAddress != (common.Address{}) {
		logger.Printlnf("Challenge %s: using minipool %s, beacon validator index %s.", defense.ChallengeId, defense.MinipoolAddress, defense.Validator.ValidatorIndex)
	} else {
		logger.Printlnf("Challenge %s: using megapool validator %d, beacon validator index %s.", defense.ChallengeId, defense.ValidatorId, defense.Validator.ValidatorIndex)
	}
	if defense.Participation != nil {
		logger.Printlnf("Challenge %s: prepared a timely target participation proof for epoch %d, anchored at beacon slot %d, to defeat the entire challenge.", defense.ChallengeId, challenge.startEpoch+defense.Offset, defense.Slot.Slot)
	} else {
		logger.Printlnf("Challenge %s: prepared an activation proof with activation epoch %d after start epoch %d, anchored at beacon slot %d, to defeat the entire challenge.", defense.ChallengeId, defense.Validator.Validator.ActivationEpoch, challenge.startEpoch, defense.Slot.Slot)
	}
	return t.submitChallengeTransaction(t.defenseGas, defense.ChallengeId, "defense",
		func(opts *bind.TransactOpts) (gaslimit.Limits, error) {
			return defense.EstimateGas(t.RP, opts)
		},
		func(opts *bind.TransactOpts) (common.Hash, error) {
			return defense.Submit(t.RP, opts)
		})
}

func (t *Task) submitChallengeTransaction(gas rpgas.Policy, id *big.Int, action string, estimate func(*bind.TransactOpts) (gaslimit.Limits, error), submit func(*bind.TransactOpts) (common.Hash, error)) error {
	s := t.Services
	s.Gas = gas
	sent, err := s.Transact(&logger, fmt.Sprintf("submit %s for challenge %s", action, id), estimate,
		func(opts *bind.TransactOpts) (common.Hash, error) {
			logger.Printlnf("Challenge %s: submitting %s.", id, action)
			return submit(opts)
		})
	if err != nil {
		return err
	}
	if !sent {
		logger.Printlnf("Challenge %s: deferring %s because the gas price exceeds the configured threshold.", id, action)
		return nil
	}
	logger.Printlnf("Challenge %s: successfully completed %s.", id, action)
	return nil
}
