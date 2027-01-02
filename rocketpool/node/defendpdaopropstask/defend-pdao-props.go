package defendpdaopropstask

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/fatih/color"
	"golang.org/x/sync/errgroup"

	"github.com/rocket-pool/smartnode/bindings/dao/protocol"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/rocketpool/task"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpgas "github.com/rocket-pool/smartnode/shared/services/gas"
	"github.com/rocket-pool/smartnode/shared/services/proposals"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/units"
)

const (
	defendPdaoPropsColor = color.FgYellow

	// Keep in-flight batches within common EL per-sender txpool limits
	// (Geth/Reth default 16) while fitting comfortably in a single block.
	defaultMaxBatchSize        = 16
	defaultEstimateConcurrency = 8
	defaultBatchWaitTimeout    = 60 * time.Second
	defaultReceiptPollInterval = 1 * time.Second
	defaultMaxRbfAttempts      = 3
	defaultRbfBumpPercent      = 15
	defaultReorgSafetyMargin   = 32
	defaultMaxRescanDuration   = 5 * time.Minute
)

var logger = log.NewTaskLogger(defendPdaoPropsColor, "defend-pdao-props")

type defendableProposal struct {
	challengeEvent *protocol.ChallengeSubmitted
	proposal       *protocol.ProtocolDaoProposalDetails
}

type preparedDefense struct {
	prop    defendableProposal
	pollard []types.VotingTreeNode
	limits  gaslimit.Limits
}

type pendingDefenseTx struct {
	item      preparedDefense
	nonce     uint64
	gasFeeCap *big.Int
	gasTipCap *big.Int
	gasLimit  uint64
	hashes    []common.Hash
}

type challengeKey struct {
	proposalID uint64
	index      uint64
}

// defenseBackend abstracts chain and artifact operations for testability.
type defenseBackend interface {
	GetChallengeSubmittedEvents(proposalIDs []uint64, startBlock, endBlock *big.Int, opts *bind.CallOpts) ([]protocol.ChallengeSubmitted, error)
	GetChallengeStates(proposalIDs []uint64, indices []uint64, opts *bind.CallOpts) ([]types.ChallengeState, error)
	GetArtifactsForChallengeResponse(targetBlock uint32, challengedIndex uint64) ([]types.VotingTreeNode, error)
	EstimateSubmitRootGas(proposalID uint64, index uint64, pollard []types.VotingTreeNode, opts *bind.TransactOpts) (gaslimit.Limits, error)
	SubmitRoot(proposalID uint64, index uint64, pollard []types.VotingTreeNode, opts *bind.TransactOpts) (common.Hash, error)
	PendingNonceAt(ctx context.Context, account common.Address) (uint64, error)
	NonceAt(ctx context.Context, account common.Address, blockNumber *big.Int) (uint64, error)
	TransactionReceipt(ctx context.Context, hash common.Hash) (*ethtypes.Receipt, error)
	BlockNumber(ctx context.Context) (uint64, error)
}

type liveDefenseBackend struct {
	rp           *rocketpool.RocketPool
	cfg          *config.RocketPoolConfig
	propMgr      *proposals.ProposalManager
	intervalSize *big.Int
}

func (b *liveDefenseBackend) GetChallengeSubmittedEvents(proposalIDs []uint64, startBlock, endBlock *big.Int, opts *bind.CallOpts) ([]protocol.ChallengeSubmitted, error) {
	verifierAddresses := b.cfg.Smartnode.GetPreviousRocketDAOProtocolVerifierAddresses()
	return protocol.GetChallengeSubmittedEvents(b.rp, proposalIDs, b.intervalSize, startBlock, endBlock, verifierAddresses, opts)
}

func (b *liveDefenseBackend) GetChallengeStates(proposalIDs []uint64, indices []uint64, opts *bind.CallOpts) ([]types.ChallengeState, error) {
	if len(proposalIDs) == 0 {
		return nil, nil
	}
	multicallAddr := common.HexToAddress(b.cfg.Smartnode.GetMulticallAddress())
	if multicallAddr != (common.Address{}) {
		return protocol.GetMultiChallengeStatesFast(b.rp, multicallAddr, proposalIDs, indices, opts)
	}
	states := make([]types.ChallengeState, len(proposalIDs))
	for i := range proposalIDs {
		st, err := protocol.GetChallengeState(b.rp, proposalIDs[i], indices[i], opts)
		if err != nil {
			return nil, fmt.Errorf("error checking state of challenge on proposal %d, index %d: %w", proposalIDs[i], indices[i], err)
		}
		states[i] = st
	}
	return states, nil
}

