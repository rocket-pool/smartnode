package rocketpool

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/bindingsgen/network"
	"github.com/rocket-pool/smartnode/shared/evm"
)

// The network's contracts, which are looked up again when they get old, in case there was an upgrade
type contractCache struct {
	lock      sync.Mutex
	contracts *network.Contracts
	loadedAt  time.Time
	// The result of the last lookup
	err error
}

func (c *contractCache) get(load func() (*network.Contracts, error)) (*network.Contracts, error) {
	c.lock.Lock()
	defer c.lock.Unlock()
	if c.contracts != nil && time.Since(c.loadedAt) <= CacheTTL*time.Second {
		return c.contracts, nil
	}
	contracts, err := load()
	c.err = err
	if err != nil {
		return nil, err
	}
	c.contracts, c.loadedAt = contracts, time.Now()
	return contracts, nil
}

func (c *contractCache) lastError() error {
	c.lock.Lock()
	defer c.lock.Unlock()
	return c.err
}

// Contracts returns the current contracts of the network, for use with Read, EstimateGas and Send.
// Their addresses are looked up if that hasn't been done recently. If that fails, they have no addresses,
// and using them returns the error. The contracts are shared, so they must not be modified.
func (rp *RocketPool) Contracts() *network.Contracts {
	contracts, err := rp.loadContracts()
	if err != nil {
		return &network.Contracts{}
	}
	return contracts
}

func (rp *RocketPool) loadContracts() (*network.Contracts, error) {
	return rp.networkContracts.get(func() (*network.Contracts, error) {
		if rp.MulticallAddress == (common.Address{}) {
			return nil, errors.New("error loading contracts: the network has no multicall address")
		}
		contracts, err := network.Load(context.Background(), rp.Client, rp.MulticallAddress, *rp.RocketStorageContract.Address, nil)
		if err != nil {
			return nil, fmt.Errorf("error loading contracts: %w", err)
		}
		return contracts, nil
	})
}

// If a contract has no address because looking it up failed, returns why
func (rp *RocketPool) explain(err error) error {
	if errors.Is(err, evm.ErrNotDeployed) {
		if loadErr := rp.networkContracts.lastError(); loadErr != nil {
			return loadErr
		}
	}
	return err
}

// Read executes a single call
func (rp *RocketPool) Read[T any](call evm.Call[T], opts *bind.CallOpts) (T, error) {
	value, err := evm.Read(rp.Client, call, opts)
	return value, rp.explain(err)
}

// Populate reads the tagged fields of a struct with one multicall
func (rp *RocketPool) Populate[T any, P evm.Populatable[T, *network.Contracts]](item P, opts *bind.CallOpts) error {
	contracts, err := rp.loadContracts()
	if err != nil {
		return err
	}
	reader := evm.Reader{Client: rp.Client, Multicall: rp.MulticallAddress, Opts: opts}
	return evm.Populate(context.Background(), reader, contracts, item)
}

// EstimateGas estimates the gas limit of a transaction
func (rp *RocketPool) EstimateGas(tx evm.Tx, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	limits, err := evm.EstimateGas(rp.Client, tx, opts)
	return limits, rp.explain(err)
}

// Send signs and submits a transaction. If opts.GasLimit is 0, the safe estimate is used.
func (rp *RocketPool) Send(tx evm.Tx, opts *bind.TransactOpts) (*types.Transaction, error) {
	sent, err := evm.Send(rp.Client, tx, opts)
	return sent, rp.explain(err)
}
