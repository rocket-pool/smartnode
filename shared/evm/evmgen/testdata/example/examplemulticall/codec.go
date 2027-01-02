// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package examplemulticall

import (
	"bytes"
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = bytes.Equal
	_ = errors.New
	_ = big.NewInt
	_ = common.Big1
	_ = types.BloomLookup
	_ = abi.ConvertType
)

// ExampleMulticallCall is an auto generated low-level Go binding around an user-defined struct.
type ExampleMulticallCall struct {
	Target   common.Address
	CallData []byte
}

// ExampleMulticallResult is an auto generated low-level Go binding around an user-defined struct.
type ExampleMulticallResult struct {
	Success    bool
	ReturnData []byte
}

// ExampleMulticallMetaData contains all meta data concerning the ExampleMulticall contract.
var ExampleMulticallMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"requireSuccess\",\"type\":\"bool\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"callData\",\"type\":\"bytes\"}],\"internalType\":\"structExampleMulticall.Call[]\",\"name\":\"calls\",\"type\":\"tuple[]\"}],\"name\":\"tryAggregate\",\"outputs\":[{\"components\":[{\"internalType\":\"bool\",\"name\":\"success\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"returnData\",\"type\":\"bytes\"}],\"internalType\":\"structExampleMulticall.Result[]\",\"name\":\"returnData\",\"type\":\"tuple[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "ExampleMulticall",
}

// ExampleMulticall is an auto generated Go binding around an Ethereum contract.
type ExampleMulticall struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *ExampleMulticall) GetABI() abi.ABI {
	return c.abi
}

// NewExampleMulticall creates a new instance of ExampleMulticall.
func NewExampleMulticall() *ExampleMulticall {
	parsed, err := ExampleMulticallMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ExampleMulticall{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ExampleMulticall) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackTryAggregate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbce38bd7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function tryAggregate(bool requireSuccess, (address,bytes)[] calls) returns((bool,bytes)[] returnData)
func (exampleMulticall *ExampleMulticall) PackTryAggregate(requireSuccess bool, calls []ExampleMulticallCall) []byte {
	enc, err := exampleMulticall.abi.Pack("tryAggregate", requireSuccess, calls)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTryAggregate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbce38bd7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function tryAggregate(bool requireSuccess, (address,bytes)[] calls) returns((bool,bytes)[] returnData)
func (exampleMulticall *ExampleMulticall) TryPackTryAggregate(requireSuccess bool, calls []ExampleMulticallCall) ([]byte, error) {
	return exampleMulticall.abi.Pack("tryAggregate", requireSuccess, calls)
}

// UnpackTryAggregate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xbce38bd7.
//
// Solidity: function tryAggregate(bool requireSuccess, (address,bytes)[] calls) returns((bool,bytes)[] returnData)
func (exampleMulticall *ExampleMulticall) UnpackTryAggregate(data []byte) ([]ExampleMulticallResult, error) {
	out, err := exampleMulticall.abi.Unpack("tryAggregate", data)
	if err != nil {
		return *new([]ExampleMulticallResult), err
	}
	out0 := *abi.ConvertType(out[0], new([]ExampleMulticallResult)).(*[]ExampleMulticallResult)
	return out0, nil
}
