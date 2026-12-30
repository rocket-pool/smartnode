package defendpdaopropstask

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/shopspring/decimal"

	"github.com/rocket-pool/smartnode/bindings/dao/protocol"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/rocketpool/task"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	"github.com/rocket-pool/smartnode/shared/units"
)

// --- test doubles ---------------------------------------------------------

type stubWallet struct {
	wallet.Wallet
	from common.Address
	err  error
}

func (w stubWallet) GetNodeAccountTransactor() (*bind.TransactOpts, error) {
	if w.err != nil {
		return nil, w.err
	}
	return &bind.TransactOpts{
		From:    w.from,
		Context: context.Background(),
	}, nil
}

type stubGasPolicy struct {
	mu      sync.Mutex
	calls   int
	feeCap  *big.Int
	tipCap  *big.Int
	decline bool
	err     error
	onApply func(call int, opts *bind.TransactOpts, limits gaslimit.Limits) (bool, error)
}

func (p *stubGasPolicy) Apply(opts *bind.TransactOpts, limits gaslimit.Limits, _ *log.ColorLogger) (bool, error) {
	p.mu.Lock()
	p.calls++
	call := p.calls
	fn := p.onApply
	feeCap := cloneBigInt(p.feeCap)
	tipCap := cloneBigInt(p.tipCap)
	decline := p.decline
	err := p.err
	p.mu.Unlock()

	if fn != nil {
		return fn(call, opts, limits)
	}
	if err != nil {
		return false, err
	}
	if decline {
		return false, nil
	}
	opts.GasFeeCap = feeCap
	opts.GasTipCap = tipCap
	opts.GasLimit = limits.Safe
	return true, nil
}

type stubBeaconClient struct {
	beacon.Client
	elBlock uint64
}

func (b *stubBeaconClient) GetBeaconBlock(_ string) (beacon.BeaconBlock, bool, error) {
	return beacon.BeaconBlock{
		HasExecutionPayload:  true,
		ExecutionBlockNumber: b.elBlock,
	}, true, nil
}

type submittedCall struct {
	proposalID uint64
	index      uint64
	nonce      uint64
	gasFeeCap  *big.Int
	gasTipCap  *big.Int
	gasLimit   uint64
	hash       common.Hash
}

type mockBackend struct {
	mu sync.Mutex

	// Event and state queries
	eventsByRange func(proposalIDs []uint64, startBlock, endBlock *big.Int) ([]protocol.ChallengeSubmitted, error)
	events        []protocol.ChallengeSubmitted
	scanRanges    [][2]uint64
	states        map[challengeKey]types.ChallengeState
	stateCalls    int

	// Artifact & gas estimation
	artifactErr   map[uint64]error
	estimateErr   map[uint64]error
	estimateCalls atomic.Int32
	onEstimate    func(proposalID, index uint64) (gaslimit.Limits, error)

	// Nonces, submission & receipts
	pendingNonce uint64
	confirmed    uint64
	latestBlock  uint64
	txCounter    uint64
	submissions  []submittedCall
	receipts     map[common.Hash]*ethtypes.Receipt

	onSubmit  func(proposalID, index uint64, opts *bind.TransactOpts) (common.Hash, error)
	onReceipt func(hash common.Hash) (*ethtypes.Receipt, error)
}

func newMockBackend(startNonce, latestBlock uint64) *mockBackend {
	return &mockBackend{
		states:       make(map[challengeKey]types.ChallengeState),
		artifactErr:  make(map[uint64]error),
		estimateErr:  make(map[uint64]error),
		receipts:     make(map[common.Hash]*ethtypes.Receipt),
		pendingNonce: startNonce,
		confirmed:    startNonce,
		latestBlock:  latestBlock,
	}
}

func (m *mockBackend) nextHash() common.Hash {
	m.txCounter++
	return common.BigToHash(big.NewInt(int64(m.txCounter)))
}

func (m *mockBackend) GetChallengeSubmittedEvents(proposalIDs []uint64, startBlock, endBlock *big.Int, _ *bind.CallOpts) ([]protocol.ChallengeSubmitted, error) {
	m.mu.Lock()
	m.scanRanges = append(m.scanRanges, [2]uint64{startBlock.Uint64(), endBlock.Uint64()})
	fn := m.eventsByRange
	ev := append([]protocol.ChallengeSubmitted(nil), m.events...)
	m.mu.Unlock()

	if fn != nil {
		return fn(proposalIDs, startBlock, endBlock)
	}
	return ev, nil
}