func (b *liveDefenseBackend) GetArtifactsForChallengeResponse(targetBlock uint32, challengedIndex uint64) ([]types.VotingTreeNode, error) {
	_, pollard, err := b.propMgr.GetArtifactsForChallengeResponse(targetBlock, challengedIndex)
	return pollard, err
}

func (b *liveDefenseBackend) EstimateSubmitRootGas(proposalID uint64, index uint64, pollard []types.VotingTreeNode, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return protocol.EstimateSubmitRootGas(b.rp, proposalID, index, pollard, opts)
}

func (b *liveDefenseBackend) SubmitRoot(proposalID uint64, index uint64, pollard []types.VotingTreeNode, opts *bind.TransactOpts) (common.Hash, error) {
	return protocol.SubmitRoot(b.rp, proposalID, index, pollard, opts)
}

func (b *liveDefenseBackend) PendingNonceAt(ctx context.Context, account common.Address) (uint64, error) {
	return b.rp.Client.PendingNonceAt(ctx, account)
}

func (b *liveDefenseBackend) NonceAt(ctx context.Context, account common.Address, blockNumber *big.Int) (uint64, error) {
	return b.rp.Client.NonceAt(ctx, account, blockNumber)
}

func (b *liveDefenseBackend) TransactionReceipt(ctx context.Context, hash common.Hash) (*ethtypes.Receipt, error) {
	return b.rp.Client.TransactionReceipt(ctx, hash)
}

func (b *liveDefenseBackend) BlockNumber(ctx context.Context) (uint64, error) {
	return b.rp.Client.BlockNumber(ctx)
}

type Task struct {
	propMgr          *proposals.ProposalManager
	lastScannedBlock *big.Int

	// Smart Node parameters
	intervalSize *big.Int

	// Batching, retry, and rescan tuning (zero values use defaults)
	maxBatchSize        int
	estimateConcurrency int
	batchWaitTimeout    time.Duration
	receiptPollInterval time.Duration
	maxRbfAttempts      *int
	rbfBumpPercent      int64
	reorgSafetyMargin   *uint64
	maxRescanDuration   time.Duration

	// Test hook; when nil, Run builds a liveDefenseBackend.
	backend defenseBackend

	task.Services
	task.Cooldown
}

func New(s *task.Services) task.Task {
	t := &Task{Services: *s, intervalSize: big.NewInt(int64(s.EventLogInterval))}
	// Challenge responses go out whatever the gas price. The node daemon's
	// policy is always an AutoTxGas.
	t.Gas = t.Gas.(rpgas.AutoTxGas).BypassingThreshold("NOTICE: Challenge responses bypass the automatic TX gas threshold, responding for safety.")
	return t
}

func (t *Task) getMaxBatchSize() int {
	if t.maxBatchSize > 0 {
		return t.maxBatchSize
	}
	return defaultMaxBatchSize
}

func (t *Task) getEstimateConcurrency() int {
	if t.estimateConcurrency > 0 {
		return t.estimateConcurrency
	}
	return defaultEstimateConcurrency
}

func (t *Task) getBatchWaitTimeout() time.Duration {
	if t.batchWaitTimeout > 0 {
		return t.batchWaitTimeout
	}
	return defaultBatchWaitTimeout
}

func (t *Task) getReceiptPollInterval() time.Duration {
	if t.receiptPollInterval > 0 {
		return t.receiptPollInterval
	}
	return defaultReceiptPollInterval
}

func (t *Task) getMaxRbfAttempts() int {
	if t.maxRbfAttempts != nil {
		return *t.maxRbfAttempts
	}
	return defaultMaxRbfAttempts
}

func (t *Task) getRbfBumpPercent() int64 {
	if t.rbfBumpPercent > 0 {
		return t.rbfBumpPercent
	}
	return defaultRbfBumpPercent
}

func (t *Task) getReorgSafetyMargin() uint64 {
	if t.reorgSafetyMargin != nil {
		return *t.reorgSafetyMargin
	}
	return defaultReorgSafetyMargin
}

func (t *Task) getMaxRescanDuration() time.Duration {
	if t.maxRescanDuration > 0 {
		return t.maxRescanDuration
	}
	return defaultMaxRescanDuration
}

func (t *Task) getBackend() (defenseBackend, error) {
	if t.backend != nil {
		return t.backend, nil
	}
	// The proposal manager writes to disk, so it is made here, where a failure
	// is retried.
	if t.propMgr == nil {
		propMgr, err := proposals.NewProposalManager(&logger, t.Cfg, t.RP, t.BC)
		if err != nil {
			return nil, fmt.Errorf("error creating proposal manager: %w", err)
		}
		t.propMgr = propMgr
	}
	return &liveDefenseBackend{
		rp:           t.RP,
		cfg:          t.Cfg,
		propMgr:      t.propMgr,
		intervalSize: t.intervalSize,
	}, nil
}

