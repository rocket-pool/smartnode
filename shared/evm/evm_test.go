package evm_test

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"github.com/rocket-pool/smartnode/bindingsgen/rocketnodestaking"
	"github.com/rocket-pool/smartnode/shared/evm"
	"github.com/rocket-pool/smartnode/shared/units"
)

var (
	contractAddress = common.HexToAddress("0x11")
	nodeAddress     = common.HexToAddress("0x22")
	staking         = rocketnodestaking.At(contractAddress)
)

type mockClient struct {
	bind.ContractBackend
	output   []byte
	gas      uint64
	err      error
	messages []ethereum.CallMsg
}

func (c *mockClient) CallContract(_ context.Context, msg ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	c.messages = append(c.messages, msg)
	return c.output, c.err
}

func (c *mockClient) CodeAt(context.Context, common.Address, *big.Int) ([]byte, error) {
	return nil, nil
}

func (c *mockClient) EstimateGas(_ context.Context, msg ethereum.CallMsg) (uint64, error) {
	c.messages = append(c.messages, msg)
	return c.gas, c.err
}

func (c *mockClient) SendTransaction(context.Context, *types.Transaction) error {
	return c.err
}

func TestRead(t *testing.T) {
	client := &mockClient{output: common.BigToHash(big.NewInt(42)).Bytes()}
	value, err := evm.Read(client, staking.GetNodeStakedRPL(nodeAddress), nil)
	if err != nil {
		t.Fatal(err)
	}
	if value.Cmp(units.WeiFromUint64(42)) != 0 {
		t.Errorf("got %v", value)
	}
	if *client.messages[0].To != contractAddress {
		t.Errorf("called %s", client.messages[0].To)
	}
}

func TestReadNoCode(t *testing.T) {
	_, err := evm.Read(&mockClient{}, staking.GetNodeStakedRPL(nodeAddress), nil)
	if !errors.Is(err, bind.ErrNoCode) {
		t.Errorf("got %v", err)
	}
}

func TestBatchErrors(t *testing.T) {
	outputs, err := abi.JSON(strings.NewReader(`[{"name":"f","type":"function","inputs":[],"outputs":[{"type":"tuple[]","components":[{"name":"success","type":"bool"},{"name":"returnData","type":"bytes"}]}]}]`))
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		Success    bool
		ReturnData []byte
	}
	tests := map[string]struct {
		results []result
		want    string
	}{
		"reverted":     {[]result{{false, nil}}, "call reverted"},
		"empty":        {[]result{{true, nil}}, "error decoding rocketNodeStaking.getTotalStakedRPL"},
		"wrong length": {nil, "0 results for 1 calls"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			output, err := outputs.Methods["f"].Outputs.Pack(test.results)
			if err != nil {
				t.Fatal(err)
			}
			var total units.Wei
			batch := evm.NewBatch(&mockClient{output: output}, common.Address{})
			evm.Add(batch, &total, staking.GetTotalStakedRPL())
			if err := batch.Execute(t.Context(), nil); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("got %v, want an error containing %q", err, test.want)
			}
			// The batch is empty now, so this must not call the client
			if err := batch.Execute(t.Context(), nil); err != nil {
				t.Errorf("empty batch: %v", err)
			}
		})
	}
}

func TestBatchMapAndAddOr(t *testing.T) {
	multicall, err := abi.JSON(strings.NewReader(`[{"name":"f","type":"function","inputs":[],"outputs":[{"type":"tuple[]","components":[{"name":"success","type":"bool"},{"name":"returnData","type":"bytes"}]}]},{"name":"tryAggregate","type":"function","inputs":[{"type":"bool"},{"type":"tuple[]","components":[{"name":"target","type":"address"},{"name":"callData","type":"bytes"}]}],"outputs":[]}]`))
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		Success    bool
		ReturnData []byte
	}
	word := common.BigToHash(big.NewInt(42)).Bytes()
	call := evm.Map(staking.GetTotalStakedRPL(), func(value units.Wei) string { return value.BigInt().String() })

	tests := map[string]struct {
		results    []result
		optional   bool
		wantSecond string
		wantErr    string
	}{
		"all required":            {[]result{{true, word}, {true, word}}, false, "42", ""},
		"optional call succeeds":  {[]result{{true, word}, {true, word}}, true, "42", ""},
		"optional call reverts":   {[]result{{true, word}, {false, nil}}, true, "fallback", ""},
		"required call reverts":   {[]result{{false, nil}, {true, word}}, true, "", "call reverted"},
		"optional call undecoded": {[]result{{true, word}, {true, nil}}, true, "", "error decoding"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			output, err := multicall.Methods["f"].Outputs.Pack(test.results)
			if err != nil {
				t.Fatal(err)
			}
			client := &mockClient{output: output}
			batch := evm.NewBatch(client, common.Address{})
			var first, second string
			evm.Add(batch, &first, call)
			if test.optional {
				evm.AddOr(batch, &second, "fallback", call)
			} else {
				evm.Add(batch, &second, call)
			}
			err = batch.Execute(t.Context(), nil)

			args, unpackErr := multicall.Methods["tryAggregate"].Inputs.Unpack(client.messages[0].Data[4:])
			if unpackErr != nil {
				t.Fatal(unpackErr)
			}
			if requireSuccess := args[0].(bool); requireSuccess == test.optional {
				t.Errorf("requireSuccess = %t", requireSuccess)
			}
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Errorf("got %v, want an error containing %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if first != "42" || second != test.wantSecond {
				t.Errorf("got %q and %q", first, second)
			}
		})
	}
}

