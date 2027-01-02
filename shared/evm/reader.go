package evm

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"golang.org/x/sync/errgroup"
)

// The number of batches that a Reader runs at the same time
const maxConcurrentBatches = 10

// Reader runs batches of calls through a multicall contract, all with the same options.
// Set a block number in Opts to get a consistent view across batches.
type Reader struct {
	Client    bind.ContractCaller
	Multicall common.Address
	Opts      *bind.CallOpts
}

// Populatable is implemented by pointers to structs with evm tags, through the AddCalls method that evmgen generates.
// C holds the addresses of the contracts that are being read.
type Populatable[T any, C any] interface {
	*T
	AddCalls(batch *Batch, contracts C)
}

// Each calls add for every index below count, then executes the calls it queued in batches of batchSize items.
// add must be safe to call concurrently for different indices.
func (r Reader) Each(ctx context.Context, count int, batchSize int, add func(batch *Batch, index int)) error {
	var wg errgroup.Group
	wg.SetLimit(maxConcurrentBatches)
	for start := 0; start < count; start += batchSize {
		end := min(start+batchSize, count)
		wg.Go(func() error {
			batch := NewBatch(r.Client, r.Multicall)
			for i := start; i < end; i++ {
				add(batch, i)
			}
			return batch.Execute(ctx, r.Opts)
		})
	}
	return wg.Wait()
}

// Populate reads the tagged fields of a struct. Its inputs, the untagged fields that tags refer to, must be set.
func Populate[T any, C any, P Populatable[T, C]](ctx context.Context, r Reader, contracts C, item P) error {
	batch := NewBatch(r.Client, r.Multicall)
	item.AddCalls(batch, contracts)
	return batch.Execute(ctx, r.Opts)
}

// PopulateAll is like Populate, for a slice of structs
func PopulateAll[T any, C any, P Populatable[T, C]](ctx context.Context, r Reader, contracts C, items []T, batchSize int) error {
	return r.Each(ctx, len(items), batchSize, func(batch *Batch, i int) {
		P(&items[i]).AddCalls(batch, contracts)
	})
}

// ReadList reads a list that is exposed through a call for its length, and one for the item at an index
func ReadList[T any](ctx context.Context, r Reader, getCount Call[*big.Int], getAt func(index *big.Int) Call[T], batchSize int) ([]T, error) {
	rawCount, err := Read(r.Client, getCount, r.Opts)
	if err != nil {
		return nil, err
	}
	count, err := ToUint[uint32](rawCount)
	if err != nil {
		return nil, err
	}
	items := make([]T, count)
	err = r.Each(ctx, len(items), batchSize, func(batch *Batch, i int) {
		Add(batch, &items[i], getAt(big.NewInt(int64(i))))
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}
