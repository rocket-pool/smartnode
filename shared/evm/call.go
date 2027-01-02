// Package evm is the runtime for the typed contract bindings in bindingsgen.
//
// Generated bindings build Call and Tx values, which are pure descriptions of a contract
// interaction. Nothing touches the network until one is passed to Read, a Batch, EstimateGas or Send.
package evm

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/shared/units"
)

// Calldata is the result of ABI-encoding a method call.
// Encoding errors are carried along and reported when the call is executed.
type Calldata struct {
	data []byte
	err  error
}

// Pack captures the results of a generated TryPack function
func Pack(data []byte, err error) Calldata {
	return Calldata{data: data, err: err}
}

// ErrNotDeployed is returned when a call or transaction is executed, and its contract has no address
var ErrNotDeployed = errors.New("the contract isn't deployed")

// checkCall returns the error of a call that can't be executed
func checkCall(to common.Address, method string, calldata Calldata) error {
	if to == (common.Address{}) {
		return fmt.Errorf("can't call %s: %w", method, ErrNotDeployed)
	}
	if calldata.err != nil {
		return fmt.Errorf("error encoding %s: %w", method, calldata.err)
	}
	return nil
}

// Call describes a read-only contract call returning a T
type Call[T any] struct {
	to       common.Address
	method   string
	calldata Calldata
	decode   func([]byte) (T, error)
}

// NewCall is used by generated code to describe a read-only call
func NewCall[T any](to common.Address, method string, calldata Calldata, decode func([]byte) (T, error)) Call[T] {
	return Call[T]{to: to, method: method, calldata: calldata, decode: decode}
}

// DecodeWei adapts a generated uint256 decoder to return units.Wei
func DecodeWei(decode func([]byte) (*big.Int, error)) func([]byte) (units.Wei, error) {
	return func(data []byte) (units.Wei, error) {
		value, err := decode(data)
		if err != nil {
			return units.Wei{}, err
		}
		return units.NewWei(value), nil
	}
}

// Map returns a call whose result is passed through a conversion that can't fail
func Map[T, U any](call Call[T], convert func(T) U) Call[U] {
	return Call[U]{
		to:       call.to,
		method:   call.method,
		calldata: call.calldata,
		decode: func(data []byte) (U, error) {
			value, err := call.decode(data)
			if err != nil {
				var zero U
				return zero, err
			}
			return convert(value), nil
		},
	}
}

// Read executes a single call
func Read[T any](client bind.ContractCaller, call Call[T], opts *bind.CallOpts) (T, error) {
	var zero T
	if err := checkCall(call.to, call.method, call.calldata); err != nil {
		return zero, err
	}
	contract := bind.NewBoundContract(call.to, abi.ABI{}, client, nil, nil)
	value, err := bind.Call(contract, opts, call.calldata.data, call.decode)
	if err != nil {
		return zero, fmt.Errorf("error calling %s: %w", call.method, err)
	}
	return value, nil
}