func TestEncodingErrorIsReported(t *testing.T) {
	bad := evm.NewCall(contractAddress, "test.bad", evm.Pack(nil, errors.New("boom")), func([]byte) (bool, error) { return true, nil })
	client := &mockClient{}
	if _, err := evm.Read(client, bad, nil); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("Read: %v", err)
	}
	var out bool
	batch := evm.NewBatch(client, common.Address{})
	evm.Add(batch, &out, bad)
	if err := batch.Execute(t.Context(), nil); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("Execute: %v", err)
	}
	if len(client.messages) != 0 {
		t.Error("client should not have been called")
	}
}

func TestEstimateGas(t *testing.T) {
	opts := &bind.TransactOpts{From: nodeAddress}
	tx := staking.StakeRPL(units.WeiFromUint64(7))

	limits, err := evm.EstimateGas(&mockClient{gas: 100}, tx, opts)
	if err != nil {
		t.Fatal(err)
	}
	if limits.Estimated != 100 || limits.Safe != 150 {
		t.Errorf("got %+v", limits)
	}

	limits, err = evm.EstimateGas(&mockClient{gas: evm.MaxGasLimit}, tx, opts)
	if err != nil {
		t.Fatal(err)
	}
	if limits.Safe != evm.MaxGasLimit {
		t.Errorf("got %+v", limits)
	}

	_, err = evm.EstimateGas(&mockClient{err: errors.New("Reverted 0x6e6f7065")}, tx, opts)
	if err == nil || !strings.Contains(err.Error(), "Reverted: nope") {
		t.Errorf("got %v", err)
	}
}

// Transactions must carry the right calldata and the safe gas limit
func TestSendCalldata(t *testing.T) {
	parsed, err := rocketnodestaking.RocketNodeStakingMetaData.ParseABI()
	if err != nil {
		t.Fatal(err)
	}
	amount := units.WeiFromUint64(7)
	tests := map[string]struct {
		tx     evm.Tx
		method string
		args   []any
	}{
		"stake":            {staking.StakeRPL(amount), "stakeRPL", []any{amount.BigInt()}},
		"withdraw":         {staking.WithdrawRPL(), "withdrawRPL", nil},
		"allow own":        {staking.SetStakeRPLForAllowed(nodeAddress, true), "setStakeRPLForAllowed", []any{nodeAddress, true}},
		"allow other node": {staking.SetNodeStakeRPLForAllowed(nodeAddress, contractAddress, true), "setStakeRPLForAllowed0", []any{nodeAddress, contractAddress, true}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			opts := &bind.TransactOpts{
				From:     nodeAddress,
				Nonce:    big.NewInt(1),
				GasPrice: big.NewInt(1),
				Signer:   func(_ common.Address, tx *types.Transaction) (*types.Transaction, error) { return tx, nil },
			}
			sent, err := evm.Send(&mockClient{gas: 100}, test.tx, opts)
			if err != nil {
				t.Fatal(err)
			}
			want, err := parsed.Pack(test.method, test.args...)
			if err != nil {
				t.Fatal(err)
			}
			if common.Bytes2Hex(sent.Data()) != common.Bytes2Hex(want) {
				t.Errorf("got calldata %x, want %x", sent.Data(), want)
			}
			if *sent.To() != contractAddress || sent.Gas() != 150 {
				t.Errorf("got to %s, gas %d", sent.To(), sent.Gas())
			}
		})
	}
}
