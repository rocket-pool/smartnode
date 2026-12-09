package rocketpool

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/rocket-pool/smartnode/shared/units"
)

const echoABI = `[{"type":"function","name":"echo","stateMutability":"view",
	"inputs":[{"name":"value","type":"uint256"}],
	"outputs":[{"name":"","type":"uint256"}]}]`

// echoClient answers echo(uint256) by returning its argument, and records what
// it was sent so the test can check the encoded input independently.
type echoClient struct {
	ExecutionClient
	abi  abi.ABI
	seen []*big.Int
}

func (c *echoClient) CallContract(_ context.Context, call ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	method, err := c.abi.MethodById(call.Data)
	if err != nil {
		return nil, err
	}
	args, err := method.Inputs.Unpack(call.Data[4:])
	if err != nil {
		return nil, err
	}
	c.seen = append(c.seen, args[0].(*big.Int))
	return method.Outputs.Pack(args[0])
}

func newEchoContract(t *testing.T) (*Contract, *echoClient) {
	t.Helper()
	parsed, err := abi.JSON(strings.NewReader(echoABI))
	if err != nil {
		t.Fatal(err)
	}
	client := &echoClient{abi: parsed}
	addr := common.HexToAddress("0x01")
	return &Contract{
		Contract: bind.NewBoundContract(addr, parsed, client, client, client),
		Address:  &addr,
		ABI:      &parsed,
		Client:   client,
	}, client
}

func TestContractCallWeiRoundTrip(t *testing.T) {
	big1, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	for _, want := range []*big.Int{big1, big.NewInt(0)} {
		contract, client := newEchoContract(t)

		// Start from a non-zero value so a skipped write can't pass for zero
		out := units.WeiFromUint64(7)
		if err := contract.Call(nil, &out, "echo", units.NewWei(want)); err != nil {
			t.Fatalf("%s: %v", want, err)
		}
		if len(client.seen) != 1 || client.seen[0].Cmp(want) != 0 {
			t.Fatalf("%s: contract was sent %v", want, client.seen)
		}
		if out.BigInt().Cmp(want) != 0 {
			t.Fatalf("got %s, want %s", out, want)
		}
	}
}

func TestContractCallRejectsNonPointerWei(t *testing.T) {
	contract, _ := newEchoContract(t)
	var out units.Wei
	if err := contract.Call(nil, out, "echo", units.WeiFromUint64(1)); err == nil {
		t.Fatal("expected an error for a non-pointer units.Wei result")
	}
}
