// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package exampleitem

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

// ExampleItemMetaData contains all meta data concerning the ExampleItem contract.
var ExampleItemMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_id\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getID\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"getShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSpecial\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "ExampleItem",
}

// ExampleItem is an auto generated Go binding around an Ethereum contract.
type ExampleItem struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *ExampleItem) GetABI() abi.ABI {
	return c.abi
}

// NewExampleItem creates a new instance of ExampleItem.
func NewExampleItem() *ExampleItem {
	parsed, err := ExampleItemMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ExampleItem{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ExampleItem) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(uint256 _id) returns()
func (exampleItem *ExampleItem) PackConstructor(_id *big.Int) []byte {
	enc, err := exampleItem.abi.Pack("", _id)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetID is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xab9dbd07.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getID() view returns(uint256)
func (exampleItem *ExampleItem) PackGetID() []byte {
	enc, err := exampleItem.abi.Pack("getID")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetID is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xab9dbd07.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getID() view returns(uint256)
func (exampleItem *ExampleItem) TryPackGetID() ([]byte, error) {
	return exampleItem.abi.Pack("getID")
}

// UnpackGetID is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xab9dbd07.
//
// Solidity: function getID() view returns(uint256)
func (exampleItem *ExampleItem) UnpackGetID(data []byte) (*big.Int, error) {
	out, err := exampleItem.abi.Unpack("getID", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcfb5a5f8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getShare(uint256 _amount) view returns(uint256)
func (exampleItem *ExampleItem) PackGetShare(amount *big.Int) []byte {
	enc, err := exampleItem.abi.Pack("getShare", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcfb5a5f8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getShare(uint256 _amount) view returns(uint256)
func (exampleItem *ExampleItem) TryPackGetShare(amount *big.Int) ([]byte, error) {
	return exampleItem.abi.Pack("getShare", amount)
}

// UnpackGetShare is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xcfb5a5f8.
//
// Solidity: function getShare(uint256 _amount) view returns(uint256)
func (exampleItem *ExampleItem) UnpackGetShare(data []byte) (*big.Int, error) {
	out, err := exampleItem.abi.Unpack("getShare", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetSpecial is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf8a6176c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSpecial() view returns(uint256)
func (exampleItem *ExampleItem) PackGetSpecial() []byte {
	enc, err := exampleItem.abi.Pack("getSpecial")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSpecial is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf8a6176c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSpecial() view returns(uint256)
func (exampleItem *ExampleItem) TryPackGetSpecial() ([]byte, error) {
	return exampleItem.abi.Pack("getSpecial")
}

// UnpackGetSpecial is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf8a6176c.
//
// Solidity: function getSpecial() view returns(uint256)
func (exampleItem *ExampleItem) UnpackGetSpecial(data []byte) (*big.Int, error) {
	out, err := exampleItem.abi.Unpack("getSpecial", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}
