// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketnetworksnapshots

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

// RocketNetworkSnapshotsMetaData contains all meta data concerning the RocketNetworkSnapshots contract.
var RocketNetworkSnapshotsMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"}],\"name\":\"latest\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"exists\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"block\",\"type\":\"uint32\"},{\"internalType\":\"uint224\",\"name\":\"value\",\"type\":\"uint224\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"}],\"name\":\"latestBlock\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"}],\"name\":\"latestValue\",\"outputs\":[{\"internalType\":\"uint224\",\"name\":\"\",\"type\":\"uint224\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"}],\"name\":\"length\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"_block\",\"type\":\"uint32\"}],\"name\":\"lookup\",\"outputs\":[{\"internalType\":\"uint224\",\"name\":\"\",\"type\":\"uint224\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"_block\",\"type\":\"uint32\"}],\"name\":\"lookupCheckpoint\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"exists\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"block\",\"type\":\"uint32\"},{\"internalType\":\"uint224\",\"name\":\"value\",\"type\":\"uint224\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"_block\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"_recency\",\"type\":\"uint256\"}],\"name\":\"lookupRecent\",\"outputs\":[{\"internalType\":\"uint224\",\"name\":\"\",\"type\":\"uint224\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"uint224\",\"name\":\"_value\",\"type\":\"uint224\"}],\"name\":\"push\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketNetworkSnapshots",
}

// RocketNetworkSnapshots is an auto generated Go binding around an Ethereum contract.
type RocketNetworkSnapshots struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketNetworkSnapshots) GetABI() abi.ABI {
	return c.abi
}

// NewRocketNetworkSnapshots creates a new instance of RocketNetworkSnapshots.
func NewRocketNetworkSnapshots() *RocketNetworkSnapshots {
	parsed, err := RocketNetworkSnapshotsMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketNetworkSnapshots{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketNetworkSnapshots) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketNetworkSnapshots *RocketNetworkSnapshots) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketNetworkSnapshots.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackLatest is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x79feb107.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function latest(bytes32 _key) view returns(bool exists, uint32 block, uint224 value)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) PackLatest(key [32]byte) []byte {
	enc, err := rocketNetworkSnapshots.abi.Pack("latest", key)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLatest is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x79feb107.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function latest(bytes32 _key) view returns(bool exists, uint32 block, uint224 value)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) TryPackLatest(key [32]byte) ([]byte, error) {
	return rocketNetworkSnapshots.abi.Pack("latest", key)
}

// LatestOutput serves as a container for the return parameters of contract
// method Latest.
type LatestOutput struct {
	Exists bool
	Block  uint32
	Value  *big.Int
}

// UnpackLatest is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x79feb107.
//
// Solidity: function latest(bytes32 _key) view returns(bool exists, uint32 block, uint224 value)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) UnpackLatest(data []byte) (LatestOutput, error) {
	out, err := rocketNetworkSnapshots.abi.Unpack("latest", data)
	outstruct := new(LatestOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Exists = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.Block = *abi.ConvertType(out[1], new(uint32)).(*uint32)
	outstruct.Value = abi.ConvertType(out[2], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackLatestBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7f38696d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function latestBlock(bytes32 _key) view returns(uint32)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) PackLatestBlock(key [32]byte) []byte {
	enc, err := rocketNetworkSnapshots.abi.Pack("latestBlock", key)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLatestBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7f38696d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function latestBlock(bytes32 _key) view returns(uint32)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) TryPackLatestBlock(key [32]byte) ([]byte, error) {
	return rocketNetworkSnapshots.abi.Pack("latestBlock", key)
}

// UnpackLatestBlock is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7f38696d.
//
// Solidity: function latestBlock(bytes32 _key) view returns(uint32)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) UnpackLatestBlock(data []byte) (uint32, error) {
	out, err := rocketNetworkSnapshots.abi.Unpack("latestBlock", data)
	if err != nil {
		return *new(uint32), err
	}
	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)
	return out0, nil
}

// PackLatestValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6838444b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function latestValue(bytes32 _key) view returns(uint224)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) PackLatestValue(key [32]byte) []byte {
	enc, err := rocketNetworkSnapshots.abi.Pack("latestValue", key)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLatestValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6838444b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function latestValue(bytes32 _key) view returns(uint224)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) TryPackLatestValue(key [32]byte) ([]byte, error) {
	return rocketNetworkSnapshots.abi.Pack("latestValue", key)
}

// UnpackLatestValue is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6838444b.
//
// Solidity: function latestValue(bytes32 _key) view returns(uint224)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) UnpackLatestValue(data []byte) (*big.Int, error) {
	out, err := rocketNetworkSnapshots.abi.Unpack("latestValue", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9dbaf25.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function length(bytes32 _key) view returns(uint256)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) PackLength(key [32]byte) []byte {
	enc, err := rocketNetworkSnapshots.abi.Pack("length", key)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9dbaf25.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function length(bytes32 _key) view returns(uint256)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) TryPackLength(key [32]byte) ([]byte, error) {
	return rocketNetworkSnapshots.abi.Pack("length", key)
}

