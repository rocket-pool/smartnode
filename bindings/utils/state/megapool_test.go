package state

import (
	"bytes"
	"context"
	"errors"
	"math"
	"math/big"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/rocket-pool/smartnode/bindings/contracts"
	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/utils/multicall"
)

const testMegapoolManagerABI = `[
	{
		"name": "getValidatorCount",
		"type": "function",
		"stateMutability": "view",
		"inputs": [],
		"outputs": [{"name": "", "type": "uint256"}]
	},
	{
		"name": "getValidatorInfo",
		"type": "function",
		"stateMutability": "view",
		"inputs": [{"name": "_index", "type": "uint256"}],
		"outputs": [
			{"name": "pubkey", "type": "bytes"},
			{"name": "validatorInfo", "type": "tuple", "components": [
				{"name": "lastAssignmentTime", "type": "uint32"},
				{"name": "lastRequestedValue", "type": "uint32"},
				{"name": "lastRequestedBond", "type": "uint32"},
				{"name": "depositValue", "type": "uint32"},
				{"name": "staked", "type": "bool"},
				{"name": "exited", "type": "bool"},
				{"name": "inQueue", "type": "bool"},
				{"name": "inPrestake", "type": "bool"},
				{"name": "expressUsed", "type": "bool"},
				{"name": "dissolved", "type": "bool"},
				{"name": "exiting", "type": "bool"},
				{"name": "locked", "type": "bool"},
				{"name": "exitBalance", "type": "uint64"},
				{"name": "lockedTime", "type": "uint64"}
			]},
			{"name": "megapool", "type": "address"},
			{"name": "validatorId", "type": "uint32"}
		]
	}
]`

const testMegapoolABI = `[
	{
		"name": "getValidatorInfoAndPubkey",
		"type": "function",
		"stateMutability": "view",
		"inputs": [{"name": "_validatorId", "type": "uint32"}],
		"outputs": [
			{"name": "info", "type": "tuple", "components": [
				{"name": "lastAssignmentTime", "type": "uint32"},
				{"name": "lastRequestedValue", "type": "uint32"},
				{"name": "lastRequestedBond", "type": "uint32"},
				{"name": "depositValue", "type": "uint32"},
				{"name": "staked", "type": "bool"},
				{"name": "exited", "type": "bool"},
				{"name": "inQueue", "type": "bool"},
				{"name": "inPrestake", "type": "bool"},
				{"name": "expressUsed", "type": "bool"},
				{"name": "dissolved", "type": "bool"},
				{"name": "exiting", "type": "bool"},
				{"name": "locked", "type": "bool"},
				{"name": "exitBalance", "type": "uint64"},
				{"name": "lockedTime", "type": "uint64"}
			]},
			{"name": "pubkey", "type": "bytes"}
		]
	}
]`

type mockMegapoolClient struct {
	rocketpool.ExecutionClient

	storageAddr common.Address
	managerAddr common.Address
	mcAddr      common.Address

	storageABI abi.ABI
	managerABI abi.ABI
	mpABI      abi.ABI
	mcABI      abi.ABI

	managerABIEncoded string
	validators        []megapool.MegapoolValidatorInfo
	// expiredMegapools revert when read via RocketMegapoolManager.getValidatorInfo (static call),
	// while direct getValidatorInfoAndPubkey calls succeed.
	expiredMegapools map[common.Address]bool
	// failDirectMegapools also fail direct getValidatorInfoAndPubkey calls.
	failDirectMegapools map[common.Address]bool
	// entryOverrides replaces the encoded RocketStorage entry for a global index.
	entryOverrides map[int]*big.Int

	storageGetUintCalls atomic.Int64
	directMegapoolCalls atomic.Int64
}