// Defend pDAO proposals
func (t *Task) Run(state *state.NetworkStateIndex) error {
	// Log
	logger.Println("Checking for Protocol DAO proposal challenges to defend...")

	// Get proposals made by this node that are still in the challenge phase (Pending)
	eligibleProps := make([]protocol.ProtocolDaoProposalDetails, 0)
	for _, prop := range state.ProtocolDaoProposalDetails {
		if prop.ProposerAddress == t.NodeAddress &&
			prop.State == types.ProtocolDaoProposalState_Pending {
			eligibleProps = append(eligibleProps, prop)
		}
	}
	if len(eligibleProps) == 0 {
		t.lastScannedBlock = nil
		return nil
	}

	backend, err := t.getBackend()
	if err != nil {
		return err
	}

	// Determine the initial block range to scan
	endBlock := big.NewInt(int64(state.ElBlockNumber))
	startBlock, err := t.resolveInitialStartBlock(state, eligibleProps, endBlock)
	if err != nil {
		return fmt.Errorf("error resolving initial scan block: %w", err)
	}
	opts := state.CallOpts()

	scanStart := time.Now()
	for {
		// Get any open challenges in [startBlock, endBlock]
		defendableProps, err := t.getDefendableProposals(backend, eligibleProps, startBlock, endBlock, opts)
		if err != nil {
			return fmt.Errorf("error checking for defendable proposals: %w", err)
		}

		if len(defendableProps) == 0 {
			t.lastScannedBlock = new(big.Int).Set(endBlock)
			return nil
		}

		logger.Printlnf("Found %d open challenge(s) to defend.", len(defendableProps))

		// Defend props in nonce-sequenced batches
		defended, failed, declined, err := t.defendProposals(backend, defendableProps)
		if err != nil || failed > 0 {
			// Do not advance lastScannedBlock so the next cycle retries any remaining challenges.
			if err != nil {
				return fmt.Errorf("defended %d/%d challenges (%d failed): %w", defended, len(defendableProps), failed, err)
			}
			return fmt.Errorf("defended %d/%d challenges (%d failed)", defended, len(defendableProps), failed)
		}
		if declined {
			return nil
		}

		t.lastScannedBlock = new(big.Int).Set(endBlock)

		// While defending a wave of challenges, new challenges (including follow-ups
		// on newly revealed subtrees) may have arrived in newer blocks. Rescan
		// immediately instead of waiting for the next daemon interval, up to a
		// bounded duration so other tasks are not starved.
		if time.Since(scanStart) >= t.getMaxRescanDuration() {
			logger.Println("Yielding after continuous challenge defense; will check for additional challenges on the next cycle.")
			return nil
		}

		latestBlock, err := backend.BlockNumber(context.Background())
		if err != nil {
			logger.Warnlnf("Warning: could not fetch latest block to check for follow-up challenges: %v", err)
			return nil
		}
		if latestBlock <= endBlock.Uint64() {
			return nil
		}

		startBlock = subtractWithFloor(endBlock, t.getReorgSafetyMargin())
		endBlock = new(big.Int).SetUint64(latestBlock)
		opts = &bind.CallOpts{BlockNumber: endBlock}
	}
}

func (t *Task) resolveInitialStartBlock(state *state.NetworkStateIndex, eligibleProps []protocol.ProtocolDaoProposalDetails, endBlock *big.Int) (*big.Int, error) {
	if t.lastScannedBlock != nil {
		startBlock := subtractWithFloor(t.lastScannedBlock, t.getReorgSafetyMargin())
		if startBlock.Cmp(endBlock) > 0 {
			startBlock = new(big.Int).Set(endBlock)
		}
		return startBlock, nil
	}

	// Find the earliest creation time across all eligible pending proposals
	startTime := eligibleProps[0].CreatedTime
	for _, prop := range eligibleProps[1:] {
		if prop.CreatedTime.Before(startTime) {
			startTime = prop.CreatedTime
		}
	}

	genesisTime := time.Unix(int64(state.BeaconConfig.GenesisTime), 0)
	secondsPerSlot := time.Second * time.Duration(state.BeaconConfig.SecondsPerSlot)
	startSlot := uint64(0)
	if startTime.After(genesisTime) {
		startSlot = uint64(startTime.Sub(genesisTime) / secondsPerSlot)
	}

	// Get the Beacon block for the slot
	block, exists, err := t.BC.GetBeaconBlock(fmt.Sprint(startSlot))
	if err != nil {
		return nil, fmt.Errorf("error getting Beacon block at slot %d: %w", startSlot, err)
	}
	if !exists {
		return nil, fmt.Errorf("beacon block at slot %d was missing", startSlot)
	}

	// Get the EL block for this slot. Gloas blocks only commit to the EL block hash, so the
	// number has to be resolved.
	var headerSource beacon.ExecutionHeaderSource
	if t.RP != nil {
		headerSource = t.RP.Client
	}
	elBlockNumber, hasElBlock, err := beacon.ResolveExecutionBlockNumber(context.Background(), headerSource, block)
	if err != nil {
		return nil, err
	}
	if !hasElBlock {
		return nil, fmt.Errorf("beacon block at slot %d has no execution block", startSlot)
	}
	return big.NewInt(int64(elBlockNumber)), nil
}

