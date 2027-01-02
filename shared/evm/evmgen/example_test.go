package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/params"

	"github.com/rocket-pool/smartnode/shared/evm"
	"github.com/rocket-pool/smartnode/shared/evm/evmgen/testdata/example/exampleitem"
	"github.com/rocket-pool/smartnode/shared/evm/evmgen/testdata/example/exampleregistry"
	"github.com/rocket-pool/smartnode/shared/evm/evmgen/testdata/example/examplevalues"
	"github.com/rocket-pool/smartnode/shared/evm/evmgen/testdata/example/network"
	"github.com/rocket-pool/smartnode/shared/evm/evmgen/testdata/example/structs"
	"github.com/rocket-pool/smartnode/shared/units"
)

const exampleItems = 5

// A chain that runs contracts in go-ethereum's EVM, with a block for every transaction
type exampleClient struct {
	bind.ContractBackend
	lock sync.Mutex
	// The state after each block
	blocks []*state.StateDB
	calls  atomic.Int64
}

func (c *exampleClient) config(block *big.Int, from common.Address, gas uint64) *runtime.Config {
	c.lock.Lock()
	defer c.lock.Unlock()
	index := len(c.blocks) - 1
	if block != nil {
		index = int(block.Int64())
	}
	return &runtime.Config{State: c.blocks[index].Copy(), Origin: from, GasLimit: gas}
}

func (c *exampleClient) commit(config *runtime.Config) {
	c.lock.Lock()
	defer c.lock.Unlock()
	config.State.Finalise(params.Rules{})
	c.blocks = append(c.blocks, config.State)
}

func (c *exampleClient) CallContract(_ context.Context, msg ethereum.CallMsg, block *big.Int) ([]byte, error) {
	c.calls.Add(1)
	output, _, err := runtime.Call(*msg.To, msg.Data, c.config(block, msg.From, 30_000_000))
	return output, err
}

func (c *exampleClient) CodeAt(_ context.Context, address common.Address, block *big.Int) ([]byte, error) {
	return c.config(block, common.Address{}, 0).State.GetCode(address), nil
}

func (c *exampleClient) EstimateGas(_ context.Context, msg ethereum.CallMsg) (uint64, error) {
	const limit = 30_000_000
	_, left, err := runtime.Call(*msg.To, msg.Data, c.config(nil, msg.From, limit))
	return limit - left, err
}

func (c *exampleClient) SendTransaction(_ context.Context, tx *types.Transaction) error {
	config := c.config(nil, common.Address{}, tx.Gas())
	if _, _, err := runtime.Call(*tx.To(), tx.Data(), config); err != nil {
		return err
	}
	c.commit(config)
	return nil
}

// The example contracts, deployed to a chain
type exampleChain struct {
	client    *exampleClient
	reader    evm.Reader
	opts      *bind.TransactOpts
	contracts *network.Contracts
}

