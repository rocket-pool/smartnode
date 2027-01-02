// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketmegapooldelegatebase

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

// RocketMegapoolDelegateBaseMetaData contains all meta data concerning the RocketMegapoolDelegateBase contract.
var RocketMegapoolDelegateBaseMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_version\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"deprecate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getExpirationTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketMegapoolDelegateBase",
}

// RocketMegapoolDelegateBase is an auto generated Go binding around an Ethereum contract.
type RocketMegapoolDelegateBase struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketMegapoolDelegateBase) GetABI() abi.ABI {
	return c.abi
}

// NewRocketMegapoolDelegateBase creates a new instance of RocketMegapoolDelegateBase.
func NewRocketMegapoolDelegateBase() *RocketMegapoolDelegateBase {
	parsed, err := RocketMegapoolDelegateBaseMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketMegapoolDelegateBase{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketMegapoolDelegateBase) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress, uint256 _version) returns()
func (rocketMegapoolDelegateBase *RocketMegapoolDelegateBase) PackConstructor(_rocketStorageAddress common.Address, _version *big.Int) []byte {
	enc, err := rocketMegapoolDelegateBase.abi.Pack("", _rocketStorageAddress, _version)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackDeprecate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0fcc0c28.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function deprecate() returns()
func (rocketMegapoolDelegateBase *RocketMegapoolDelegateBase) PackDeprecate() []byte {
	enc, err := rocketMegapoolDelegateBase.abi.Pack("deprecate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDeprecate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0fcc0c28.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function deprecate() returns()
func (rocketMegapoolDelegateBase *RocketMegapoolDelegateBase) TryPackDeprecate() ([]byte, error) {
	return rocketMegapoolDelegateBase.abi.Pack("deprecate")
}

// PackGetExpirationTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe23a845a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getExpirationTime() view returns(uint256)
func (rocketMegapoolDelegateBase *RocketMegapoolDelegateBase) PackGetExpirationTime() []byte {
	enc, err := rocketMegapoolDelegateBase.abi.Pack("getExpirationTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetExpirationTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe23a845a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getExpirationTime() view returns(uint256)
func (rocketMegapoolDelegateBase *RocketMegapoolDelegateBase) TryPackGetExpirationTime() ([]byte, error) {
	return rocketMegapoolDelegateBase.abi.Pack("getExpirationTime")
}

// UnpackGetExpirationTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe23a845a.
//
// Solidity: function getExpirationTime() view returns(uint256)
func (rocketMegapoolDelegateBase *RocketMegapoolDelegateBase) UnpackGetExpirationTime(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolDelegateBase.abi.Unpack("getExpirationTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint256)
func (rocketMegapoolDelegateBase *RocketMegapoolDelegateBase) PackVersion() []byte {
	enc, err := rocketMegapoolDelegateBase.abi.Pack("version")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function version() view returns(uint256)
func (rocketMegapoolDelegateBase *RocketMegapoolDelegateBase) TryPackVersion() ([]byte, error) {
	return rocketMegapoolDelegateBase.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint256)
func (rocketMegapoolDelegateBase *RocketMegapoolDelegateBase) UnpackVersion(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolDelegateBase.abi.Unpack("version", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}