// Get a list of this node's proposals with open challenges against them,
// ordered oldest-first so challenges closest to timing out are answered first.
func (t *Task) getDefendableProposals(
	backend defenseBackend,
	eligibleProps []protocol.ProtocolDaoProposalDetails,
	startBlock *big.Int,
	endBlock *big.Int,
	opts *bind.CallOpts,
) ([]defendableProposal, error) {
	if startBlock.Cmp(endBlock) > 0 {
		return nil, nil
	}

	// Make containers for eligible IDs
	ids := make([]uint64, len(eligibleProps))
	propMap := make(map[uint64]*protocol.ProtocolDaoProposalDetails, len(eligibleProps))
	for i := range eligibleProps {
		ids[i] = eligibleProps[i].ID
		propMap[eligibleProps[i].ID] = &eligibleProps[i]
	}

	// Get any challenges issued for the proposals
	challengeEvents, err := backend.GetChallengeSubmittedEvents(ids, startBlock, endBlock, opts)
	if err != nil {
		return nil, fmt.Errorf("error scanning for ChallengeSubmitted events: %w", err)
	}
	if len(challengeEvents) == 0 {
		return nil, nil
	}

	// Deduplicate by (proposalID, index), keeping the earliest challenge timestamp
	uniqueEvents := make([]protocol.ChallengeSubmitted, 0, len(challengeEvents))
	seen := make(map[challengeKey]int, len(challengeEvents))
	for _, event := range challengeEvents {
		key := challengeKey{
			proposalID: event.ProposalID.Uint64(),
			index:      event.Index.Uint64(),
		}
		if existingIdx, exists := seen[key]; exists {
			if event.Timestamp.Before(uniqueEvents[existingIdx].Timestamp) {
				uniqueEvents[existingIdx] = event
			}
			continue
		}
		seen[key] = len(uniqueEvents)
		uniqueEvents = append(uniqueEvents, event)
	}

	// Batch-check challenge states via multicall
	proposalIDs := make([]uint64, len(uniqueEvents))
	challengedIndices := make([]uint64, len(uniqueEvents))
	for i, event := range uniqueEvents {
		proposalIDs[i] = event.ProposalID.Uint64()
		challengedIndices[i] = event.Index.Uint64()
	}

	states, err := backend.GetChallengeStates(proposalIDs, challengedIndices, opts)
	if err != nil {
		return nil, fmt.Errorf("error checking challenge states: %w", err)
	}
	if len(states) != len(uniqueEvents) {
		return nil, fmt.Errorf("challenge state count mismatch: got %d, expected %d", len(states), len(uniqueEvents))
	}

	defendableProposals := make([]defendableProposal, 0, len(uniqueEvents))
	for i := range uniqueEvents {
		if states[i] != types.ChallengeState_Challenged {
			continue
		}
		event := uniqueEvents[i]
		propID := event.ProposalID.Uint64()
		prop, ok := propMap[propID]
		if !ok {
			continue
		}
		logger.Printlnf("Proposal %d, index %d has been challenged by %s.", propID, event.Index.Uint64(), event.Challenger.Hex())
		defendableProposals = append(defendableProposals, defendableProposal{
			challengeEvent: &event,
			proposal:       prop,
		})
	}

	// Answer the oldest challenges first since each challenge has its own timeout window.
	slices.SortFunc(defendableProposals, func(a, b defendableProposal) int {
		if c := a.challengeEvent.Timestamp.Compare(b.challengeEvent.Timestamp); c != 0 {
			return c
		}
		if c := cmp.Compare(a.proposal.ID, b.proposal.ID); c != 0 {
			return c
		}
		return a.challengeEvent.Index.Cmp(b.challengeEvent.Index)
	})

	return defendableProposals, nil
}

