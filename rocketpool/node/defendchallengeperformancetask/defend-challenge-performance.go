package defendchallengeperformancetask

import (
	"math/big"
	"time"

	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/transactions"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/state"
)

// Defend this node's validators and optionally enforce community challenges.
type Task struct {
	c             *cli.Command
	d             *client.Client
	gas           rpgas.Policy
	intervalSize  *big.Int
	discovery     performanceChallengeDiscovery
	bondDiscovery challengeBondDiscovery

	task.Services
	task.Cooldown
}

var _ task.Task = (*Task)(nil)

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

// logger is shared by every run of the task; ColorLogger is safe for concurrent use
var logger = log.NewColorLogger(defendChallengePerformanceColor)

func (t *Task) Init(c *cli.Command, s task.Services) error {

	d, err := services.GetDocker(c)
	if err != nil {
		return err
	}
	gas := rpgas.LoadAutoTxGas(s.Cfg, s.RP, &logger)

	eventLogInterval, err := s.Cfg.GetEventLogInterval()
	if err != nil {
		return err
	}

	*t = Task{
		Services:     s,
		c:            c,
		d:            d,
		gas:          gas,
		intervalSize: big.NewInt(int64(eventLogInterval)),
	}
	return nil
}

// Check for performance challenges
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Check if Saturn 2 is deployed
	if !state.Saturn2Deployed {
		return nil
	}

	// Log
	logger.Println("Checking for performance challenges ...")

	// Get node account
	nodeAccount, err := t.Wallet.GetNodeAccount()
	if err != nil {
		return err
	}
	// Settlement applies to challenges of either pool type, including those
	// against other nodes. It must run even when this node has no megapool.
	if err := t.settleChallengeBonds(nodeAccount.Address, state.ElBlockNumber); err != nil {
		logger.Printlnf("error checking performance challenge bonds: %v", err)
	}

	ownMegapool := common.Address{}
	if nodeDetails, ok := state.NodeDetailsByAddress[nodeAccount.Address]; ok && nodeDetails.MegapoolDeployed {
		ownMegapool = nodeDetails.MegapoolAddress
	}
	challenges, timestamp, err := t.discovery.discover(onchainPerformanceChallenges{rp: t.RP, interval: t.intervalSize}, common.Address{}, state.ElBlockNumber)
	if err != nil {
		return err
	}
	enforcer := t.Cfg.Smartnode.EnableEnforcerTasks.Value.(bool)
	for _, challenge := range challenges {
		own := challenge.nodeAddress == nodeAccount.Address || (ownMegapool != (common.Address{}) && challenge.megapoolAddress == ownMegapool)
		if !shouldHandlePerformanceChallenge(own, challenge.proposer == nodeAccount.Address, enforcer, challenge.expired(timestamp)) {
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
				logger.Printlnf("error finalising challenge %s: %v", challenge.challengeId, err)
			}
			continue
		}
		if challenge.proposer == nodeAccount.Address {
			continue
		}
		// Recheck live status before potentially expensive proofs; final submission
		// is simulated again to catch responses mined before submission.
		status, err := megapool.GetPerformanceChallengeStatus(t.RP, challenge.challengeId, nil)
		if err != nil {
			logger.Printlnf("error reading challenge %s: %v", challenge.challengeId, err)
			continue
		}
		if !status.CanDefend(nodeAccount.Address, timestamp) {
			logger.Printlnf("Challenge %s: no longer eligible for defense; skipping.", challenge.challengeId)
			continue
		}
		logger.Printlnf("Challenge %s: building a defense proof.", challenge.challengeId)
		defense, err := services.BuildPerformanceChallengeDefense(t.c, challenge.binding())
		if err != nil {
			logger.Printlnf("challenge %s: %v", challenge.challengeId, err)
			continue
		}
		if err := t.submitDefense(challenge, defense); err != nil {
			logger.Printlnf("error defending challenge %s: %v", challenge.challengeId, err)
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
	opts, err := t.Wallet.GetNodeAccountTransactor()
	if err != nil {
		return err
	}
	return t.submitChallengeTransaction(challenge.challengeId, "finalisation", opts, func() (gaslimit.Limits, error) {
		return megapool.EstimateFinaliseChallengeGas(t.RP, challenge.challengeId, opts)
	}, func() (common.Hash, error) {
		return megapool.FinaliseChallenge(t.RP, challenge.challengeId, opts)
	})
}

func (t *Task) submitDefense(challenge megapoolPerformanceChallenge, defense megapool.PerformanceChallengeDefense) error {
	opts, err := t.Wallet.GetNodeAccountTransactor()
	if err != nil {
		return err
	}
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
	return t.submitChallengeTransaction(defense.ChallengeId, "defense", opts, func() (gaslimit.Limits, error) {
		return defense.EstimateGas(t.RP, opts)
	}, func() (common.Hash, error) {
		return defense.Submit(t.RP, opts)
	})
}

func (t *Task) submitChallengeTransaction(id *big.Int, action string, opts *bind.TransactOpts, estimate func() (gaslimit.Limits, error), submit func() (common.Hash, error)) error {
	opts.Value = nil
	limits, err := estimate()
	if err != nil {
		return err
	}
	// Set the gas settings
	ok, err := t.gas.Apply(opts, limits, &logger)
	if err != nil {
		return err
	}
	if !ok {
		logger.Printlnf("Challenge %s: deferring %s because the gas price exceeds the configured threshold.", id, action)
		return nil
	}
	logger.Printlnf("Challenge %s: submitting %s.", id, action)
	hash, err := submit()
	if err != nil {
		return err
	}
	if err := transactions.PrintAndWaitForTransaction(t.Cfg, hash, t.RP.Client, &logger); err != nil {
		return err
	}
	logger.Printlnf("Challenge %s: successfully completed %s.", id, action)
	return nil
}