func (m *mockBackend) GetChallengeStates(proposalIDs []uint64, indices []uint64, _ *bind.CallOpts) ([]types.ChallengeState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stateCalls++
	out := make([]types.ChallengeState, len(proposalIDs))
	for i := range proposalIDs {
		key := challengeKey{proposalID: proposalIDs[i], index: indices[i]}
		if st, ok := m.states[key]; ok {
			out[i] = st
		} else {
			out[i] = types.ChallengeState_Challenged
		}
	}
	return out, nil
}

func (m *mockBackend) GetArtifactsForChallengeResponse(_ uint32, challengedIndex uint64) ([]types.VotingTreeNode, error) {
	m.mu.Lock()
	err := m.artifactErr[challengedIndex]
	m.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return []types.VotingTreeNode{{Sum: big.NewInt(1), Hash: common.BigToHash(big.NewInt(int64(challengedIndex)))}}, nil
}

func (m *mockBackend) EstimateSubmitRootGas(proposalID uint64, index uint64, _ []types.VotingTreeNode, _ *bind.TransactOpts) (gaslimit.Limits, error) {
	m.estimateCalls.Add(1)
	m.mu.Lock()
	fn := m.onEstimate
	err := m.estimateErr[index]
	m.mu.Unlock()
	if fn != nil {
		return fn(proposalID, index)
	}
	if err != nil {
		return gaslimit.Limits{}, err
	}
	return gaslimit.Limits{Estimated: 200_000, Safe: 300_000}, nil
}