func newMockMegapoolClient(t *testing.T, validators []megapool.MegapoolValidatorInfo) *mockMegapoolClient {
	t.Helper()
	storageABI, err := abi.JSON(strings.NewReader(contracts.RocketStorageABI))
	if err != nil {
		t.Fatal(err)
	}
	managerABI, err := abi.JSON(strings.NewReader(testMegapoolManagerABI))
	if err != nil {
		t.Fatal(err)
	}
	mpABI, err := abi.JSON(strings.NewReader(testMegapoolABI))
	if err != nil {
		t.Fatal(err)
	}
	mcABI, err := abi.JSON(strings.NewReader(multicall.MulticallABI))
	if err != nil {
		t.Fatal(err)
	}
	encodedManagerABI, err := rocketpool.EncodeAbiStr(testMegapoolManagerABI)
	if err != nil {
		t.Fatal(err)
	}
	return &mockMegapoolClient{
		storageAddr:         common.HexToAddress("0x0000000000000000000000000000000000000001"),
		managerAddr:         common.HexToAddress("0x0000000000000000000000000000000000000002"),
		mcAddr:              common.HexToAddress("0x0000000000000000000000000000000000000003"),
		storageABI:          storageABI,
		managerABI:          managerABI,
		mpABI:               mpABI,
		mcABI:               mcABI,
		managerABIEncoded:   encodedManagerABI,
		validators:          validators,
		expiredMegapools:    map[common.Address]bool{},
		failDirectMegapools: map[common.Address]bool{},
		entryOverrides:      map[int]*big.Int{},
	}
}

func (c *mockMegapoolClient) setup(t *testing.T) (*rocketpool.RocketPool, *NetworkContracts) {
	t.Helper()
	rp, err := rocketpool.NewRocketPool(c, c.storageAddr)
	if err != nil {
		t.Fatal(err)
	}
	mc, err := multicall.NewMultiCaller(c, c.mcAddr)
	if err != nil {
		t.Fatal(err)
	}
	managerAddr := c.managerAddr
	managerContract := &rocketpool.Contract{
		Contract: bind.NewBoundContract(managerAddr, c.managerABI, c, c, c),
		Address:  &managerAddr,
		ABI:      &c.managerABI,
		Client:   c,
	}
	nc := &NetworkContracts{
		Multicaller:           mc,
		RocketMegapoolManager: managerContract,
		RocketStorage:         rp.RocketStorageContract,
		ElBlockNumber:         big.NewInt(100),
	}
	return rp, nc
}

func (c *mockMegapoolClient) CallContract(_ context.Context, call ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	if call.To == nil {
		return nil, errors.New("nil call target")
	}
	if *call.To == c.mcAddr {
		return c.handleMulticall(call.Data)
	}
	return c.dispatch(*call.To, call.Data)
}

func (c *mockMegapoolClient) handleMulticall(data []byte) ([]byte, error) {
	method, err := c.mcABI.MethodById(data)
	if err != nil {
		return nil, err
	}
	args, err := method.Inputs.Unpack(data[4:])
	if err != nil {
		return nil, err
	}
	var requireSuccess bool
	var calls []multicall.MultiCall
	if err := method.Inputs.Copy(&struct {
		RequireSuccess *bool
		Calls          *[]multicall.MultiCall
	}{RequireSuccess: &requireSuccess, Calls: &calls}, args); err != nil {
		return nil, err
	}
	type result struct {
		Success    bool
		ReturnData []byte
	}
	results := make([]result, 0, len(calls))
	for _, inner := range calls {
		ret, err := c.dispatch(inner.Target, inner.CallData)
		if err != nil {
			if requireSuccess {
				return nil, errors.New("execution reverted: Multicall2 aggregate: call failed")
			}
			results = append(results, result{Success: false})
			continue
		}
		results = append(results, result{Success: true, ReturnData: ret})
	}
	return method.Outputs.Pack(results)
}

func (c *mockMegapoolClient) dispatch(target common.Address, data []byte) ([]byte, error) {
	switch target {
	case c.storageAddr:
		return c.handleStorage(data)
	case c.managerAddr:
		return c.handleManager(data)
	default:
		return c.handleMegapool(target, data)
	}
}

