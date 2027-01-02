// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketnetworkrevenues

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

// RocketNetworkRevenuesMetaData contains all meta data concerning the RocketNetworkRevenues contract.
var RocketNetworkRevenuesMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"_sinceTime\",\"type\":\"uint64\"}],\"name\":\"calculateSplit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"nodeShare\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"voterShare\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolDAOShare\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rethShare\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCurrentNodeShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCurrentProtocolDAOShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCurrentVoterShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"_sinceTime\",\"type\":\"uint64\"}],\"name\":\"getNodeAverageCapitalRatioSince\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeCapitalRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_initialNodeShare\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_initialVoterShare\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_initialProtocolDAOShare\",\"type\":\"uint256\"}],\"name\":\"initialise\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setNodeCapitalRatio\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_newShare\",\"type\":\"uint256\"}],\"name\":\"setNodeShare\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_newShare\",\"type\":\"uint256\"}],\"name\":\"setProtocolDAOShare\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_newShare\",\"type\":\"uint256\"}],\"name\":\"setVoterShare\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketNetworkRevenues",
}

// RocketNetworkRevenues is an auto generated Go binding around an Ethereum contract.
type RocketNetworkRevenues struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketNetworkRevenues) GetABI() abi.ABI {
	return c.abi
}

// NewRocketNetworkRevenues creates a new instance of RocketNetworkRevenues.
func NewRocketNetworkRevenues() *RocketNetworkRevenues {
	parsed, err := RocketNetworkRevenuesMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketNetworkRevenues{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketNetworkRevenues) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketNetworkRevenues *RocketNetworkRevenues) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketNetworkRevenues.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackCalculateSplit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x17d4bc65.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function calculateSplit(uint64 _sinceTime) view returns(uint256 nodeShare, uint256 voterShare, uint256 protocolDAOShare, uint256 rethShare)