func (m *mockBackend) SubmitRoot(proposalID uint64, index uint64, _ []types.VotingTreeNode, opts *bind.TransactOpts) (common.Hash, error) {
	m.mu.Lock()
	fn := m.onSubmit
	m.mu.Unlock()

	if fn != nil {
		return fn(proposalID, index, opts)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	h := m.nextHash()
	nonce := opts.Nonce.Uint64()
	m.submissions = append(m.submissions, submittedCall{
		proposalID: proposalID,
		index:      index,
		nonce:      nonce,
		gasFeeCap:  cloneBigInt(opts.GasFeeCap),
		gasTipCap:  cloneBigInt(opts.GasTipCap),
		gasLimit:   opts.GasLimit,
		hash:       h,
	})
	if nonce+1 > m.pendingNonce {
		m.pendingNonce = nonce + 1
	}
	m.receipts[h] = &ethtypes.Receipt{TxHash: h, Status: ethtypes.ReceiptStatusSuccessful}
	if nonce+1 > m.confirmed {
		m.confirmed = nonce + 1
	}
	m.states[challengeKey{proposalID: proposalID, index: index}] = types.ChallengeState_Responded
	return h, nil
}

func (m *mockBackend) PendingNonceAt(_ context.Context, _ common.Address) (uint64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.pendingNonce, nil
}

func (m *mockBackend) NonceAt(_ context.Context, _ common.Address, _ *big.Int) (uint64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.confirmed, nil
}

func (m *mockBackend) TransactionReceipt(_ context.Context, hash common.Hash) (*ethtypes.Receipt, error) {
	m.mu.Lock()
	fn := m.onReceipt
	r := m.receipts[hash]
	m.mu.Unlock()
	if fn != nil {
		return fn(hash)
	}
	if r == nil {
		return nil, ethereum.NotFound
	}
	return r, nil
}

func (m *mockBackend) BlockNumber(_ context.Context) (uint64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.latestBlock, nil
}

// --- helpers --------------------------------------------------------------

func newTestTask(t *testing.T, nodeAddr common.Address, backend defenseBackend, gas *stubGasPolicy) *Task {
	t.Helper()
	cfg, err := config.NewRocketPoolConfig(t.TempDir(), true)
	if err != nil {
		t.Fatalf("NewRocketPoolConfig: %v", err)
	}
	maxRbf := 2
	reorgMargin := uint64(32)
	return &Task{
		Services: task.Services{
			Cfg:         cfg,
			Wallet:      stubWallet{from: nodeAddr},
			NodeAddress: nodeAddr,
			BC:          &stubBeaconClient{elBlock: 100},
			Gas:         gas,
		},
		intervalSize:        big.NewInt(1000),
		maxBatchSize:        16,
		estimateConcurrency: 4,
		batchWaitTimeout:    25 * time.Millisecond,
		receiptPollInterval: 2 * time.Millisecond,
		maxRbfAttempts:      &maxRbf,
		rbfBumpPercent:      15,
		reorgSafetyMargin:   &reorgMargin,
		maxRescanDuration:   5 * time.Second,
		backend:             backend,
	}
}

func makeNetworkState(nodeAddr common.Address, elBlock uint64, proposals ...protocol.ProtocolDaoProposalDetails) *state.NetworkStateIndex {
	return &state.NetworkStateIndex{
		NetworkState: &state.NetworkState{
			ElBlockNumber: elBlock,
			BeaconConfig: beacon.Eth2Config{
				GenesisTime:    1_700_000_000,
				SecondsPerSlot: 12,
			},
			ProtocolDaoProposalDetails: proposals,
		},
	}
}

func makePendingProposal(id uint64, proposer common.Address, targetBlock uint32) protocol.ProtocolDaoProposalDetails {
	return protocol.ProtocolDaoProposalDetails{
		ID:              id,
		ProposerAddress: proposer,
		State:           types.ProtocolDaoProposalState_Pending,
		CreatedTime:     time.Unix(1_700_000_120, 0),
		TargetBlock:     targetBlock,
	}
}

func makeChallengeEvent(propID, index uint64, ts time.Time) protocol.ChallengeSubmitted {
	return protocol.ChallengeSubmitted{
		ProposalID: new(big.Int).SetUint64(propID),
		Challenger: common.HexToAddress("0x000000000000000000000000000000000000c0de"),
		Index:      new(big.Int).SetUint64(index),
		Timestamp:  ts,
	}
}

// --- tests ----------------------------------------------------------------

func TestSpamBurstBatchesSequentialNoncesBeforeWaiting(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	backend := newMockBackend(10, 500)
	gas := &stubGasPolicy{
		feeCap: big.NewInt(20_000_000_000),
		tipCap: big.NewInt(1_000_000_000),
	}

	// Create 40 spam challenges -> should be submitted in 3 batches: 16, 16, 8.
	const totalChallenges = 40
	baseTime := time.Unix(1_700_001_000, 0)
	for i := uint64(1); i <= totalChallenges; i++ {
		backend.events = append(backend.events, makeChallengeEvent(7, i, baseTime.Add(time.Duration(i)*time.Second)))
	}

	// Track in-flight batches: do NOT mine receipts until an entire batch has been
	// submitted, proving transactions are pipelined rather than send-and-wait 1-by-1.
	var (
		mu             sync.Mutex
		inFlight       []common.Hash
		batchSizes     []int
		submittedOrder []submittedCall
	)
	backend.onSubmit = func(propID, idx uint64, opts *bind.TransactOpts) (common.Hash, error) {
		mu.Lock()
		defer mu.Unlock()
		h := backend.nextHash()
		nonce := opts.Nonce.Uint64()
		if nonce+1 > backend.pendingNonce {
			backend.pendingNonce = nonce + 1
		}
		inFlight = append(inFlight, h)
		submittedOrder = append(submittedOrder, submittedCall{
			proposalID: propID,
			index:      idx,
			nonce:      nonce,
			gasFeeCap:  cloneBigInt(opts.GasFeeCap),
			gasTipCap:  cloneBigInt(opts.GasTipCap),
			gasLimit:   opts.GasLimit,
			hash:       h,
		})
		return h, nil
	}
	backend.onReceipt = func(hash common.Hash) (*ethtypes.Receipt, error) {
		mu.Lock()
		defer mu.Unlock()
		// When the waiter begins polling receipts for the current batch, mine all in-flight txs together.
		if len(inFlight) > 0 {
			batchSizes = append(batchSizes, len(inFlight))
			for _, h := range inFlight {
				backend.receipts[h] = &ethtypes.Receipt{TxHash: h, Status: ethtypes.ReceiptStatusSuccessful}
			}
			backend.confirmed = backend.pendingNonce
			inFlight = nil
		}
		if r := backend.receipts[hash]; r != nil {
			return r, nil
		}
		return nil, ethereum.NotFound
	}

	task := newTestTask(t, nodeAddr, backend, gas)
	ns := makeNetworkState(nodeAddr, 500, makePendingProposal(7, nodeAddr, 450))

	if err := task.Run(ns); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if len(submittedOrder) != totalChallenges {
		t.Fatalf("submitted %d txs, want %d", len(submittedOrder), totalChallenges)
	}
	wantBatches := []int{16, 16, 8}
	if !slices.Equal(batchSizes, wantBatches) {
		t.Fatalf("batch sizes = %v, want %v", batchSizes, wantBatches)
	}
	// Gas policy applied once per batch (3 batches), not once per challenge (40).
	if gas.calls != 3 {
		t.Fatalf("gas.Apply called %d times, want 3", gas.calls)
	}
	// Challenge states fetched in a single batched call.
	if backend.stateCalls != 1 {
		t.Fatalf("GetChallengeStates called %d times, want 1", backend.stateCalls)
	}
	// Nonces must be strictly contiguous 10..49.
	for i, s := range submittedOrder {
		wantNonce := uint64(10 + i)
		if s.nonce != wantNonce {
			t.Fatalf("submission %d nonce = %d, want %d", i, s.nonce, wantNonce)
		}
		if s.gasLimit != 300_000 {
			t.Fatalf("submission %d gasLimit = %d, want 300000", i, s.gasLimit)
		}
	}
	if task.lastScannedBlock == nil || task.lastScannedBlock.Uint64() != 500 {
		t.Fatalf("lastScannedBlock = %v, want 500", task.lastScannedBlock)
	}
}

func TestUrgencyOrderingDeduplicationAndStateFiltering(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	backend := newMockBackend(0, 200)
	gas := &stubGasPolicy{feeCap: big.NewInt(10_000_000_000), tipCap: big.NewInt(1_000_000_000)}

	t0 := time.Unix(1_700_001_000, 0)
	backend.events = []protocol.ChallengeSubmitted{
		makeChallengeEvent(1, 30, t0.Add(30*time.Second)),
		makeChallengeEvent(1, 10, t0.Add(10*time.Second)),
		makeChallengeEvent(1, 20, t0.Add(20*time.Second)),
		// Duplicate of (1, 30) with an earlier timestamp -> should pull index 30 ahead of 10!
		makeChallengeEvent(1, 30, t0.Add(5*time.Second)),
		// Already responded -> should be skipped.
		makeChallengeEvent(1, 99, t0.Add(1*time.Second)),
	}
	backend.states[challengeKey{proposalID: 1, index: 99}] = types.ChallengeState_Responded

	task := newTestTask(t, nodeAddr, backend, gas)
	ns := makeNetworkState(nodeAddr, 200, makePendingProposal(1, nodeAddr, 150))

	if err := task.Run(ns); err != nil {
		t.Fatalf("Run: %v", err)
	}

	gotIndices := make([]uint64, len(backend.submissions))
	for i, s := range backend.submissions {
		gotIndices[i] = s.index
	}
	wantIndices := []uint64{30, 10, 20}
	if !slices.Equal(gotIndices, wantIndices) {
		t.Fatalf("submitted indices = %v, want %v (oldest first, deduplicated)", gotIndices, wantIndices)
	}
}

func TestMidBatchSendCapGracefullyStopsAndRetriesCarryover(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	backend := newMockBackend(100, 300)
	gas := &stubGasPolicy{feeCap: big.NewInt(15_000_000_000), tipCap: big.NewInt(1_000_000_000)}

	// 12 challenges, task batchSize=16, but simulated EL enforces a strict cap of 5 pending txs per sender.
	baseTime := time.Unix(1_700_001_000, 0)
	for i := uint64(1); i <= 12; i++ {
		backend.events = append(backend.events, makeChallengeEvent(3, i, baseTime.Add(time.Duration(i)*time.Second)))
	}

	const elPerSenderCap = 5
	var (
		mu             sync.Mutex
		inFlight       []common.Hash
		submittedOrder []submittedCall
	)
	backend.onSubmit = func(propID, idx uint64, opts *bind.TransactOpts) (common.Hash, error) {
		mu.Lock()
		defer mu.Unlock()
		if len(inFlight) >= elPerSenderCap {
			return common.Hash{}, errors.New("txpool per-sender limit reached")
		}
		h := backend.nextHash()
		nonce := opts.Nonce.Uint64()
		if nonce+1 > backend.pendingNonce {
			backend.pendingNonce = nonce + 1
		}
		inFlight = append(inFlight, h)
		submittedOrder = append(submittedOrder, submittedCall{
			proposalID: propID,
			index:      idx,
			nonce:      nonce,
			hash:       h,
		})
		return h, nil
	}
	backend.onReceipt = func(hash common.Hash) (*ethtypes.Receipt, error) {
		mu.Lock()
		defer mu.Unlock()
		if len(inFlight) > 0 {
			for _, h := range inFlight {
				backend.receipts[h] = &ethtypes.Receipt{TxHash: h, Status: ethtypes.ReceiptStatusSuccessful}
			}
			backend.confirmed = backend.pendingNonce
			inFlight = nil
		}
		if r := backend.receipts[hash]; r != nil {
			return r, nil
		}
		return nil, ethereum.NotFound
	}

	task := newTestTask(t, nodeAddr, backend, gas)
	ns := makeNetworkState(nodeAddr, 300, makePendingProposal(3, nodeAddr, 250))

	if err := task.Run(ns); err != nil {
		t.Fatalf("Run: %v", err)
	}

	if len(submittedOrder) != 12 {
		t.Fatalf("submitted %d txs, want 12", len(submittedOrder))
	}
	// Nonces must be contiguous 100..111 with zero gaps, and indices 1..12 all answered once.
	for i, s := range submittedOrder {
		if s.nonce != uint64(100+i) {
			t.Fatalf("tx %d nonce = %d, want %d", i, s.nonce, 100+i)
		}
		if s.index != uint64(i+1) {
			t.Fatalf("tx %d index = %d, want %d", i, s.index, i+1)
		}
	}
	// Carryover items must NOT be re-estimated: exactly 12 gas estimates total.
	if got := backend.estimateCalls.Load(); got != 12 {
		t.Fatalf("EstimateSubmitRootGas called %d times, want 12 (carryover should not re-estimate)", got)
	}
}

func TestFirstTxSendFailureAbortsWithoutLooping(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	backend := newMockBackend(1, 200)
	gas := &stubGasPolicy{feeCap: big.NewInt(10_000_000_000), tipCap: big.NewInt(1_000_000_000)}

	t0 := time.Unix(1_700_001_000, 0)
	backend.events = []protocol.ChallengeSubmitted{
		makeChallengeEvent(1, 1, t0),
		makeChallengeEvent(1, 2, t0.Add(time.Second)),
	}
	backend.onSubmit = func(_, _ uint64, _ *bind.TransactOpts) (common.Hash, error) {
		return common.Hash{}, errors.New("insufficient funds")
	}

	task := newTestTask(t, nodeAddr, backend, gas)
	ns := makeNetworkState(nodeAddr, 200, makePendingProposal(1, nodeAddr, 150))

	if err := task.Run(ns); err == nil {
		t.Fatal("expected error when first tx fails to send")
	}
	if task.lastScannedBlock != nil {
		t.Fatalf("lastScannedBlock should remain nil on failure, got %v", task.lastScannedBlock)
	}
}

func TestEstimateFailureSkipsAlreadyRespondedAndContinuesOnRealError(t *testing.T) {
	t.Run("already responded challenge skipped cleanly", func(t *testing.T) {
		nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
		backend := newMockBackend(5, 200)
		gas := &stubGasPolicy{feeCap: big.NewInt(10_000_000_000), tipCap: big.NewInt(1_000_000_000)}

		t0 := time.Unix(1_700_001_000, 0)
		backend.events = []protocol.ChallengeSubmitted{
			makeChallengeEvent(1, 1, t0),
			makeChallengeEvent(1, 2, t0.Add(time.Second)),
		}
		// Index 1 fails estimation because it was just answered on-chain.
		backend.onEstimate = func(propID, index uint64) (gaslimit.Limits, error) {
			if index == 1 {
				backend.mu.Lock()
				backend.states[challengeKey{proposalID: propID, index: index}] = types.ChallengeState_Responded
				backend.mu.Unlock()
				return gaslimit.Limits{}, errors.New("execution reverted: already responded")
			}
			return gaslimit.Limits{Estimated: 200_000, Safe: 300_000}, nil
		}

		task := newTestTask(t, nodeAddr, backend, gas)
		ns := makeNetworkState(nodeAddr, 200, makePendingProposal(1, nodeAddr, 150))

		if err := task.Run(ns); err != nil {
			t.Fatalf("expected nil error when estimate failure was already responded, got: %v", err)
		}
		if len(backend.submissions) != 1 || backend.submissions[0].index != 2 {
			t.Fatalf("expected only index 2 submitted, got %+v", backend.submissions)
		}
		if task.lastScannedBlock == nil || task.lastScannedBlock.Uint64() != 200 {
			t.Fatalf("lastScannedBlock = %v, want 200", task.lastScannedBlock)
		}
	})

	t.Run("real estimate error still defends remaining challenges and preserves lastScannedBlock", func(t *testing.T) {
		nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
		backend := newMockBackend(5, 200)
		gas := &stubGasPolicy{feeCap: big.NewInt(10_000_000_000), tipCap: big.NewInt(1_000_000_000)}

		t0 := time.Unix(1_700_001_000, 0)
		backend.events = []protocol.ChallengeSubmitted{
			makeChallengeEvent(1, 1, t0),
			makeChallengeEvent(1, 2, t0.Add(time.Second)),
			makeChallengeEvent(1, 3, t0.Add(2*time.Second)),
		}
		backend.estimateErr[2] = errors.New("rpc timeout")

		task := newTestTask(t, nodeAddr, backend, gas)
		ns := makeNetworkState(nodeAddr, 200, makePendingProposal(1, nodeAddr, 150))

		if err := task.Run(ns); err == nil {
			t.Fatal("expected error for failed estimate on index 2")
		}
		if len(backend.submissions) != 2 || backend.submissions[0].index != 1 || backend.submissions[1].index != 3 {
			t.Fatalf("expected indices 1 and 3 to still be defended, got %+v", backend.submissions)
		}
		if task.lastScannedBlock != nil {
			t.Fatalf("lastScannedBlock should NOT advance on partial failure, got %v", task.lastScannedBlock)
		}
	})
}

func TestRevertedTxDoesNotBlockRemainingBatchOrNextBatch(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	backend := newMockBackend(10, 300)
	gas := &stubGasPolicy{feeCap: big.NewInt(10_000_000_000), tipCap: big.NewInt(1_000_000_000)}

	t0 := time.Unix(1_700_001_000, 0)
	for i := uint64(1); i <= 4; i++ {
		backend.events = append(backend.events, makeChallengeEvent(2, i, t0.Add(time.Duration(i)*time.Second)))
	}

	backend.onSubmit = func(propID, idx uint64, opts *bind.TransactOpts) (common.Hash, error) {
		backend.mu.Lock()
		defer backend.mu.Unlock()
		h := backend.nextHash()
		nonce := opts.Nonce.Uint64()
		backend.submissions = append(backend.submissions, submittedCall{proposalID: propID, index: idx, nonce: nonce, hash: h})
		if nonce+1 > backend.pendingNonce {
			backend.pendingNonce = nonce + 1
		}
		status := ethtypes.ReceiptStatusSuccessful
		if idx == 2 {
			status = ethtypes.ReceiptStatusFailed
		}
		backend.receipts[h] = &ethtypes.Receipt{TxHash: h, Status: status}
		if nonce+1 > backend.confirmed {
			backend.confirmed = nonce + 1
		}
		return h, nil
	}

	task := newTestTask(t, nodeAddr, backend, gas)
	task.maxBatchSize = 2
	ns := makeNetworkState(nodeAddr, 300, makePendingProposal(2, nodeAddr, 250))

	err := task.Run(ns)
	if err == nil {
		t.Fatal("expected error due to reverted tx for index 2")
	}
	if len(backend.submissions) != 4 {
		t.Fatalf("expected all 4 challenges to be attempted across both batches, got %d", len(backend.submissions))
	}
	if task.lastScannedBlock != nil {
		t.Fatalf("lastScannedBlock must not advance when a tx reverted, got %v", task.lastScannedBlock)
	}
}

func TestStuckTxReplacedWithSameNonceAndBumpedGas(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	backend := newMockBackend(20, 400)
	gas := &stubGasPolicy{
		feeCap: big.NewInt(10_000_000_000), // 10 gwei
		tipCap: big.NewInt(1_000_000_000),  // 1 gwei
	}

	t0 := time.Unix(1_700_001_000, 0)
	backend.events = []protocol.ChallengeSubmitted{
		makeChallengeEvent(5, 1, t0),
		makeChallengeEvent(5, 2, t0.Add(time.Second)),
	}

	var (
		mu       sync.Mutex
		attempts = map[uint64]int{}
		calls    []submittedCall
	)
	backend.onSubmit = func(propID, idx uint64, opts *bind.TransactOpts) (common.Hash, error) {
		mu.Lock()
		defer mu.Unlock()
		h := backend.nextHash()
		nonce := opts.Nonce.Uint64()
		attempts[nonce]++
		calls = append(calls, submittedCall{
			proposalID: propID,
			index:      idx,
			nonce:      nonce,
			gasFeeCap:  cloneBigInt(opts.GasFeeCap),
			gasTipCap:  cloneBigInt(opts.GasTipCap),
			gasLimit:   opts.GasLimit,
			hash:       h,
		})
		if nonce+1 > backend.pendingNonce {
			backend.pendingNonce = nonce + 1
		}
		// Nonce 20 mines immediately; nonce 21 stays stuck on first attempt and mines on RBF attempt #2!
		if nonce == 20 || attempts[nonce] >= 2 {
			backend.receipts[h] = &ethtypes.Receipt{TxHash: h, Status: ethtypes.ReceiptStatusSuccessful}
			if nonce+1 > backend.confirmed {
				backend.confirmed = nonce + 1
			}
		}
		return h, nil
	}

	task := newTestTask(t, nodeAddr, backend, gas)
	ns := makeNetworkState(nodeAddr, 400, makePendingProposal(5, nodeAddr, 350))

	if err := task.Run(ns); err != nil {
		t.Fatalf("Run: %v", err)
	}

	// Expect 3 submissions total: nonce 20 (1x), nonce 21 initial (10 gwei), nonce 21 RBF (>= 11.5 gwei).
	if len(calls) != 3 {
		t.Fatalf("expected 3 SubmitRoot calls (initial batch + 1 RBF), got %d: %+v", len(calls), calls)
	}
	orig := calls[1]
	rbf := calls[2]
	if rbf.nonce != orig.nonce || rbf.nonce != 21 {
		t.Fatalf("RBF nonce = %d, want same nonce %d (21)", rbf.nonce, orig.nonce)
	}
	wantMinFee := big.NewInt(11_500_000_000) // +15% of 10 gwei
	wantMinTip := big.NewInt(1_150_000_000)  // +15% of 1 gwei
	if rbf.gasFeeCap.Cmp(wantMinFee) < 0 {
		t.Fatalf("RBF GasFeeCap = %s, want >= %s", rbf.gasFeeCap, wantMinFee)
	}
	if rbf.gasTipCap.Cmp(wantMinTip) < 0 {
		t.Fatalf("RBF GasTipCap = %s, want >= %s", rbf.gasTipCap, wantMinTip)
	}
	if task.lastScannedBlock == nil || task.lastScannedBlock.Uint64() != 400 {
		t.Fatalf("lastScannedBlock = %v, want 400", task.lastScannedBlock)
	}
}

func TestRbfTracksOriginalHashIfOriginalMinedAfterReplacement(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	backend := newMockBackend(30, 400)
	gas := &stubGasPolicy{
		feeCap: big.NewInt(10_000_000_000),
		tipCap: big.NewInt(1_000_000_000),
	}

	backend.events = []protocol.ChallengeSubmitted{
		makeChallengeEvent(5, 1, time.Unix(1_700_001_000, 0)),
	}

	var (
		mu       sync.Mutex
		origHash common.Hash
		subCount int
	)
	backend.onSubmit = func(_, _ uint64, opts *bind.TransactOpts) (common.Hash, error) {
		mu.Lock()
		defer mu.Unlock()
		h := backend.nextHash()
		subCount++
		if subCount == 1 {
			origHash = h
		} else {
			// Simulate the ORIGINAL tx landing in a block right after the RBF tx was submitted!
			backend.receipts[origHash] = &ethtypes.Receipt{TxHash: origHash, Status: ethtypes.ReceiptStatusSuccessful}
			backend.confirmed = opts.Nonce.Uint64() + 1
		}
		return h, nil
	}

	task := newTestTask(t, nodeAddr, backend, gas)
	ns := makeNetworkState(nodeAddr, 400, makePendingProposal(5, nodeAddr, 350))

	if err := task.Run(ns); err != nil {
		t.Fatalf("expected original hash receipt to be recognized after RBF, got error: %v", err)
	}
	if subCount != 2 {
		t.Fatalf("subCount = %d, want 2", subCount)
	}
}

func TestRbfRespectsManualMaxFeeAndAbortsWhenExhausted(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	backend := newMockBackend(40, 400)
	manualFee := units.NewGwei(25).ToWei().BigInt()
	gas := &stubGasPolicy{
		feeCap: manualFee,
		tipCap: big.NewInt(1_000_000_000),
	}

	t0 := time.Unix(1_700_001_000, 0)
	backend.events = []protocol.ChallengeSubmitted{
		makeChallengeEvent(5, 1, t0),
		makeChallengeEvent(5, 2, t0.Add(time.Second)),
	}

	var submitCount atomic.Int32
	backend.onSubmit = func(_, _ uint64, opts *bind.TransactOpts) (common.Hash, error) {
		submitCount.Add(1)
		if opts.GasFeeCap.Cmp(manualFee) > 0 {
			return common.Hash{}, fmt.Errorf("exceeded manual max fee: %s > %s", opts.GasFeeCap, manualFee)
		}
		// Never mines (remains stuck)
		backend.mu.Lock()
		defer backend.mu.Unlock()
		return backend.nextHash(), nil
	}

	task := newTestTask(t, nodeAddr, backend, gas)
	task.maxBatchSize = 1
	task.Cfg.Smartnode.ManualMaxFee.Value = decimal.NewFromInt(25)
	ns := makeNetworkState(nodeAddr, 400, makePendingProposal(5, nodeAddr, 350))

	err := task.Run(ns)
	if err == nil {
		t.Fatal("expected error when tx remains stuck after exhausting RBF attempts")
	}
	// Already at ManualMaxFee, so no RBF replacement above manual max fee should be sent,
	// and batch 2 (index 2) must NOT be sent behind stuck batch 1!
	if got := submitCount.Load(); got != 1 {
		t.Fatalf("submitCount = %d, want 1 (no bump above ManualMaxFee and no batch 2 behind stuck nonce)", got)
	}
	if task.lastScannedBlock != nil {
		t.Fatalf("lastScannedBlock must remain nil, got %v", task.lastScannedBlock)
	}
}

func TestExternalNonceSupersedingDetectedImmediately(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	backend := newMockBackend(50, 400)
	gas := &stubGasPolicy{feeCap: big.NewInt(10_000_000_000), tipCap: big.NewInt(1_000_000_000)}

	backend.events = []protocol.ChallengeSubmitted{
		makeChallengeEvent(5, 1, time.Unix(1_700_001_000, 0)),
	}
	backend.onSubmit = func(_, _ uint64, _ *bind.TransactOpts) (common.Hash, error) {
		backend.mu.Lock()
		defer backend.mu.Unlock()
		h := backend.nextHash()
		// Simulate an external tx consuming nonce 50 on-chain (no receipt for our hash h).
		backend.confirmed = 51
		backend.pendingNonce = 51
		return h, nil
	}

	task := newTestTask(t, nodeAddr, backend, gas)
	// Use a very long batchWaitTimeout to prove we detect superseding immediately rather than timing out.
	task.batchWaitTimeout = 10 * time.Second
	ns := makeNetworkState(nodeAddr, 400, makePendingProposal(5, nodeAddr, 350))

	start := time.Now()
	err := task.Run(ns)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected error when nonce was superseded by an external transaction")
	}
	if elapsed > time.Second {
		t.Fatalf("took %s to detect superseded nonce, expected immediate detection", elapsed)
	}
	if task.lastScannedBlock != nil {
		t.Fatalf("lastScannedBlock should remain nil, got %v", task.lastScannedBlock)
	}
}