// defendProposals submits challenge responses in nonce-sequenced batches so
// multiple responses can be included in the same block.
func (t *Task) defendProposals(backend defenseBackend, props []defendableProposal) (defended int, failed int, declined bool, retErr error) {
	baseOpts, err := t.Wallet.GetNodeAccountTransactor()
	if err != nil {
		return 0, len(props), false, err
	}

	batchSize := t.getMaxBatchSize()
	cursor := 0
	var (
		carryover       []preparedDefense
		minNextNonce    uint64
		hasMinNextNonce bool
		errs            []error
	)

	for cursor < len(props) || len(carryover) > 0 {
		// Step 1: Fill the batch up to batchSize using any carried-over prepared
		// items first, then preparing newly sliced items from props.
		for len(carryover) < batchSize && cursor < len(props) {
			need := batchSize - len(carryover)
			end := min(cursor+need, len(props))
			newPrepared, prepDefended, prepFailed, prepErrs := t.prepareBatch(backend, baseOpts, props[cursor:end])
			defended += prepDefended
			failed += prepFailed
			errs = append(errs, prepErrs...)
			carryover = append(carryover, newPrepared...)
			cursor = end
		}

		if len(carryover) == 0 {
			break
		}

		batch := carryover
		var totalLimits gaslimit.Limits
		for _, item := range batch {
			totalLimits = totalLimits.Add(item.limits)
		}

		// Step 2: Compute gas fees once for the batch using the daemon's gas policy
		gasOpts := *baseOpts
		ok, err := t.Gas.Apply(&gasOpts, totalLimits, &logger)
		if err != nil {
			errs = append(errs, fmt.Errorf("could not determine gas price for challenge defense batch: %w", err))
			failed += len(batch) + (len(props) - cursor)
			break
		}
		if !ok {
			return defended, failed, true, errors.Join(errs...)
		}

		// Step 3: Fetch starting nonce, ensuring it never moves backwards past our confirmed nonces
		pendingNonce, err := backend.PendingNonceAt(context.Background(), baseOpts.From)
		if err != nil {
			errs = append(errs, fmt.Errorf("could not get pending nonce: %w", err))
			failed += len(batch) + (len(props) - cursor)
			break
		}
		nextNonce := pendingNonce
		if hasMinNextNonce && nextNonce < minNextNonce {
			nextNonce = minNextNonce
		}

		logger.Printlnf("Submitting batch of %d challenge response(s) starting at nonce %d...", len(batch), nextNonce)

		// Step 4: Submit transactions sequentially with contiguous explicit nonces.
		// If a mid-batch send fails (e.g., EL per-sender txpool limit or low ETH balance),
		// stop filling the batch so there is no nonce gap, wait for the already-sent txs
		// to confirm, and retry the carried-over unsent items in the next batch.
		sent := make([]*pendingDefenseTx, 0, len(batch))
		carryover = nil
		aborted := false

		for i, item := range batch {
			propID := item.prop.proposal.ID
			idx := item.prop.challengeEvent.Index.Uint64()

			txOpts := *baseOpts
			txOpts.Nonce = new(big.Int).SetUint64(nextNonce)
			txOpts.GasFeeCap = cloneBigInt(gasOpts.GasFeeCap)
			txOpts.GasTipCap = cloneBigInt(gasOpts.GasTipCap)
			txOpts.GasLimit = item.limits.Safe

			hash, err := backend.SubmitRoot(propID, idx, item.pollard, &txOpts)
			if err != nil {
				if len(sent) == 0 {
					errs = append(errs, fmt.Errorf("could not respond to challenge against proposal %d, index %d: %w", propID, idx, err))
					failed += len(batch) + (len(props) - cursor)
					aborted = true
					break
				}
				logger.Printlnf("Stopping batch early after %d/%d transaction(s) due to submission error on proposal %d, index %d (nonce %d): %v. Remaining challenges will be retried after this batch confirms.",
					len(sent), len(batch), propID, idx, nextNonce, err)
				carryover = append([]preparedDefense(nil), batch[i:]...)
				break
			}

			t.logSubmittedTx(propID, idx, nextNonce, hash, len(batch) == 1)
			sent = append(sent, &pendingDefenseTx{
				item:      item,
				nonce:     nextNonce,
				gasFeeCap: cloneBigInt(gasOpts.GasFeeCap),
				gasTipCap: cloneBigInt(gasOpts.GasTipCap),
				gasLimit:  item.limits.Safe,
				hashes:    []common.Hash{hash},
			})
			nextNonce++
		}

		if aborted {
			break
		}

		// Step 5: Wait for all sent transactions in this batch to confirm, with RBF on timeout
		logger.Printlnf("Waiting for %d challenge response transaction(s) to be validated...", len(sent))
		batchDefended, batchFailed, maxConfirmedNonce, hasConfirmed, stillStuck, waitErrs := t.waitAndRbfBatch(backend, baseOpts, sent)
		defended += batchDefended
		failed += batchFailed
		errs = append(errs, waitErrs...)

		if hasConfirmed && (!hasMinNextNonce || maxConfirmedNonce+1 > minNextNonce) {
			minNextNonce = maxConfirmedNonce + 1
			hasMinNextNonce = true
		}

		if stillStuck {
			// Avoid piling additional batches behind unconfirmed nonces.
			failed += len(carryover) + (len(props) - cursor)
			break
		}
	}

	return defended, failed, false, errors.Join(errs...)
}