func (c *exampleChain) deploy(t *testing.T, name string) common.Address {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(exampleDir, "artifacts", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var artifact struct {
		Bytecode string `json:"bytecode"`
	}
	if err := json.Unmarshal(raw, &artifact); err != nil {
		t.Fatal(err)
	}
	config := c.client.config(nil, c.opts.From, 30_000_000)
	_, address, _, err := runtime.Create(common.FromHex(artifact.Bytecode), config)
	if err != nil {
		t.Fatal(err)
	}
	c.client.commit(config)
	return address
}

func (c *exampleChain) send(t *testing.T, tx evm.Tx) {
	t.Helper()
	if _, err := evm.Send(c.client, tx, c.opts); err != nil {
		t.Fatal(err)
	}
	if c.opts.GasLimit != 0 {
		t.Fatal("Send changed the options")
	}
}

func newExampleChain(t *testing.T) *exampleChain {
	t.Helper()
	genesis, err := state.New(types.EmptyRootHash, state.NewDatabaseForTesting())
	if err != nil {
		t.Fatal(err)
	}
	c := &exampleChain{
		client: &exampleClient{blocks: []*state.StateDB{genesis}},
		opts: &bind.TransactOpts{
			From:     common.HexToAddress("0x99"),
			Nonce:    new(big.Int),
			GasPrice: big.NewInt(1),
			Signer:   func(_ common.Address, tx *types.Transaction) (*types.Transaction, error) { return tx, nil },
		},
	}
	registry := exampleregistry.At(c.deploy(t, "ExampleRegistry"))
	c.reader = evm.Reader{Client: c.client, Multicall: c.deploy(t, "ExampleMulticall")}

	// Nothing is registered yet
	missing, err := network.Load(t.Context(), c.client, c.reader.Multicall, registry.Address, nil)
	if err != nil {
		t.Fatal(err)
	}
	if missing.ExampleValues.Address != (common.Address{}) {
		t.Errorf("got %s for a missing contract", missing.ExampleValues.Address)
	}
	_, readErr := evm.Read(c.client, missing.ExampleValues.GetItemCount(), nil)
	_, estimateErr := evm.EstimateGas(c.client, missing.ExampleValues.AddItem(), c.opts)
	_, sendErr := evm.Send(c.client, missing.ExampleValues.AddItem(), c.opts)
	withLimit := *c.opts
	withLimit.GasLimit = 100000
	_, sendWithLimitErr := evm.Send(c.client, missing.ExampleValues.AddItem(), &withLimit)
	for name, err := range map[string]error{
		"batch":               evm.Populate(t.Context(), c.reader, missing, &structs.Results{}),
		"read":                readErr,
		"estimate":            estimateErr,
		"send":                sendErr,
		"send with gas limit": sendWithLimitErr,
	} {
		if err == nil || !strings.Contains(err.Error(), "the contract isn't deployed") {
			t.Errorf("%s: got %v for a missing contract", name, err)
		}
	}

	values := c.deploy(t, "ExampleValues")
	c.send(t, registry.SetAddress(crypto.Keccak256Hash([]byte("contract.address"), []byte(examplevalues.Name)), values))
	for range exampleItems {
		c.send(t, examplevalues.At(values).AddItem())
	}

	c.contracts, err = network.Load(t.Context(), c.client, c.reader.Multicall, registry.Address, nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.contracts.ExampleValues.Address != values || c.contracts.ExampleRegistry != registry {
		t.Fatalf("unexpected contracts: %+v", c.contracts)
	}
	return c
}

func (c *exampleChain) items(t *testing.T) []common.Address {
	t.Helper()
	addresses, err := evm.ReadList(t.Context(), c.reader, c.contracts.ExampleValues.GetItemCount(), c.contracts.ExampleValues.GetItemAt, 2)
	if err != nil {
		t.Fatal(err)
	}
	return addresses
}

func TestExample(t *testing.T) {
	chain := newExampleChain(t)
	t.Run("results", func(t *testing.T) { testResults(t, chain) })
	t.Run("arguments", func(t *testing.T) { testArguments(t, chain) })
	t.Run("lists and instances", func(t *testing.T) { testItems(t, chain) })
	t.Run("reverts", func(t *testing.T) { testReverts(t, chain) })
	t.Run("values that don't fit", func(t *testing.T) { testOverflow(t, chain) })
	t.Run("pinned block", func(t *testing.T) { testPinnedBlock(t, chain) })
}

func testResults(t *testing.T, chain *exampleChain) {
	got := structs.Results{Untagged: "untouched"}
	before := chain.client.calls.Load()
	if err := evm.Populate(t.Context(), chain.reader, chain.contracts, &got); err != nil {
		t.Fatal(err)
	}
	if calls := chain.client.calls.Load() - before; calls != 1 {
		t.Errorf("used %d calls, want 1", calls)
	}
	if !got.Unexported() {
		t.Error("unexported field wasn't read")
	}

	wei := func(value int64) units.Wei { return units.NewWei(big.NewInt(value)) }
	want := map[string]any{
		"BigInt":    big.NewInt(42),
		"Wei":       wei(42),
		"Eth":       wei(42).ToEth(),
		"Uint64":    uint64(42),
		"Uint8":     uint8(42),
		"Time":      time.Unix(42, 0),
		"Duration":  42 * time.Second,
		"Signed":    big.NewInt(-5),
		"SignedWei": wei(-5),
		"AmountWei": wei(15e17),
		"AmountEth": wei(15e17).ToEth(),
		"AmountBig": big.NewInt(15e17),
		"Flag":      true,
		"Text":      "hello",
		"Data":      []byte{1, 2, 3},
		"FixedData": structs.Key{1, 2, 3},
		"NoData":    structs.Key{},
		"Hash":      common.BigToHash(big.NewInt(7)),
		"RawHash":   [32]byte(common.BigToHash(big.NewInt(7))),
		"Status":    structs.Status(2),
		"Widened":   uint64(1<<32 - 1),
		"Point":     examplevalues.ExampleValuesPoint{X: 1, Y: 2},
		"Address":   chain.contracts.ExampleValues.Address,
		"Untagged":  "untouched",
	}
	checkFields(t, got, want)
}

func testArguments(t *testing.T, chain *exampleChain) {
	got := structs.Arguments{
		InText:    "text",
		InBig:     big.NewInt(1),
		InWei:     units.WeiFromUint64(2),
		InUint64:  1<<64 - 1,
		InUint8:   4,
		InInt64:   -5,
		InFlag:    true,
		InHash:    common.HexToHash("0x06"),
		InAddress: common.HexToAddress("0x07"),
	}
	want := map[string]any{
		"LiteralText":   "with, comma",
		"LiteralNumber": uint64(7),
		"LiteralSigned": big.NewInt(-7),
		"LiteralSmall":  uint32(7),
		"LiteralFlag":   true,
		"FieldText":     got.InText,
		"FieldBig":      got.InBig,
		"FieldWei":      got.InWei,
		"FieldUint64":   got.InUint64,
		"FieldSigned":   big.NewInt(-5),
		"FieldWidened":  uint32(4),
		"FieldFlag":     true,
		"FieldHash":     got.InHash,
		"FieldAddress":  got.InAddress,
		"Multiple":      uint64(8),
		"Overload":      uint64(2),
		"KeywordArg":    uint64(4),
	}
	// Adding one to the largest uint64 has to fail
	if err := evm.Populate(t.Context(), chain.reader, chain.contracts, &got); err == nil || !strings.Contains(err.Error(), "exampleValues.add: 18446744073709551616 doesn't fit") {
		t.Errorf("got %v", err)
	}
	got.InUint64 = 7
	want["FieldUint64"] = got.InUint64
	if err := evm.Populate(t.Context(), chain.reader, chain.contracts, &got); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"InText", "InBig", "InWei", "InUint64", "InUint8", "InInt64", "InFlag", "InHash", "InAddress"} {
		want[input] = reflect.ValueOf(got).FieldByName(input).Interface()
	}
	checkFields(t, got, want)
}

// Checks that every exported field has the expected value, so new fields can't be forgotten
func checkFields(t *testing.T, got any, want map[string]any) {
	t.Helper()
	value := reflect.ValueOf(got)
	for i := range value.NumField() {
		field := value.Type().Field(i)
		if !field.IsExported() {
			continue
		}
		expected, ok := want[field.Name]
		if !ok {
			t.Errorf("the test doesn't cover %s", field.Name)
			continue
		}
		actual := value.Field(i).Interface()
		if fmt.Sprintf("%T", actual) != fmt.Sprintf("%T", expected) || fmt.Sprint(actual) != fmt.Sprint(expected) {
			t.Errorf("%s: got %T %v, want %T %v", field.Name, actual, actual, expected, expected)
		}
	}
}

func testItems(t *testing.T, chain *exampleChain) {
	before := chain.client.calls.Load()
	addresses := chain.items(t)
	if len(addresses) != exampleItems {
		t.Fatalf("got %d items", len(addresses))
	}
	// One for the length, and three batches of up to two
	if calls := chain.client.calls.Load() - before; calls != 4 {
		t.Errorf("used %d calls for the list, want 4", calls)
	}

	items := make([]structs.Item, len(addresses))
	for i, address := range addresses {
		items[i] = structs.Item{Address: address, Amount: big.NewInt(60)}
	}
	before = chain.client.calls.Load()
	if err := evm.PopulateAll(t.Context(), chain.reader, chain.contracts, items, 3); err != nil {
		t.Fatal(err)
	}
	if calls := chain.client.calls.Load() - before; calls != 2 {
		t.Errorf("used %d calls for the items, want 2", calls)
	}
	for i, item := range items {
		id := uint64(i + 1)
		if item.ID != id || item.Share.Cmp(units.WeiFromUint64(60/id)) != 0 {
			t.Errorf("item %d: %+v", id, item)
		}
	}

	// Empty lists don't need any calls
	before = chain.client.calls.Load()
	if err := evm.PopulateAll(t.Context(), chain.reader, chain.contracts, []structs.Item{}, 3); err != nil {
		t.Fatal(err)
	}
	if calls := chain.client.calls.Load() - before; calls != 0 {
		t.Errorf("used %d calls for an empty list", calls)
	}
}

func testReverts(t *testing.T, chain *exampleChain) {
	addresses := chain.items(t)
	special := []structs.Special{{Address: addresses[1]}, {Address: addresses[3]}}
	if err := evm.PopulateAll(t.Context(), chain.reader, chain.contracts, special, 10); err != nil {
		t.Fatal(err)
	}
	if special[0].Value != 2 || special[1].Value != 4 {
		t.Errorf("got %+v", special)
	}

	special = append(special, structs.Special{Address: addresses[0]})
	if err := evm.PopulateAll(t.Context(), chain.reader, chain.contracts, special, 1); err == nil || !strings.Contains(err.Error(), "reverted") {
		t.Errorf("got %v, want a revert", err)
	}

	// The same call is allowed to revert when it has a fallback
	values := make([]*big.Int, len(addresses))
	err := chain.reader.Each(t.Context(), len(addresses), 10, func(batch *evm.Batch, i int) {
		evm.AddOr(batch, &values[i], big.NewInt(-1), exampleitem.At(addresses[i]).GetSpecial())
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(values); got != "[-1 2 -1 4 -1]" {
		t.Errorf("got %s", got)
	}

	// Calls to accounts without code succeed, but return nothing
	missing := structs.Special{Address: common.HexToAddress("0x1234")}
	if err := evm.Populate(t.Context(), chain.reader, chain.contracts, &missing); err == nil || !strings.Contains(err.Error(), "error decoding exampleItem.getSpecial") {
		t.Errorf("got %v for an account without code", err)
	}
}

func testOverflow(t *testing.T, chain *exampleChain) {
	chain.send(t, chain.contracts.ExampleValues.SetNumber(big.NewInt(256)))
	defer chain.send(t, chain.contracts.ExampleValues.SetNumber(big.NewInt(42)))
	var results structs.Results
	if err := evm.Populate(t.Context(), chain.reader, chain.contracts, &results); err == nil || !strings.Contains(err.Error(), "exampleValues.getNumber: 256 doesn't fit in a uint8") {
		t.Errorf("got %v", err)
	}
}

func testPinnedBlock(t *testing.T, chain *exampleChain) {
	block := int64(len(chain.client.blocks) - 1)
	chain.send(t, chain.contracts.ExampleValues.AddItem())
	for _, test := range []struct {
		opts *bind.CallOpts
		want int
	}{{&bind.CallOpts{BlockNumber: big.NewInt(block)}, exampleItems}, {nil, exampleItems + 1}} {
		reader := chain.reader
		reader.Opts = test.opts
		addresses, err := evm.ReadList(t.Context(), reader, chain.contracts.ExampleValues.GetItemCount(), chain.contracts.ExampleValues.GetItemAt, 100)
		if err != nil {
			t.Fatal(err)
		}
		if len(addresses) != test.want {
			t.Errorf("got %d items, want %d", len(addresses), test.want)
		}
	}
}