func TestFollowUpRescanCatchesNewChallengesWithoutWaitingForNextCycle(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	backend := newMockBackend(0, 500)
	gas := &stubGasPolicy{feeCap: big.NewInt(10_000_000_000), tipCap: big.NewInt(1_000_000_000)}

	t0 := time.Unix(1_700_001_000, 0)
	wave1 := []protocol.ChallengeSubmitted{makeChallengeEvent(1, 1, t0)}
	wave2 := []protocol.ChallengeSubmitted{
		makeChallengeEvent(1, 1, t0), // still in reorg overlap, already Responded
		makeChallengeEvent(1, 2, t0.Add(12*time.Second)),
		makeChallengeEvent(1, 3, t0.Add(12*time.Second)),
	}

	backend.eventsByRange = func(_ []uint64, _, endBlock *big.Int) ([]protocol.ChallengeSubmitted, error) {
		if endBlock.Uint64() <= 500 {
			// While defending wave 1, new blocks arrive with wave 2 challenges!
			backend.mu.Lock()
			backend.latestBlock = 505
			backend.mu.Unlock()
			return wave1, nil
		}
		return wave2, nil
	}

	task := newTestTask(t, nodeAddr, backend, gas)
	ns := makeNetworkState(nodeAddr, 500, makePendingProposal(1, nodeAddr, 450))

	if err := task.Run(ns); err != nil {
		t.Fatalf("Run: %v", err)
	}

	if len(backend.submissions) != 3 {
		t.Fatalf("expected 3 total submissions across both waves, got %d", len(backend.submissions))
	}
	if task.lastScannedBlock == nil || task.lastScannedBlock.Uint64() != 505 {
		t.Fatalf("lastScannedBlock = %v, want 505", task.lastScannedBlock)
	}
	// Verify second scan overlapped by reorgSafetyMargin (500 - 32 = 468).
	if len(backend.scanRanges) < 2 || backend.scanRanges[1][0] != 468 || backend.scanRanges[1][1] != 505 {
		t.Fatalf("unexpected scan ranges: %v", backend.scanRanges)
	}
}

func TestNoPendingProposalsResetsLastScannedBlock(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	backend := newMockBackend(0, 600)
	gas := &stubGasPolicy{feeCap: big.NewInt(10_000_000_000), tipCap: big.NewInt(1_000_000_000)}

	task := newTestTask(t, nodeAddr, backend, gas)
	task.lastScannedBlock = big.NewInt(500)

	// Proposal is no longer Pending (now ActivePhase1)
	activeProp := makePendingProposal(1, nodeAddr, 450)
	activeProp.State = types.ProtocolDaoProposalState_ActivePhase1
	ns := makeNetworkState(nodeAddr, 600, activeProp)

	if err := task.Run(ns); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if task.lastScannedBlock != nil {
		t.Fatalf("expected lastScannedBlock reset to nil when no pending proposals remain, got %v", task.lastScannedBlock)
	}
}
