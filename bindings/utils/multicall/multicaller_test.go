package multicall

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/shared/units"
)

const echoABI = `[{"type":"function","name":"echo","stateMutability":"view",
	"inputs":[{"name":"value","type":"uint256"}],
	"outputs":[{"name":"","type":"uint256"}]}]`

// multicallClient plays the Multicall2 contract: it decodes tryAggregate,
// answers each inner echo(uint256) call with its argument, and encodes the reply.
type multicallClient struct {
	rocketpool.ExecutionClient
	mcABI   abi.ABI
	echoABI abi.ABI
}

func (c *multicallClient) CallContract(_ context.Context, call ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	method, err := c.mcABI.MethodById(call.Data)
	if err != nil {
		return nil, err
	}
	args, err := method.Inputs.Unpack(call.Data[4:])
	if err != nil {
		return nil, err
	}
	var calls []MultiCall
	if err := method.Inputs.Copy(&struct {
		RequireSuccess bool
		Calls          *[]MultiCall
	}{Calls: &calls}, args); err != nil {
		return nil, err
	}
	type result struct {
		Success    bool
		ReturnData []byte
	}
	results := make([]result, 0, len(calls))
	for _, inner := range calls {
		echo, err := c.echoABI.MethodById(inner.CallData)
		if err != nil {
			return nil, err
		}
		in, err := echo.Inputs.Unpack(inner.CallData[4:])
		if err != nil {
			return nil, err
		}
		ret, err := echo.Outputs.Pack(in[0])
		if err != nil {
			return nil, err
		}
		results = append(results, result{Success: true, ReturnData: ret})
	}
	return method.Outputs.Pack(results)
}

func TestFlexibleCallWeiRoundTrip(t *testing.T) {
	echoParsed, err := abi.JSON(strings.NewReader(echoABI))
	if err != nil {
		t.Fatal(err)
	}
	mcParsed, err := abi.JSON(strings.NewReader(MulticallABI))
	if err != nil {
		t.Fatal(err)
	}
	client := &multicallClient{mcABI: mcParsed, echoABI: echoParsed}
	addr := common.HexToAddress("0x01")
	contract := &rocketpool.Contract{
		Contract: bind.NewBoundContract(addr, echoParsed, client, client, client),
		Address:  &addr,
		ABI:      &echoParsed,
		Client:   client,
	}
	mc, err := NewMultiCaller(client, common.HexToAddress("0x02"))
	if err != nil {
		t.Fatal(err)
	}

	big1, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	wants := []*big.Int{big1, big.NewInt(0)}
	// Start from non-zero values so a skipped write can't pass for zero
	outs := []units.Wei{units.WeiFromUint64(7), units.WeiFromUint64(7)}
	for i, want := range wants {
		if err := mc.AddCall(contract, &outs[i], "echo", units.NewWei(want)); err != nil {
			t.Fatal(err)
		}
	}

	results, err := mc.FlexibleCall(true, &bind.CallOpts{})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range wants {
		if !results[i].Success {
			t.Fatalf("call %d failed", i)
		}
		if outs[i].BigInt().Cmp(want) != 0 {
			t.Fatalf("call %d: got %s, want %s", i, outs[i], want)
		}
	}
}
