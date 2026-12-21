package submitrplpricetask

import (
	"bytes"
	"context"
	"fmt"
	"math/big"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/shopspring/decimal"

	"github.com/rocket-pool/smartnode/bindings/contracts"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	rptask "github.com/rocket-pool/smartnode/rocketpool/task"
	wtutils "github.com/rocket-pool/smartnode/rocketpool/watchtower/utils"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

const testTrustedNodeDAOABI = `[
	{"type":"function","name":"getMemberCount","inputs":[],"outputs":[{"type":"uint256"}],"stateMutability":"view"},
	{"type":"function","name":"getMemberAt","inputs":[{"name":"index","type":"uint256"}],"outputs":[{"type":"address"}],"stateMutability":"view"}
]`

type l2TestWallet struct {
	wallet.Wallet
	opts *bind.TransactOpts
}

func (w l2TestWallet) GetNodeAccountTransactor() (*bind.TransactOpts, error) {
	opts := *w.opts
	return &opts, nil
}

type l2TestClient struct {
	rocketpool.ExecutionClient
	storageAddr       common.Address
	trustedDAOAddr    common.Address
	messengerAddr     common.Address
	scrollEstAddr     common.Address
	storageABI        abi.ABI
	trustedDAOABI     abi.ABI
	encodedTrustedABI string
	messengerABI      abi.ABI
	scrollEstABI      abi.ABI

	rateStale      bool
	members        []common.Address
	blockNumber    uint64
	baseFee        *big.Int
	scrollFee      *big.Int
	estimateGas    uint64
	calls          atomic.Int64
	scrollEstCalls atomic.Int64
	estimatedMsg   *ethereum.CallMsg
	sentTxs        []*types.Transaction
}

func (c *l2TestClient) CallContract(_ context.Context, msg ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	c.calls.Add(1)
	switch *msg.To {
	case c.storageAddr:
		method, err := c.storageABI.MethodById(msg.Data)
		if err != nil {
			return nil, err
		}
		switch method.Name {
		case "getAddress":
			return method.Outputs.Pack(c.trustedDAOAddr)
		case "getString":
			return method.Outputs.Pack(c.encodedTrustedABI)
		default:
			return nil, fmt.Errorf("unexpected storage call %s", method.Name)
		}
	case c.trustedDAOAddr:
		method, err := c.trustedDAOABI.MethodById(msg.Data)
		if err != nil {
			return nil, err
		}
		switch method.Name {
		case "getMemberCount":
			return method.Outputs.Pack(big.NewInt(int64(len(c.members))))
		case "getMemberAt":
			args, err := method.Inputs.Unpack(msg.Data[4:])
			if err != nil {
				return nil, err
			}
			idx := args[0].(*big.Int).Uint64()
			return method.Outputs.Pack(c.members[idx])
		default:
			return nil, fmt.Errorf("unexpected trusted DAO call %s", method.Name)
		}
	case c.messengerAddr:
		method, err := c.messengerABI.MethodById(msg.Data)
		if err != nil {
			return nil, err
		}
		if method.Name == "rateStale" {
			return method.Outputs.Pack(c.rateStale)
		}
		return nil, fmt.Errorf("unexpected messenger call %s", method.Name)
	case c.scrollEstAddr:
		c.scrollEstCalls.Add(1)
		method, err := c.scrollEstABI.MethodById(msg.Data)
		if err != nil {
			return nil, err
		}
		if method.Name == "estimateCrossDomainMessageFee" {
			return method.Outputs.Pack(c.scrollFee)
		}
		return nil, fmt.Errorf("unexpected scroll estimator call %s", method.Name)
	default:
		return nil, fmt.Errorf("unexpected call target %s", msg.To.Hex())
	}
}

func (c *l2TestClient) BlockNumber(context.Context) (uint64, error) {
	return c.blockNumber, nil
}

func (c *l2TestClient) HeaderByNumber(context.Context, *big.Int) (*types.Header, error) {
	return &types.Header{Number: big.NewInt(int64(c.blockNumber)), BaseFee: c.baseFee}, nil
}

func (c *l2TestClient) EstimateGas(_ context.Context, msg ethereum.CallMsg) (uint64, error) {
	cp := msg
	c.estimatedMsg = &cp
	return c.estimateGas, nil
}

func (c *l2TestClient) PendingNonceAt(context.Context, common.Address) (uint64, error) {
	return 1, nil
}

func (c *l2TestClient) SendTransaction(_ context.Context, tx *types.Transaction) error {
	c.sentTxs = append(c.sentTxs, tx)
	return nil
}

func (c *l2TestClient) TransactionByHash(_ context.Context, hash common.Hash) (*types.Transaction, bool, error) {
	for _, tx := range c.sentTxs {
		if tx.Hash() == hash {
			return tx, false, nil
		}
	}
	return nil, false, ethereum.NotFound
}

func (c *l2TestClient) TransactionReceipt(_ context.Context, hash common.Hash) (*types.Receipt, error) {
	return &types.Receipt{TxHash: hash, Status: types.ReceiptStatusSuccessful}, nil
}

func newL2TestTask(t *testing.T, messengerABI string, client *l2TestClient) (*Task, *config.RocketPoolConfig) {
	t.Helper()
	cfg, err := config.NewRocketPoolConfig(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Smartnode.WatchtowerMaxFeeOverride.Value = decimal.Zero
	cfg.Smartnode.WatchtowerPrioFeeOverride.Value = decimal.Zero

	storageABI, err := abi.JSON(strings.NewReader(contracts.RocketStorageABI))
	if err != nil {
		t.Fatal(err)
	}
	trustedABI, err := abi.JSON(strings.NewReader(testTrustedNodeDAOABI))
	if err != nil {
		t.Fatal(err)
	}
	encodedTrusted, err := rocketpool.EncodeAbiStr(testTrustedNodeDAOABI)
	if err != nil {
		t.Fatal(err)
	}
	parsedMessenger, err := abi.JSON(strings.NewReader(messengerABI))
	if err != nil {
		t.Fatal(err)
	}
	parsedScrollEst, err := abi.JSON(strings.NewReader(ScrollFeeEstimatorAbi))
	if err != nil {
		t.Fatal(err)
	}

	client.storageAddr = common.Address{1}
	client.trustedDAOAddr = common.Address{2}
	client.messengerAddr = common.Address{3}
	client.scrollEstAddr = common.Address{4}
	client.storageABI = storageABI
	client.trustedDAOABI = trustedABI
	client.encodedTrustedABI = encodedTrusted
	client.messengerABI = parsedMessenger
	client.scrollEstABI = parsedScrollEst
	if client.estimateGas == 0 {
		client.estimateGas = 100_000
	}

	rp, err := rocketpool.NewRocketPool(client, client.storageAddr)
	if err != nil {
		t.Fatal(err)
	}

	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	opts, err := bind.NewKeyedTransactorWithChainID(key, big.NewInt(1))
	if err != nil {
		t.Fatal(err)
	}

	nodeAddr := opts.From
	if len(client.members) == 0 {
		client.members = []common.Address{nodeAddr}
	}

	task := &Task{
		Services: rptask.Services{
			Cfg:         cfg,
			Wallet:      l2TestWallet{opts: opts},
			NodeAddress: nodeAddr,
			RP:          rp,
			Gas:         wtutils.WatchtowerGas{Cfg: cfg},
		},
	}
	return task, cfg
}

func TestSubmitL2Price(t *testing.T) {
	t.Run("skips when messenger address is empty", func(t *testing.T) {
		client := &l2TestClient{rateStale: true}
		task, _ := newL2TestTask(t, OptimismMessengerAbi, client)
		if err := task.submitL2Price(l2Messenger{name: "Optimism", address: "", abi: OptimismMessengerAbi}); err != nil {
			t.Fatal(err)
		}
		if client.calls.Load() != 0 || len(client.sentTxs) != 0 {
			t.Fatalf("expected no RPC calls or txs, got calls=%d txs=%d", client.calls.Load(), len(client.sentTxs))
		}
	})

	t.Run("skips when rate is not stale", func(t *testing.T) {
		client := &l2TestClient{rateStale: false}
		task, _ := newL2TestTask(t, OptimismMessengerAbi, client)
		m := l2Messenger{name: "Optimism", address: client.messengerAddr.Hex(), abi: OptimismMessengerAbi}
		if err := task.submitL2Price(m); err != nil {
			t.Fatal(err)
		}
		if len(client.sentTxs) != 0 {
			t.Fatalf("sent %d txs when rate was fresh, want 0", len(client.sentTxs))
		}
	})

	t.Run("skips when it is another member's turn", func(t *testing.T) {
		other := common.Address{0xaa}
		client := &l2TestClient{rateStale: true, blockNumber: 0}
		task, _ := newL2TestTask(t, OptimismMessengerAbi, client)
		// Put our node at index 1 or 0 opposite of getIndexToSubmit(0, 2)
		if getIndexToSubmit(0, 2) == 0 {
			client.members = []common.Address{other, task.NodeAddress}
		} else {
			client.members = []common.Address{task.NodeAddress, other}
		}
		m := l2Messenger{name: "Optimism", address: client.messengerAddr.Hex(), abi: OptimismMessengerAbi}
		if err := task.submitL2Price(m); err != nil {
			t.Fatal(err)
		}
		if len(client.sentTxs) != 0 {
			t.Fatalf("sent %d txs when not our turn, want 0", len(client.sentTxs))
		}
	})

	t.Run("submits simple messenger rate on our turn", func(t *testing.T) {
		client := &l2TestClient{rateStale: true, blockNumber: 500}
		task, _ := newL2TestTask(t, OptimismMessengerAbi, client)
		m := l2Messenger{name: "Optimism", address: client.messengerAddr.Hex(), abi: OptimismMessengerAbi}
		if err := task.submitL2Price(m); err != nil {
			t.Fatal(err)
		}
		if len(client.sentTxs) != 1 {
			t.Fatalf("sent %d txs, want 1", len(client.sentTxs))
		}
		wantData, err := client.messengerABI.Pack("submitRate")
		if err != nil {
			t.Fatal(err)
		}
		tx := client.sentTxs[0]
		if !bytes.Equal(tx.Data(), wantData) {
			t.Fatalf("tx data = %x, want %x", tx.Data(), wantData)
		}
		if tx.Value().Sign() != 0 {
			t.Fatalf("tx value = %s, want 0", tx.Value())
		}
		if client.estimatedMsg == nil || client.estimatedMsg.Value != nil {
			t.Fatalf("estimated msg = %+v, want nil Value", client.estimatedMsg)
		}
	})

	t.Run("submits payable Scroll rate with fee estimator value on both estimate and send", func(t *testing.T) {
		wantFee := big.NewInt(42_000_000_000_000)
		client := &l2TestClient{rateStale: true, blockNumber: 500, scrollFee: wantFee}
		task, cfg := newL2TestTask(t, ScrollMessengerAbi, client)
		cfg.GetNetworkInfo().Addresses.ScrollFeeEstimator = client.scrollEstAddr.Hex()

		m := l2Messenger{
			name:       "Scroll",
			address:    client.messengerAddr.Hex(),
			abi:        ScrollMessengerAbi,
			submitArgs: (*Task).scrollSubmitArgs,
		}
		if err := task.submitL2Price(m); err != nil {
			t.Fatal(err)
		}
		if client.scrollEstCalls.Load() != 1 {
			t.Fatalf("scroll fee estimator calls = %d, want 1", client.scrollEstCalls.Load())
		}
		if client.estimatedMsg == nil || client.estimatedMsg.Value == nil || client.estimatedMsg.Value.Cmp(wantFee) != 0 {
			t.Fatalf("estimate value = %v, want %s", client.estimatedMsg, wantFee)
		}
		if len(client.sentTxs) != 1 {
			t.Fatalf("sent %d txs, want 1", len(client.sentTxs))
		}
		tx := client.sentTxs[0]
		if tx.Value().Cmp(wantFee) != 0 {
			t.Fatalf("tx value = %s, want %s", tx.Value(), wantFee)
		}
		wantData, err := client.messengerABI.Pack("submitRate", big.NewInt(90000))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(tx.Data(), wantData) {
			t.Fatalf("tx data = %x, want %x", tx.Data(), wantData)
		}
	})
}

func TestZkSyncEraSubmitArgs(t *testing.T) {
	t.Run("uses fair L2 gas price floor when watchtower max fee is low", func(t *testing.T) {
		client := &l2TestClient{}
		task, _ := newL2TestTask(t, zkSyncEraMessengerAbi, client)

		value, args, err := task.zkSyncEraSubmitArgs()
		if err != nil {
			t.Fatal(err)
		}
		// Default watchtower max fee = 20 gwei -> ceil(17 * 20e9 / 800) = 425e6 < 500e6 floor
		wantValue := new(big.Int).Mul(big.NewInt(750000), big.NewInt(500_000_000))
		if value.Cmp(wantValue) != 0 {
			t.Fatalf("value = %s, want %s", value, wantValue)
		}
		if len(args) != 2 || args[0].(*big.Int).Cmp(big.NewInt(750000)) != 0 || args[1].(*big.Int).Cmp(big.NewInt(800)) != 0 {
			t.Fatalf("args = %v, want [750000 800]", args)
		}
	})

	t.Run("scales above floor when watchtower max fee is high", func(t *testing.T) {
		client := &l2TestClient{}
		task, cfg := newL2TestTask(t, zkSyncEraMessengerAbi, client)
		cfg.Smartnode.WatchtowerMaxFeeOverride.Value = decimal.NewFromInt(100) // 100 gwei

		value, _, err := task.zkSyncEraSubmitArgs()
		if err != nil {
			t.Fatal(err)
		}
		// ceil(17 * 100e9 / 800) = 2_125_000_000 > 500_000_000
		wantValue := new(big.Int).Mul(big.NewInt(750000), big.NewInt(2_125_000_000))
		if value.Cmp(wantValue) != 0 {
			t.Fatalf("value = %s, want %s", value, wantValue)
		}
	})
}

func TestArbitrumSubmitArgs(t *testing.T) {
	// BaseFee = 10 gwei -> GetHeadlessMaxFeeWeiWithLatestBlock returns 12 gwei (baseFee + 20%)
	client := &l2TestClient{baseFee: big.NewInt(10_000_000_000)}
	task, _ := newL2TestTask(t, ArbitrumMessengerAbi, client)

	value, args, err := task.arbitrumSubmitArgs()
	if err != nil {
		t.Fatal(err)
	}
	suggestedMaxFee := big.NewInt(12_000_000_000)
	// maxSubmissionCost = (1400 + 6*36) * 12e9 * 4 = 1616 * 12e9 * 4
	wantMaxSub := new(big.Int).Mul(big.NewInt(1616*4), suggestedMaxFee)
	wantL2Fee := new(big.Int).Mul(big.NewInt(40000), big.NewInt(100_000_000))
	wantValue := new(big.Int).Add(wantMaxSub, wantL2Fee)

	if value.Cmp(wantValue) != 0 {
		t.Fatalf("value = %s, want %s", value, wantValue)
	}
	if len(args) != 3 ||
		args[0].(*big.Int).Cmp(wantMaxSub) != 0 ||
		args[1].(*big.Int).Cmp(big.NewInt(40000)) != 0 ||
		args[2].(*big.Int).Cmp(big.NewInt(100_000_000)) != 0 {
		t.Fatalf("args = %v, want [%s 40000 100000000]", args, wantMaxSub)
	}
}

func TestGetIndexToSubmit_CountEdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		blockNumber uint64
		count       uint64
		expected    uint64
	}{
		{
			name:        "zero members returns zero",
			blockNumber: 0,
			count:       0,
			expected:    0,
		},
		{
			name:        "one member always returns zero",
			blockNumber: 123456789,
			count:       1,
			expected:    0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := getIndexToSubmit(test.blockNumber, test.count)
			if actual != test.expected {
				t.Fatalf("wrong index: got %d, want %d", actual, test.expected)
			}
		})
	}
}