func (c *mockMegapoolClient) handleStorage(data []byte) ([]byte, error) {
	method, err := c.storageABI.MethodById(data)
	if err != nil {
		return nil, err
	}
	args, err := method.Inputs.Unpack(data[4:])
	if err != nil {
		return nil, err
	}
	key := common.Hash(args[0].([32]byte))
	switch method.Name {
	case "getAddress":
		if key == crypto.Keccak256Hash([]byte("contract.address"), []byte("rocketMegapoolManager")) {
			return method.Outputs.Pack(c.managerAddr)
		}
		return method.Outputs.Pack(common.Address{})
	case "getString":
		if key == crypto.Keccak256Hash([]byte("contract.abi"), []byte("rocketMegapoolManager")) {
			return method.Outputs.Pack(c.managerABIEncoded)
		}
		return method.Outputs.Pack("")
	case "getUint":
		c.storageGetUintCalls.Add(1)
		for idx, v := range c.validators {
			if key == megapoolValidatorSetKey(idx) {
				if override, ok := c.entryOverrides[idx]; ok {
					return method.Outputs.Pack(override)
				}
				encoded := encodeMegapoolValidatorSetEntry(v.MegapoolAddress, v.ValidatorId)
				return method.Outputs.Pack(encoded)
			}
		}
		return method.Outputs.Pack(big.NewInt(0))
	default:
		return nil, errors.New("unexpected storage method: " + method.Name)
	}
}

func (c *mockMegapoolClient) handleManager(data []byte) ([]byte, error) {
	method, err := c.managerABI.MethodById(data)
	if err != nil {
		return nil, err
	}
	switch method.Name {
	case "getValidatorCount":
		return method.Outputs.Pack(big.NewInt(int64(len(c.validators))))
	case "getValidatorInfo":
		args, err := method.Inputs.Unpack(data[4:])
		if err != nil {
			return nil, err
		}
		idx := int(args[0].(*big.Int).Int64())
		if idx < 0 || idx >= len(c.validators) {
			return nil, errors.New("validator index out of bounds")
		}
		v := c.validators[idx]
		if c.expiredMegapools[v.MegapoolAddress] {
			return nil, errors.New("execution reverted")
		}
		return method.Outputs.Pack(v.Pubkey, v.ValidatorInfo, v.MegapoolAddress, v.ValidatorId)
	default:
		return nil, errors.New("unexpected manager method: " + method.Name)
	}
}

func (c *mockMegapoolClient) handleMegapool(addr common.Address, data []byte) ([]byte, error) {
	c.directMegapoolCalls.Add(1)
	if c.failDirectMegapools[addr] {
		return nil, errors.New("direct megapool call failed")
	}
	method, err := c.mpABI.MethodById(data)
	if err != nil {
		return nil, err
	}
	if method.Name != "getValidatorInfoAndPubkey" {
		return nil, errors.New("unexpected megapool method: " + method.Name)
	}
	args, err := method.Inputs.Unpack(data[4:])
	if err != nil {
		return nil, err
	}
	validatorID := args[0].(uint32)
	for _, v := range c.validators {
		if v.MegapoolAddress == addr && v.ValidatorId == validatorID {
			return method.Outputs.Pack(v.ValidatorInfo, v.Pubkey)
		}
	}
	return nil, errors.New("validator not found")
}

func encodeMegapoolValidatorSetEntry(addr common.Address, validatorID uint32) *big.Int {
	encoded := new(big.Int).Lsh(new(big.Int).SetBytes(addr.Bytes()), 96)
	return encoded.Or(encoded, big.NewInt(int64(validatorID)))
}

func makeTestValidators(count int) []megapool.MegapoolValidatorInfo {
	out := make([]megapool.MegapoolValidatorInfo, count)
	for i := range count {
		// Spread across 15 megapools with multiple validators per megapool
		mpIdx := (i % 15) + 1
		mpAddr := common.BigToAddress(big.NewInt(int64(0x1000 + mpIdx)))
		pubkey := make([]byte, 48)
		pubkey[0] = byte(i >> 8)
		pubkey[1] = byte(i)
		pubkey[47] = 0xaa
		out[i] = megapool.MegapoolValidatorInfo{
			Pubkey:          pubkey,
			MegapoolAddress: mpAddr,
			ValidatorId:     uint32(i / 15),
			ValidatorInfo: megapool.ValidatorInfo{
				LastAssignmentTime: uint32(1000 + i),
				LastRequestedValue: 32000,
				LastRequestedBond:  4000,
				DepositValue:       32000,
				Staked:             i%2 == 0,
				Exited:             i%7 == 0,
				InQueue:            i%3 == 0,
				InPrestake:         i%5 == 0,
				ExpressUsed:        i%11 == 0,
				Dissolved:          i%13 == 0,
				Exiting:            i%17 == 0,
				Locked:             i%19 == 0,
				ExitBalance:        uint64(32000000000 + i),
				LockedTime:         uint64(500 + i),
			},
		}
	}
	return out
}