func (t *Task) prepareBatch(
	backend defenseBackend,
	baseOpts *bind.TransactOpts,
	chunk []defendableProposal,
) (prepared []preparedDefense, skippedDefended int, failed int, errs []error) {
	type pollardItem struct {
		prop    defendableProposal
		pollard []types.VotingTreeNode
	}

	// Generate pollards sequentially (uses in-memory cached snapshot/trees in ProposalManager).
	pollards := make([]pollardItem, 0, len(chunk))
	for _, prop := range chunk {
		propID := prop.proposal.ID
		idx := prop.challengeEvent.Index.Uint64()
		pollard, err := backend.GetArtifactsForChallengeResponse(prop.proposal.TargetBlock, idx)
		if err != nil {
			err = fmt.Errorf("error getting pollard for response to challenge against proposal %d, index %d: %w", propID, idx, err)
			logger.Println(err.Error())
			errs = append(errs, err)
			failed++
			continue
		}
		pollards = append(pollards, pollardItem{
			prop:    prop,
			pollard: pollard,
		})
	}
	if len(pollards) == 0 {
		return nil, 0, failed, errs
	}

	// Estimate gas concurrently with bounded parallelism.
	type estResult struct {
		limits gaslimit.Limits
		err    error
	}
	results := make([]estResult, len(pollards))
	var eg errgroup.Group
	eg.SetLimit(t.getEstimateConcurrency())
	for i, item := range pollards {
		eg.Go(func() error {
			estOpts := *baseOpts
			limits, err := backend.EstimateSubmitRootGas(item.prop.proposal.ID, item.prop.challengeEvent.Index.Uint64(), item.pollard, &estOpts)
			results[i] = estResult{limits: limits, err: err}
			return nil
		})
	}
	_ = eg.Wait()

	prepared = make([]preparedDefense, 0, len(pollards))
	for i, item := range pollards {
		res := results[i]
		if res.err != nil {
			propID := item.prop.proposal.ID
			idx := item.prop.challengeEvent.Index.Uint64()
			// Re-check latest state: the challenge may have already been responded to.
			states, stateErr := backend.GetChallengeStates([]uint64{propID}, []uint64{idx}, nil)
			if stateErr == nil && len(states) == 1 && states[0] != types.ChallengeState_Challenged {
				logger.Printlnf("Proposal %d, index %d is no longer challenged (state %d); skipping.", propID, idx, states[0])
				skippedDefended++
				continue
			}
			err := fmt.Errorf("could not estimate gas to respond to challenge against proposal %d, index %d: %w", propID, idx, res.err)
			logger.Println(err.Error())
			errs = append(errs, err)
			failed++
			continue
		}

		prepared = append(prepared, preparedDefense{
			prop:    item.prop,
			pollard: item.pollard,
			limits:  res.limits,
		})
	}

	return prepared, skippedDefended, failed, errs
}

func (t *Task) waitAndRbfBatch(
	backend defenseBackend,
	baseOpts *bind.TransactOpts,
	sent []*pendingDefenseTx,
) (defended int, failed int, maxConfirmedNonce uint64, hasConfirmed bool, stillStuck bool, errs []error) {
	remaining := append([]*pendingDefenseTx(nil), sent...)
	maxRbf := t.getMaxRbfAttempts()

	for attempt := 0; attempt <= maxRbf; attempt++ {
		waitCtx, cancel := context.WithTimeout(context.Background(), t.getBatchWaitTimeout())
		var roundDefended, roundFailed int
		var roundMaxNonce uint64
		var roundHasConfirmed bool
		var roundErrs []error

		remaining, roundDefended, roundFailed, roundMaxNonce, roundHasConfirmed, roundErrs =
			t.pollBatchReceipts(waitCtx, backend, baseOpts.From, remaining)
		cancel()

		defended += roundDefended
		failed += roundFailed
		errs = append(errs, roundErrs...)
		if roundHasConfirmed && (!hasConfirmed || roundMaxNonce > maxConfirmedNonce) {
			maxConfirmedNonce = roundMaxNonce
			hasConfirmed = true
		}

		if len(remaining) == 0 {
			return defended, failed, maxConfirmedNonce, hasConfirmed, false, errs
		}

		if attempt == maxRbf {
			for _, p := range remaining {
				propID := p.item.prop.proposal.ID
				idx := p.item.prop.challengeEvent.Index.Uint64()
				err := fmt.Errorf("challenge response for proposal %d, index %d (nonce %d) was not confirmed after %d replacement attempt(s)", propID, idx, p.nonce, maxRbf)
				logger.Println(err.Error())
				errs = append(errs, err)
				failed++
			}
			return defended, failed, maxConfirmedNonce, hasConfirmed, true, errs
		}

		logger.Printlnf("%d transaction(s) still pending after %s; attempting fee bump replacement (%d/%d)...",
			len(remaining), t.getBatchWaitTimeout(), attempt+1, maxRbf)
		t.replacePendingBatch(backend, baseOpts, remaining)
	}

	return defended, failed, maxConfirmedNonce, hasConfirmed, len(remaining) > 0, errs
}