// UnpackLength is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa9dbaf25.
//
// Solidity: function length(bytes32 _key) view returns(uint256)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) UnpackLength(data []byte) (*big.Int, error) {
	out, err := rocketNetworkSnapshots.abi.Unpack("length", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackLookup is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5ec91438.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function lookup(bytes32 _key, uint32 _block) view returns(uint224)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) PackLookup(key [32]byte, block uint32) []byte {
	enc, err := rocketNetworkSnapshots.abi.Pack("lookup", key, block)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLookup is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5ec91438.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function lookup(bytes32 _key, uint32 _block) view returns(uint224)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) TryPackLookup(key [32]byte, block uint32) ([]byte, error) {
	return rocketNetworkSnapshots.abi.Pack("lookup", key, block)
}

// UnpackLookup is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5ec91438.
//
// Solidity: function lookup(bytes32 _key, uint32 _block) view returns(uint224)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) UnpackLookup(data []byte) (*big.Int, error) {
	out, err := rocketNetworkSnapshots.abi.Unpack("lookup", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackLookupCheckpoint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x058acc66.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function lookupCheckpoint(bytes32 _key, uint32 _block) view returns(bool exists, uint32 block, uint224 value)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) PackLookupCheckpoint(key [32]byte, block uint32) []byte {
	enc, err := rocketNetworkSnapshots.abi.Pack("lookupCheckpoint", key, block)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLookupCheckpoint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x058acc66.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function lookupCheckpoint(bytes32 _key, uint32 _block) view returns(bool exists, uint32 block, uint224 value)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) TryPackLookupCheckpoint(key [32]byte, block uint32) ([]byte, error) {
	return rocketNetworkSnapshots.abi.Pack("lookupCheckpoint", key, block)
}

// LookupCheckpointOutput serves as a container for the return parameters of contract
// method LookupCheckpoint.
type LookupCheckpointOutput struct {
	Exists bool
	Block  uint32
	Value  *big.Int
}

// UnpackLookupCheckpoint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x058acc66.
//
// Solidity: function lookupCheckpoint(bytes32 _key, uint32 _block) view returns(bool exists, uint32 block, uint224 value)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) UnpackLookupCheckpoint(data []byte) (LookupCheckpointOutput, error) {
	out, err := rocketNetworkSnapshots.abi.Unpack("lookupCheckpoint", data)
	outstruct := new(LookupCheckpointOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Exists = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.Block = *abi.ConvertType(out[1], new(uint32)).(*uint32)
	outstruct.Value = abi.ConvertType(out[2], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackLookupRecent is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb5a352a8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function lookupRecent(bytes32 _key, uint32 _block, uint256 _recency) view returns(uint224)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) PackLookupRecent(key [32]byte, block uint32, recency *big.Int) []byte {
	enc, err := rocketNetworkSnapshots.abi.Pack("lookupRecent", key, block, recency)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLookupRecent is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb5a352a8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function lookupRecent(bytes32 _key, uint32 _block, uint256 _recency) view returns(uint224)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) TryPackLookupRecent(key [32]byte, block uint32, recency *big.Int) ([]byte, error) {
	return rocketNetworkSnapshots.abi.Pack("lookupRecent", key, block, recency)
}

// UnpackLookupRecent is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb5a352a8.
//
// Solidity: function lookupRecent(bytes32 _key, uint32 _block, uint256 _recency) view returns(uint224)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) UnpackLookupRecent(data []byte) (*big.Int, error) {
	out, err := rocketNetworkSnapshots.abi.Unpack("lookupRecent", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackPush is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5ba59649.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function push(bytes32 _key, uint224 _value) returns()
func (rocketNetworkSnapshots *RocketNetworkSnapshots) PackPush(key [32]byte, value *big.Int) []byte {
	enc, err := rocketNetworkSnapshots.abi.Pack("push", key, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPush is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5ba59649.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function push(bytes32 _key, uint224 _value) returns()
func (rocketNetworkSnapshots *RocketNetworkSnapshots) TryPackPush(key [32]byte, value *big.Int) ([]byte, error) {
	return rocketNetworkSnapshots.abi.Pack("push", key, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) PackVersion() []byte {
	enc, err := rocketNetworkSnapshots.abi.Pack("version")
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
func (rocketNetworkSnapshots *RocketNetworkSnapshots) TryPackVersion() ([]byte, error) {
	return rocketNetworkSnapshots.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkSnapshots *RocketNetworkSnapshots) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketNetworkSnapshots.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