func TestMegapoolValidatorSetKey(t *testing.T) {
	// Matches RocketMegapoolManager.sol: keccak256(abi.encodePacked("megapool.validator.set", uint256(4)))
	if got := megapoolValidatorSetKey(4); got != common.HexToHash("0x940489ed09426b7e471541a102b1e86fb32c606af546fb7053e52a499aa4d580") {
		t.Fatalf("key(4) = %s", got.Hex())
	}
	wantZero := crypto.Keccak256Hash([]byte("megapool.validator.set"), make([]byte, 32))
	if got := megapoolValidatorSetKey(0); got != wantZero {
		t.Fatalf("key(0) = %s, want %s", got.Hex(), wantZero.Hex())
	}
}

func TestDecodeMegapoolValidatorSetEntry(t *testing.T) {
	validCases := []struct {
		name string
		addr common.Address
		id   uint32
	}{
		{name: "id zero", addr: common.HexToAddress("0x0DFB735d953453198D0Cd79546464455b40D3645"), id: 0},
		{name: "small id", addr: common.HexToAddress("0x0DFB735d953453198D0Cd79546464455b40D3645"), id: 7},
		{name: "max uint32 id and high-bit addr", addr: common.HexToAddress("0xFFfFfFffFFfffFFfFFfFFFFFffFFFffffFfFFFfF"), id: math.MaxUint32},
	}
	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			encoded := encodeMegapoolValidatorSetEntry(tc.addr, tc.id)
			gotAddr, gotID, err := decodeMegapoolValidatorSetEntry(encoded)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotAddr != tc.addr || gotID != tc.id {
				t.Fatalf("got (%s, %d), want (%s, %d)", gotAddr.Hex(), gotID, tc.addr.Hex(), tc.id)
			}
		})
	}

	overflow := new(big.Int).Lsh(big.NewInt(1), 256)
	invalidCases := []struct {
		name  string
		entry *big.Int
	}{
		{name: "nil", entry: nil},
		{name: "zero", entry: big.NewInt(0)},
		{name: "negative", entry: big.NewInt(-1)},
		{name: "exceeds uint256", entry: overflow},
		{name: "zero megapool address with non-zero id", entry: big.NewInt(42)},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := decodeMegapoolValidatorSetEntry(tc.entry); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestGetAllMegapoolValidatorsNormalPath(t *testing.T) {
	want := makeTestValidators(450)
	client := newMockMegapoolClient(t, want)
	rp, contracts := client.setup(t)

	got, err := GetAllMegapoolValidators(rp, contracts)
	if err != nil {
		t.Fatalf("GetAllMegapoolValidators: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("validators mismatch")
	}
	if client.storageGetUintCalls.Load() != 0 {
		t.Fatalf("expected 0 RocketStorage.getUint calls on normal path, got %d", client.storageGetUintCalls.Load())
	}
	if client.directMegapoolCalls.Load() != 0 {
		t.Fatalf("expected 0 direct megapool calls on normal path, got %d", client.directMegapoolCalls.Load())
	}
}

func TestGetAllMegapoolValidatorsFallbackAllBatches(t *testing.T) {
	// 450 validators = 3 concurrent batches (200, 200, 50)
	want := makeTestValidators(450)
	client := newMockMegapoolClient(t, want)
	// Expire one megapool present in every batch so all 3 batches hit the fallback concurrently
	client.expiredMegapools[want[0].MegapoolAddress] = true
	rp, contracts := client.setup(t)

	got, err := GetAllMegapoolValidators(rp, contracts)
	if err != nil {
		t.Fatalf("GetAllMegapoolValidators fallback: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fallback validators mismatch")
	}
	if client.storageGetUintCalls.Load() != int64(len(want)) {
		t.Fatalf("expected %d RocketStorage.getUint calls, got %d", len(want), client.storageGetUintCalls.Load())
	}
	if client.directMegapoolCalls.Load() != int64(len(want)) {
		t.Fatalf("expected %d direct megapool calls, got %d", len(want), client.directMegapoolCalls.Load())
	}
}

func TestGetAllMegapoolValidatorsMixedBatches(t *testing.T) {
	// 450 validators = 3 batches; put an expired megapool only in batch 1 (index 250)
	want := makeTestValidators(450)
	expiredAddr := common.HexToAddress("0x0000000000000000000000000000000000009999")
	want[250].MegapoolAddress = expiredAddr
	want[250].ValidatorId = 0

	client := newMockMegapoolClient(t, want)
	client.expiredMegapools[expiredAddr] = true
	rp, contracts := client.setup(t)

	got, err := GetAllMegapoolValidators(rp, contracts)
	if err != nil {
		t.Fatalf("GetAllMegapoolValidators mixed: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if !bytes.Equal(got[i].Pubkey, want[i].Pubkey) || got[i].ValidatorInfo != want[i].ValidatorInfo || got[i].MegapoolAddress != want[i].MegapoolAddress || got[i].ValidatorId != want[i].ValidatorId {
			t.Fatalf("validator %d mismatch: got %+v, want %+v", i, got[i], want[i])
		}
	}
	// Only batch 1 (200 entries) should have fallen back
	if client.storageGetUintCalls.Load() != int64(megapoolValidatorsBatchSize) {
		t.Fatalf("expected %d storage calls, got %d", megapoolValidatorsBatchSize, client.storageGetUintCalls.Load())
	}
	if client.directMegapoolCalls.Load() != int64(megapoolValidatorsBatchSize) {
		t.Fatalf("expected %d direct calls, got %d", megapoolValidatorsBatchSize, client.directMegapoolCalls.Load())
	}
}

func TestGetAllMegapoolValidatorsNilStorage(t *testing.T) {
	want := makeTestValidators(1)
	client := newMockMegapoolClient(t, want)
	rp, contracts := client.setup(t)
	contracts.RocketStorage = nil

	if _, err := GetAllMegapoolValidators(rp, contracts); err == nil {
		t.Fatal("expected error when contracts.RocketStorage is nil")
	}

	validators := make([]megapool.MegapoolValidatorInfo, 1)
	if err := getMegapoolValidatorsFromMegapools(rp, client.mcAddr, nil, 0, 1, validators, &bind.CallOpts{}); err == nil {
		t.Fatal("expected error when storageContract is nil")
	}
}

func TestGetAllMegapoolValidatorsFallbackErrors(t *testing.T) {
	t.Run("direct call also fails", func(t *testing.T) {
		want := makeTestValidators(5)
		client := newMockMegapoolClient(t, want)
		client.expiredMegapools[want[0].MegapoolAddress] = true
		client.failDirectMegapools[want[0].MegapoolAddress] = true
		rp, contracts := client.setup(t)

		_, err := GetAllMegapoolValidators(rp, contracts)
		if err == nil {
			t.Fatal("expected error when both manager and direct calls fail")
		}
		if !strings.Contains(err.Error(), "reading the batch from the megapools directly also failed") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("empty validator set entry", func(t *testing.T) {
		want := makeTestValidators(5)
		client := newMockMegapoolClient(t, want)
		client.expiredMegapools[want[0].MegapoolAddress] = true
		client.entryOverrides[2] = big.NewInt(0)
		rp, contracts := client.setup(t)

		_, err := GetAllMegapoolValidators(rp, contracts)
		if err == nil {
			t.Fatal("expected error for empty validator set entry")
		}
		if !strings.Contains(err.Error(), "global index 2") {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}