func TestGetIndexToSubmit_Count10_PerEpochPermutationAndFairness(t *testing.T) {
	const (
		count  = uint64(10)
		epochs = uint64(200)
	)

	totalTurnsByMember := make([]uint64, count)
	firstTurnByMember := make([]uint64, count)

	for epoch := uint64(0); epoch < epochs; epoch++ {
		seenThisEpoch := make([]bool, count)

		for position := uint64(0); position < count; position++ {
			turn := epoch*count + position
			turnStartBlock := turn * BlocksPerTurn
			midTurnBlock := turnStartBlock + (BlocksPerTurn / 2)

			indexFromStart := getIndexToSubmit(turnStartBlock, count)
			indexFromMidTurn := getIndexToSubmit(midTurnBlock, count)

			if indexFromStart != indexFromMidTurn {
				t.Fatalf("index changed inside turn (epoch %d, position %d): start=%d mid=%d",
					epoch, position, indexFromStart, indexFromMidTurn)
			}

			if indexFromStart >= count {
				t.Fatalf("index out of range (epoch %d, position %d): got %d, count=%d",
					epoch, position, indexFromStart, count)
			}

			if seenThisEpoch[indexFromStart] {
				t.Fatalf("duplicate member in epoch %d: member %d appears more than once",
					epoch, indexFromStart)
			}
			seenThisEpoch[indexFromStart] = true
			totalTurnsByMember[indexFromStart]++

			if position == 0 {
				firstTurnByMember[indexFromStart]++
			}
		}

		for member := uint64(0); member < count; member++ {
			if !seenThisEpoch[member] {
				t.Fatalf("epoch %d is missing member %d", epoch, member)
			}
		}
	}

	// Every epoch is a full permutation, so every member appears exactly once per
	// epoch and therefore exactly `epochs` times overall.
	for member := uint64(0); member < count; member++ {
		if totalTurnsByMember[member] != epochs {
			t.Fatalf("member %d fairness mismatch: got %d turns, want %d",
				member, totalTurnsByMember[member], epochs)
		}
	}

}
