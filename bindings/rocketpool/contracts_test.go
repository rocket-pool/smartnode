package rocketpool

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindingsgen/network"
	"github.com/rocket-pool/smartnode/shared/evm"
	"github.com/rocket-pool/smartnode/shared/units"
)

func TestContractCache(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var cache contractCache
		var loadErr error
		loads := 0
		load := func() (*network.Contracts, error) {
			loads++
			return &network.Contracts{}, loadErr
		}
		check := func(name string, wantLoads int, wantErr error) {
			t.Helper()
			contracts, err := cache.get(load)
			if !errors.Is(err, wantErr) || (err == nil) != (contracts != nil) {
				t.Errorf("%s: got %v, %v", name, contracts, err)
			}
			if loads != wantLoads {
				t.Errorf("%s: loaded %d times, want %d", name, loads, wantLoads)
			}
		}

		loadErr = errors.New("client isn't ready")
		check("failure", 1, loadErr)
		loadErr = nil
		check("retry after a failure", 2, nil)

		time.Sleep(CacheTTL * time.Second)
		check("still fresh", 2, nil)
		time.Sleep(time.Second)
		check("expired", 3, nil)
	})
}

func TestContractCache_Concurrent(t *testing.T) {
	var cache contractCache
	var wg sync.WaitGroup
	loads := 0
	for range 20 {
		wg.Go(func() {
			_, err := cache.get(func() (*network.Contracts, error) {
				loads++
				return &network.Contracts{}, nil
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if loads != 1 {
		t.Errorf("loaded %d times, want 1", loads)
	}
}

// Fails every call
type failingClient struct {
	ExecutionClient
	err   error
	calls int
}

func (c *failingClient) CallContract(context.Context, ethereum.CallMsg, *big.Int) ([]byte, error) {
	c.calls++
	return nil, c.err
}

type testStake struct {
	total units.Wei
}

func (s *testStake) AddCalls(batch *evm.Batch, contracts *network.Contracts) {
	evm.Add(batch, &s.total, contracts.RocketNodeStaking.GetTotalStakedRPL())
}

// Using contracts that couldn't be looked up must return the reason
func TestContracts_Errors(t *testing.T) {
	check := func(t *testing.T, rp *RocketPool, want string) {
		t.Helper()
		opts := &bind.TransactOpts{GasLimit: 100000}
		_, readErr := rp.Read(rp.Contracts().RocketNodeStaking.GetTotalStakedRPL(), nil)
		_, estimateErr := rp.EstimateGas(rp.Contracts().RocketNodeStaking.WithdrawRPL(), opts)
		_, sendErr := rp.Send(rp.Contracts().RocketNodeStaking.WithdrawRPL(), opts)
		for name, err := range map[string]error{
			"read":     readErr,
			"estimate": estimateErr,
			"send":     sendErr,
			"populate": rp.Populate(&testStake{}, nil),
		} {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s: got %v, want an error containing %q", name, err, want)
			}
		}
	}
	newRocketPool := func(t *testing.T) (*RocketPool, *failingClient) {
		t.Helper()
		client := &failingClient{err: errors.New("client isn't ready")}
		rp, err := NewRocketPool(client, common.HexToAddress("0x01"))
		if err != nil {
			t.Fatal(err)
		}
		rp.MulticallAddress = common.HexToAddress("0x02")
		if client.calls != 0 {
			t.Errorf("creating the contract manager made %d calls", client.calls)
		}
		return rp, client
	}

	t.Run("client error", func(t *testing.T) {
		rp, _ := newRocketPool(t)
		check(t, rp, "client isn't ready")
	})
	t.Run("no multicall address", func(t *testing.T) {
		rp, client := newRocketPool(t)
		rp.MulticallAddress = common.Address{}
		check(t, rp, "no multicall address")
		if client.calls != 0 {
			t.Errorf("made %d calls", client.calls)
		}
	})
	t.Run("not deployed", func(t *testing.T) {
		rp, _ := newRocketPool(t)
		rp.networkContracts.contracts, rp.networkContracts.loadedAt = &network.Contracts{}, time.Now()
		check(t, rp, "the contract isn't deployed")
	})
}