func (t *Task) pollBatchReceipts(
	ctx context.Context,
	backend defenseBackend,
	from common.Address,
	pending []*pendingDefenseTx,
) (remaining []*pendingDefenseTx, defended int, failed int, maxConfirmedNonce uint64, hasConfirmed bool, errs []error) {
	remaining = pending
	ticker := time.NewTicker(t.getReceiptPollInterval())
	defer ticker.Stop()

	recordReceipt := func(p *pendingDefenseTx, receipt *ethtypes.Receipt, hash common.Hash) {
		if !hasConfirmed || p.nonce > maxConfirmedNonce {
			maxConfirmedNonce = p.nonce
			hasConfirmed = true
		}
		propID := p.item.prop.proposal.ID
		idx := p.item.prop.challengeEvent.Index.Uint64()
		if receipt.Status == ethtypes.ReceiptStatusSuccessful {
			defended++
			logger.Printlnf("Successfully responded to challenge against proposal %d, index %d (tx %s).", propID, idx, hash.Hex())
		} else {
			failed++
			err := fmt.Errorf("challenge response transaction %s for proposal %d, index %d reverted (status 0)", hash.Hex(), propID, idx)
			logger.Println(err.Error())
			errs = append(errs, err)
		}
	}

	checkOnce := func(queryCtx context.Context) {
		nextRemaining := remaining[:0]
		for _, p := range remaining {
			if receipt, hash, found := findReceiptForPending(queryCtx, backend, p); found {
				recordReceipt(p, receipt, hash)
				continue
			}
			nextRemaining = append(nextRemaining, p)
		}
		remaining = nextRemaining

		if len(remaining) == 0 {
			return
		}

		// Detect if an external transaction consumed one of our pending nonces.
		confirmedNonce, err := backend.NonceAt(queryCtx, from, nil)
		if err != nil {
			return
		}

		stillPending := remaining[:0]
		for _, p := range remaining {
			if p.nonce < confirmedNonce {
				// Re-check our own hashes once more to avoid racing with block inclusion.
				if receipt, hash, found := findReceiptForPending(queryCtx, backend, p); found {
					recordReceipt(p, receipt, hash)
					continue
				}
				propID := p.item.prop.proposal.ID
				idx := p.item.prop.challengeEvent.Index.Uint64()
				err := fmt.Errorf("challenge response for proposal %d, index %d (nonce %d) was superseded by another transaction", propID, idx, p.nonce)
				logger.Println(err.Error())
				errs = append(errs, err)
				failed++
				continue
			}
			stillPending = append(stillPending, p)
		}
		remaining = stillPending
	}

	for {
		checkOnce(ctx)
		if len(remaining) == 0 {
			return remaining, defended, failed, maxConfirmedNonce, hasConfirmed, errs
		}
		select {
		case <-ctx.Done():
			// One final non-cancelled check in case confirmation landed at the deadline.
			checkOnce(context.Background())
			return remaining, defended, failed, maxConfirmedNonce, hasConfirmed, errs
		case <-ticker.C:
		}
	}
}

func findReceiptForPending(ctx context.Context, backend defenseBackend, p *pendingDefenseTx) (*ethtypes.Receipt, common.Hash, bool) {
	for _, h := range p.hashes {
		receipt, err := backend.TransactionReceipt(ctx, h)
		if err == nil && receipt != nil {
			return receipt, h, true
		}
		if err != nil && !errors.Is(err, ethereum.NotFound) && !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
			logger.Warnlnf("Warning: transient error checking receipt for %s: %v", h.Hex(), err)
		}
	}
	return nil, common.Hash{}, false
}

