// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketnetworkfees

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

// RocketNetworkFeesMetaData contains all meta data concerning the RocketNetworkFees contract.
var RocketNetworkFeesMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getNodeDemand\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"_nodeDemand\",\"type\":\"int256\"}],\"name\":\"getNodeFeeByDemand\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketNetworkFees",
}

// RocketNetworkFees is an auto generated Go binding around an Ethereum contract.
type RocketNetworkFees struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketNetworkFees) GetABI() abi.ABI {
	return c.abi
}

// NewRocketNetworkFees creates a new instance of RocketNetworkFees.
func NewRocketNetworkFees() *RocketNetworkFees {
	parsed, err := RocketNetworkFeesMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketNetworkFees{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketNetworkFees) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketNetworkFees *RocketNetworkFees) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketNetworkFees.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetNodeDemand is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x36ea09f7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeDemand() view returns(int256)
func (rocketNetworkFees *RocketNetworkFees) PackGetNodeDemand() []byte {
	enc, err := rocketNetworkFees.abi.Pack("getNodeDemand")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeDemand is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x36ea09f7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeDemand() view returns(int256)
func (rocketNetworkFees *RocketNetworkFees) TryPackGetNodeDemand() ([]byte, error) {
	return rocketNetworkFees.abi.Pack("getNodeDemand")
}

// UnpackGetNodeDemand is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x36ea09f7.
//
// Solidity: function getNodeDemand() view returns(int256)
func (rocketNetworkFees *RocketNetworkFees) UnpackGetNodeDemand(data []byte) (*big.Int, error) {
	out, err := rocketNetworkFees.abi.Unpack("getNodeDemand", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe7150134.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeFee() view returns(uint256)
func (rocketNetworkFees *RocketNetworkFees) PackGetNodeFee() []byte {
	enc, err := rocketNetworkFees.abi.Pack("getNodeFee")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe7150134.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeFee() view returns(uint256)
func (rocketNetworkFees *RocketNetworkFees) TryPackGetNodeFee() ([]byte, error) {
	return rocketNetworkFees.abi.Pack("getNodeFee")
}

// UnpackGetNodeFee is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe7150134.
//
// Solidity: function getNodeFee() view returns(uint256)
func (rocketNetworkFees *RocketNetworkFees) UnpackGetNodeFee(data []byte) (*big.Int, error) {
	out, err := rocketNetworkFees.abi.Unpack("getNodeFee", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeFeeByDemand is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9f93b957.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeFeeByDemand(int256 _nodeDemand) view returns(uint256)
func (rocketNetworkFees *RocketNetworkFees) PackGetNodeFeeByDemand(nodeDemand *big.Int) []byte {
	enc, err := rocketNetworkFees.abi.Pack("getNodeFeeByDemand", nodeDemand)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeFeeByDemand is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9f93b957.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeFeeByDemand(int256 _nodeDemand) view returns(uint256)
func (rocketNetworkFees *RocketNetworkFees) TryPackGetNodeFeeByDemand(nodeDemand *big.Int) ([]byte, error) {
	return rocketNetworkFees.abi.Pack("getNodeFeeByDemand", nodeDemand)
}

// UnpackGetNodeFeeByDemand is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9f93b957.
//
// Solidity: function getNodeFeeByDemand(int256 _nodeDemand) view returns(uint256)
func (rocketNetworkFees *RocketNetworkFees) UnpackGetNodeFeeByDemand(data []byte) (*big.Int, error) {
	out, err := rocketNetworkFees.abi.Unpack("getNodeFeeByDemand", data)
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
// Solidity: function version() view returns(uint8)
func (rocketNetworkFees *RocketNetworkFees) PackVersion() []byte {
	enc, err := rocketNetworkFees.abi.Pack("version")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkFees *RocketNetworkFees) TryPackVersion() ([]byte, error) {
	return rocketNetworkFees.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkFees *RocketNetworkFees) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketNetworkFees.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
