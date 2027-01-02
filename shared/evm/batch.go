package evm

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
)

const multicallABI = `[{"inputs":[{"name":"requireSuccess","type":"bool"},{"components":[{"name":"target","type":"address"},{"name":"callData","type":"bytes"}],"name":"calls","type":"tuple[]"}],"name":"tryAggregate","outputs":[{"components":[{"name":"success","type":"bool"},{"name":"returnData","type":"bytes"}],"name":"returnData","type":"tuple[]"}],"stateMutability":"nonpayable","type":"function"}]`

var parsedMulticallABI = sync.OnceValues(func() (abi.ABI, error) {
	return abi.JSON(strings.NewReader(multicallABI))
})

type multicallRequest struct {
	Target   common.Address
	CallData []byte
}

type multicallResult struct {
	Success    bool
	ReturnData []byte
}

type batchedCall struct {
	method string
	store  func([]byte) error
	// Called instead of store if the call reverts. If nil, reverting is an error.
	reverted func()
}

// Batch collects calls and executes them in a single eth_call through the multicall contract.
// Every call in a batch must succeed, except for those added with AddOr. A Batch is not safe for concurrent use.
type Batch struct {
	client   bind.ContractCaller
	address  common.Address
	requests []multicallRequest
	calls    []batchedCall
	errs     []error
}

// NewBatch creates an empty batch that will execute through the multicall contract at the given address
func NewBatch(client bind.ContractCaller, multicallAddress common.Address) *Batch {
	return &Batch{client: client, address: multicallAddress}
}

// Add queues a call, whose result is stored in dst when the batch is executed.
// Encoding errors and missing contracts are reported by Execute.
func Add[T any](b *Batch, dst *T, call Call[T]) {
	add(b, dst, call, nil)
}

// AddOr is like Add, but allows the call to revert, in which case fallback is stored in dst. The contract must still exist.
func AddOr[T any](b *Batch, dst *T, fallback T, call Call[T]) {
	add(b, dst, call, func() { *dst = fallback })
}

func add[T any](b *Batch, dst *T, call Call[T], reverted func()) {
	if err := checkCall(call.to, call.method, call.calldata); err != nil {
		b.errs = append(b.errs, err)
		return
	}
	b.requests = append(b.requests, multicallRequest{Target: call.to, CallData: call.calldata.data})
	b.calls = append(b.calls, batchedCall{
		method: call.method,
		store: func(data []byte) error {
			value, err := call.decode(data)
			if err != nil {
				return err
			}
			*dst = value
			return nil
		},
		reverted: reverted,
	})
}

// Execute runs all of the queued calls against the same block, then empties the batch.
// If it returns an error, destinations may have been partially populated.
func (b *Batch) Execute(ctx context.Context, opts *bind.CallOpts) error {
	requests, calls, errs := b.requests, b.calls, b.errs
	b.requests, b.calls, b.errs = nil, nil, nil

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	if len(calls) == 0 {
		return nil
	}
	if opts == nil {
		opts = &bind.CallOpts{}
	}

	mc, err := parsedMulticallABI()
	if err != nil {
		return fmt.Errorf("error parsing multicall ABI: %w", err)
	}
	requireSuccess := !slices.ContainsFunc(calls, func(call batchedCall) bool { return call.reverted != nil })
	input, err := mc.Pack("tryAggregate", requireSuccess, requests)
	if err != nil {
		return fmt.Errorf("error encoding multicall: %w", err)
	}
	output, err := b.client.CallContract(ctx, ethereum.CallMsg{From: opts.From, To: &b.address, Data: input}, opts.BlockNumber)
	if err != nil {
		return fmt.Errorf("error executing multicall: %w", err)
	}

	var results []multicallResult
	if err := mc.UnpackIntoInterface(&results, "tryAggregate", output); err != nil {
		return fmt.Errorf("error decoding multicall: %w", err)
	}
	if len(results) != len(calls) {
		return fmt.Errorf("multicall returned %d results for %d calls", len(results), len(calls))
	}
	for i, call := range calls {
		if !results[i].Success {
			if call.reverted != nil {
				call.reverted()
				continue
			}
			return fmt.Errorf("error calling %s: call reverted", call.method)
		}
		if err := call.store(results[i].ReturnData); err != nil {
			return fmt.Errorf("error decoding %s: %w", call.method, err)
		}
	}
	return nil
}