func (rocketNetworkRevenues *RocketNetworkRevenues) PackCalculateSplit(sinceTime uint64) []byte {
	enc, err := rocketNetworkRevenues.abi.Pack("calculateSplit", sinceTime)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCalculateSplit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x17d4bc65.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function calculateSplit(uint64 _sinceTime) view returns(uint256 nodeShare, uint256 voterShare, uint256 protocolDAOShare, uint256 rethShare)
func (rocketNetworkRevenues *RocketNetworkRevenues) TryPackCalculateSplit(sinceTime uint64) ([]byte, error) {
	return rocketNetworkRevenues.abi.Pack("calculateSplit", sinceTime)
}

// CalculateSplitOutput serves as a container for the return parameters of contract
// method CalculateSplit.
type CalculateSplitOutput struct {
	NodeShare        *big.Int
	VoterShare       *big.Int
	ProtocolDAOShare *big.Int
	RethShare        *big.Int
}

// UnpackCalculateSplit is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x17d4bc65.
//
// Solidity: function calculateSplit(uint64 _sinceTime) view returns(uint256 nodeShare, uint256 voterShare, uint256 protocolDAOShare, uint256 rethShare)
func (rocketNetworkRevenues *RocketNetworkRevenues) UnpackCalculateSplit(data []byte) (CalculateSplitOutput, error) {
	out, err := rocketNetworkRevenues.abi.Unpack("calculateSplit", data)
	outstruct := new(CalculateSplitOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.NodeShare = abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	outstruct.VoterShare = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	outstruct.ProtocolDAOShare = abi.ConvertType(out[2], new(big.Int)).(*big.Int)
	outstruct.RethShare = abi.ConvertType(out[3], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackGetCurrentNodeShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x761e2f93.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCurrentNodeShare() view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) PackGetCurrentNodeShare() []byte {
	enc, err := rocketNetworkRevenues.abi.Pack("getCurrentNodeShare")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetCurrentNodeShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x761e2f93.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getCurrentNodeShare() view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) TryPackGetCurrentNodeShare() ([]byte, error) {
	return rocketNetworkRevenues.abi.Pack("getCurrentNodeShare")
}

// UnpackGetCurrentNodeShare is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x761e2f93.
//
// Solidity: function getCurrentNodeShare() view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) UnpackGetCurrentNodeShare(data []byte) (*big.Int, error) {
	out, err := rocketNetworkRevenues.abi.Unpack("getCurrentNodeShare", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetCurrentProtocolDAOShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x79ad3b9b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCurrentProtocolDAOShare() view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) PackGetCurrentProtocolDAOShare() []byte {
	enc, err := rocketNetworkRevenues.abi.Pack("getCurrentProtocolDAOShare")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetCurrentProtocolDAOShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x79ad3b9b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getCurrentProtocolDAOShare() view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) TryPackGetCurrentProtocolDAOShare() ([]byte, error) {
	return rocketNetworkRevenues.abi.Pack("getCurrentProtocolDAOShare")
}

// UnpackGetCurrentProtocolDAOShare is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x79ad3b9b.
//
// Solidity: function getCurrentProtocolDAOShare() view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) UnpackGetCurrentProtocolDAOShare(data []byte) (*big.Int, error) {
	out, err := rocketNetworkRevenues.abi.Unpack("getCurrentProtocolDAOShare", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetCurrentVoterShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xaea63ecd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCurrentVoterShare() view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) PackGetCurrentVoterShare() []byte {
	enc, err := rocketNetworkRevenues.abi.Pack("getCurrentVoterShare")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetCurrentVoterShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xaea63ecd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getCurrentVoterShare() view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) TryPackGetCurrentVoterShare() ([]byte, error) {
	return rocketNetworkRevenues.abi.Pack("getCurrentVoterShare")
}

// UnpackGetCurrentVoterShare is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xaea63ecd.
//
// Solidity: function getCurrentVoterShare() view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) UnpackGetCurrentVoterShare(data []byte) (*big.Int, error) {
	out, err := rocketNetworkRevenues.abi.Unpack("getCurrentVoterShare", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeAverageCapitalRatioSince is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1e523720.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeAverageCapitalRatioSince(address _nodeAddress, uint64 _sinceTime) view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) PackGetNodeAverageCapitalRatioSince(nodeAddress common.Address, sinceTime uint64) []byte {
	enc, err := rocketNetworkRevenues.abi.Pack("getNodeAverageCapitalRatioSince", nodeAddress, sinceTime)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeAverageCapitalRatioSince is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1e523720.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeAverageCapitalRatioSince(address _nodeAddress, uint64 _sinceTime) view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) TryPackGetNodeAverageCapitalRatioSince(nodeAddress common.Address, sinceTime uint64) ([]byte, error) {
	return rocketNetworkRevenues.abi.Pack("getNodeAverageCapitalRatioSince", nodeAddress, sinceTime)
}

// UnpackGetNodeAverageCapitalRatioSince is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1e523720.
//
// Solidity: function getNodeAverageCapitalRatioSince(address _nodeAddress, uint64 _sinceTime) view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) UnpackGetNodeAverageCapitalRatioSince(data []byte) (*big.Int, error) {
	out, err := rocketNetworkRevenues.abi.Unpack("getNodeAverageCapitalRatioSince", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeCapitalRatio is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe3c0c9f2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeCapitalRatio(address _nodeAddress) view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) PackGetNodeCapitalRatio(nodeAddress common.Address) []byte {
	enc, err := rocketNetworkRevenues.abi.Pack("getNodeCapitalRatio", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeCapitalRatio is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe3c0c9f2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeCapitalRatio(address _nodeAddress) view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) TryPackGetNodeCapitalRatio(nodeAddress common.Address) ([]byte, error) {
	return rocketNetworkRevenues.abi.Pack("getNodeCapitalRatio", nodeAddress)
}

// UnpackGetNodeCapitalRatio is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe3c0c9f2.
//
// Solidity: function getNodeCapitalRatio(address _nodeAddress) view returns(uint256)
func (rocketNetworkRevenues *RocketNetworkRevenues) UnpackGetNodeCapitalRatio(data []byte) (*big.Int, error) {
	out, err := rocketNetworkRevenues.abi.Unpack("getNodeCapitalRatio", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackInitialise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa3e99958.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function initialise(uint256 _initialNodeShare, uint256 _initialVoterShare, uint256 _initialProtocolDAOShare) returns()
func (rocketNetworkRevenues *RocketNetworkRevenues) PackInitialise(initialNodeShare *big.Int, initialVoterShare *big.Int, initialProtocolDAOShare *big.Int) []byte {
	enc, err := rocketNetworkRevenues.abi.Pack("initialise", initialNodeShare, initialVoterShare, initialProtocolDAOShare)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackInitialise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa3e99958.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function initialise(uint256 _initialNodeShare, uint256 _initialVoterShare, uint256 _initialProtocolDAOShare) returns()
func (rocketNetworkRevenues *RocketNetworkRevenues) TryPackInitialise(initialNodeShare *big.Int, initialVoterShare *big.Int, initialProtocolDAOShare *big.Int) ([]byte, error) {
	return rocketNetworkRevenues.abi.Pack("initialise", initialNodeShare, initialVoterShare, initialProtocolDAOShare)
}

// PackSetNodeCapitalRatio is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe17e6ac3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setNodeCapitalRatio(address _nodeAddress, uint256 _value) returns()
func (rocketNetworkRevenues *RocketNetworkRevenues) PackSetNodeCapitalRatio(nodeAddress common.Address, value *big.Int) []byte {
	enc, err := rocketNetworkRevenues.abi.Pack("setNodeCapitalRatio", nodeAddress, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetNodeCapitalRatio is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe17e6ac3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setNodeCapitalRatio(address _nodeAddress, uint256 _value) returns()
func (rocketNetworkRevenues *RocketNetworkRevenues) TryPackSetNodeCapitalRatio(nodeAddress common.Address, value *big.Int) ([]byte, error) {
	return rocketNetworkRevenues.abi.Pack("setNodeCapitalRatio", nodeAddress, value)
}

// PackSetNodeShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x53cb67ff.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setNodeShare(uint256 _newShare) returns()
func (rocketNetworkRevenues *RocketNetworkRevenues) PackSetNodeShare(newShare *big.Int) []byte {
	enc, err := rocketNetworkRevenues.abi.Pack("setNodeShare", newShare)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetNodeShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x53cb67ff.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setNodeShare(uint256 _newShare) returns()
func (rocketNetworkRevenues *RocketNetworkRevenues) TryPackSetNodeShare(newShare *big.Int) ([]byte, error) {
	return rocketNetworkRevenues.abi.Pack("setNodeShare", newShare)
}

// PackSetProtocolDAOShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2f043149.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setProtocolDAOShare(uint256 _newShare) returns()
func (rocketNetworkRevenues *RocketNetworkRevenues) PackSetProtocolDAOShare(newShare *big.Int) []byte {
	enc, err := rocketNetworkRevenues.abi.Pack("setProtocolDAOShare", newShare)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetProtocolDAOShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2f043149.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setProtocolDAOShare(uint256 _newShare) returns()
func (rocketNetworkRevenues *RocketNetworkRevenues) TryPackSetProtocolDAOShare(newShare *big.Int) ([]byte, error) {
	return rocketNetworkRevenues.abi.Pack("setProtocolDAOShare", newShare)
}

// PackSetVoterShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb31a3481.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setVoterShare(uint256 _newShare) returns()
func (rocketNetworkRevenues *RocketNetworkRevenues) PackSetVoterShare(newShare *big.Int) []byte {
	enc, err := rocketNetworkRevenues.abi.Pack("setVoterShare", newShare)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetVoterShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb31a3481.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setVoterShare(uint256 _newShare) returns()
func (rocketNetworkRevenues *RocketNetworkRevenues) TryPackSetVoterShare(newShare *big.Int) ([]byte, error) {
	return rocketNetworkRevenues.abi.Pack("setVoterShare", newShare)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkRevenues *RocketNetworkRevenues) PackVersion() []byte {
	enc, err := rocketNetworkRevenues.abi.Pack("version")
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
func (rocketNetworkRevenues *RocketNetworkRevenues) TryPackVersion() ([]byte, error) {
	return rocketNetworkRevenues.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkRevenues *RocketNetworkRevenues) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketNetworkRevenues.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