func (t *Task) replacePendingBatch(backend defenseBackend, baseOpts *bind.TransactOpts, pending []*pendingDefenseTx) {
	var remLimits gaslimit.Limits
	for _, p := range pending {
		remLimits = remLimits.Add(p.item.limits)
	}

	freshOpts := *baseOpts
	ok, err := t.Gas.Apply(&freshOpts, remLimits, &logger)
	if err != nil || !ok {
		if err != nil {
			logger.Warnlnf("Warning: could not refresh gas price for replacement transactions: %v", err)
		}
		return
	}

	var manualMaxFeeWei *big.Int
	if t.Cfg != nil {
		if mmf := t.Cfg.Smartnode.GetManualMaxFee(); mmf.IsPositive() {
			manualMaxFeeWei = mmf.ToWei().BigInt()
		}
	}

	bumpPct := t.getRbfBumpPercent()
	warnedManualCap := false

	for _, p := range pending {
		// Skip if it just confirmed right before replacement.
		if _, _, found := findReceiptForPending(context.Background(), backend, p); found {
			continue
		}

		newFeeCap := maxBigInt(freshOpts.GasFeeCap, bumpWei(p.gasFeeCap, bumpPct))
		newTipCap := maxBigInt(freshOpts.GasTipCap, bumpWei(p.gasTipCap, bumpPct))

		if manualMaxFeeWei != nil && newFeeCap != nil && newFeeCap.Cmp(manualMaxFeeWei) > 0 {
			if p.gasFeeCap != nil && p.gasFeeCap.Cmp(manualMaxFeeWei) >= 0 {
				if !warnedManualCap {
					logger.Warnlnf("Warning: pending challenge response(s) are already at the configured manual max fee (%s gwei); skipping fee bump.",
						units.NewWei(manualMaxFeeWei).ToGwei())
					warnedManualCap = true
				}
				continue
			}
			newFeeCap = new(big.Int).Set(manualMaxFeeWei)
		}

		if newFeeCap != nil && newTipCap != nil && newTipCap.Cmp(newFeeCap) > 0 {
			newTipCap = new(big.Int).Set(newFeeCap)
		}

		propID := p.item.prop.proposal.ID
		idx := p.item.prop.challengeEvent.Index.Uint64()

		rbfOpts := *baseOpts
		rbfOpts.Nonce = new(big.Int).SetUint64(p.nonce)
		rbfOpts.GasFeeCap = cloneBigInt(newFeeCap)
		rbfOpts.GasTipCap = cloneBigInt(newTipCap)
		rbfOpts.GasLimit = p.gasLimit

		newHash, err := backend.SubmitRoot(propID, idx, p.item.pollard, &rbfOpts)
		if err != nil {
			logger.Warnlnf("Warning: could not submit replacement transaction for proposal %d, index %d (nonce %d): %v", propID, idx, p.nonce, err)
			continue
		}

		p.hashes = append(p.hashes, newHash)
		p.gasFeeCap = cloneBigInt(newFeeCap)
		p.gasTipCap = cloneBigInt(newTipCap)
		logger.Printlnf("Submitted replacement transaction %s for proposal %d, index %d (nonce %d).", newHash.Hex(), propID, idx, p.nonce)
	}
}

func (t *Task) logSubmittedTx(propID uint64, index uint64, nonce uint64, hash common.Hash, verboseWatchURL bool) {
	logger.Printlnf("Submitted challenge response for proposal %d, index %d (nonce %d) with hash %s.", propID, index, nonce, hash.Hex())
	if verboseWatchURL && t.Cfg != nil {
		if txWatchUrl := t.Cfg.Smartnode.GetTxWatchUrl(); txWatchUrl != "" {
			logger.Printlnf("You may follow its progress by visiting:")
			logger.Printlnf("%s/%s\n", txWatchUrl, hash.Hex())
		}
	}
}

func subtractWithFloor(block *big.Int, margin uint64) *big.Int {
	if block == nil {
		return big.NewInt(0)
	}
	marginBig := new(big.Int).SetUint64(margin)
	if block.Cmp(marginBig) <= 0 {
		return big.NewInt(0)
	}
	return new(big.Int).Sub(block, marginBig)
}

func cloneBigInt(v *big.Int) *big.Int {
	if v == nil {
		return nil
	}
	return new(big.Int).Set(v)
}

func maxBigInt(a, b *big.Int) *big.Int {
	if a == nil {
		return cloneBigInt(b)
	}
	if b == nil {
		return cloneBigInt(a)
	}
	if a.Cmp(b) >= 0 {
		return new(big.Int).Set(a)
	}
	return new(big.Int).Set(b)
}

func bumpWei(v *big.Int, pct int64) *big.Int {
	if v == nil || v.Sign() <= 0 {
		return big.NewInt(0)
	}
	// ceil(v * (100 + pct) / 100), always at least v + 1
	num := new(big.Int).Mul(v, big.NewInt(100+pct))
	num.Add(num, big.NewInt(99))
	bumped := num.Div(num, big.NewInt(100))
	if bumped.Cmp(v) <= 0 {
		bumped = new(big.Int).Add(v, big.NewInt(1))
	}
	return bumped
}
