// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketnetworksnapshotstime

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

// RocketNetworkSnapshotsTimeMetaData contains all meta data concerning the RocketNetworkSnapshotsTime contract.
var RocketNetworkSnapshotsTimeMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"}],\"name\":\"latest\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"exists\",\"type\":\"bool\"},{\"internalType\":\"uint64\",\"name\":\"time\",\"type\":\"uint64\"},{\"internalType\":\"uint192\",\"name\":\"value\",\"type\":\"uint192\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"}],\"name\":\"latestTime\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"}],\"name\":\"latestValue\",\"outputs\":[{\"internalType\":\"uint192\",\"name\":\"\",\"type\":\"uint192\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"}],\"name\":\"length\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"_time\",\"type\":\"uint64\"}],\"name\":\"lookup\",\"outputs\":[{\"internalType\":\"uint192\",\"name\":\"\",\"type\":\"uint192\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"_time\",\"type\":\"uint64\"}],\"name\":\"lookupCheckpoint\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"exists\",\"type\":\"bool\"},{\"internalType\":\"uint64\",\"name\":\"time\",\"type\":\"uint64\"},{\"internalType\":\"uint192\",\"name\":\"value\",\"type\":\"uint192\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"_time\",\"type\":\"uint64\"},{\"internalType\":\"uint256\",\"name\":\"_recency\",\"type\":\"uint256\"}],\"name\":\"lookupRecent\",\"outputs\":[{\"internalType\":\"uint192\",\"name\":\"\",\"type\":\"uint192\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"uint192\",\"name\":\"_value\",\"type\":\"uint192\"}],\"name\":\"push\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketNetworkSnapshotsTime",
}

// RocketNetworkSnapshotsTime is an auto generated Go binding around an Ethereum contract.
type RocketNetworkSnapshotsTime struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketNetworkSnapshotsTime) GetABI() abi.ABI {
	return c.abi
}

// NewRocketNetworkSnapshotsTime creates a new instance of RocketNetworkSnapshotsTime.
func NewRocketNetworkSnapshotsTime() *RocketNetworkSnapshotsTime {
	parsed, err := RocketNetworkSnapshotsTimeMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketNetworkSnapshotsTime{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketNetworkSnapshotsTime) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketNetworkSnapshotsTime.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackLatest is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x79feb107.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function latest(bytes32 _key) view returns(bool exists, uint64 time, uint192 value)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) PackLatest(key [32]byte) []byte {
	enc, err := rocketNetworkSnapshotsTime.abi.Pack("latest", key)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLatest is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x79feb107.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function latest(bytes32 _key) view returns(bool exists, uint64 time, uint192 value)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) TryPackLatest(key [32]byte) ([]byte, error) {
	return rocketNetworkSnapshotsTime.abi.Pack("latest", key)
}

// LatestOutput serves as a container for the return parameters of contract
// method Latest.
type LatestOutput struct {
	Exists bool
	Time   uint64
	Value  *big.Int
}

// UnpackLatest is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x79feb107.
//
// Solidity: function latest(bytes32 _key) view returns(bool exists, uint64 time, uint192 value)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) UnpackLatest(data []byte) (LatestOutput, error) {
	out, err := rocketNetworkSnapshotsTime.abi.Unpack("latest", data)
	outstruct := new(LatestOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Exists = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.Time = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.Value = abi.ConvertType(out[2], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackLatestTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc633405d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function latestTime(bytes32 _key) view returns(uint64)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) PackLatestTime(key [32]byte) []byte {
	enc, err := rocketNetworkSnapshotsTime.abi.Pack("latestTime", key)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLatestTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc633405d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function latestTime(bytes32 _key) view returns(uint64)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) TryPackLatestTime(key [32]byte) ([]byte, error) {
	return rocketNetworkSnapshotsTime.abi.Pack("latestTime", key)
}

// UnpackLatestTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc633405d.
//
// Solidity: function latestTime(bytes32 _key) view returns(uint64)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) UnpackLatestTime(data []byte) (uint64, error) {
	out, err := rocketNetworkSnapshotsTime.abi.Unpack("latestTime", data)
	if err != nil {
		return *new(uint64), err
	}
	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)
	return out0, nil
}

// PackLatestValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6838444b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function latestValue(bytes32 _key) view returns(uint192)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) PackLatestValue(key [32]byte) []byte {
	enc, err := rocketNetworkSnapshotsTime.abi.Pack("latestValue", key)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLatestValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6838444b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function latestValue(bytes32 _key) view returns(uint192)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) TryPackLatestValue(key [32]byte) ([]byte, error) {
	return rocketNetworkSnapshotsTime.abi.Pack("latestValue", key)
}

// UnpackLatestValue is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6838444b.
//
// Solidity: function latestValue(bytes32 _key) view returns(uint192)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) UnpackLatestValue(data []byte) (*big.Int, error) {
	out, err := rocketNetworkSnapshotsTime.abi.Unpack("latestValue", data)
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
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) PackLength(key [32]byte) []byte {
	enc, err := rocketNetworkSnapshotsTime.abi.Pack("length", key)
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
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) TryPackLength(key [32]byte) ([]byte, error) {
	return rocketNetworkSnapshotsTime.abi.Pack("length", key)
}

// UnpackLength is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa9dbaf25.
//
// Solidity: function length(bytes32 _key) view returns(uint256)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) UnpackLength(data []byte) (*big.Int, error) {
	out, err := rocketNetworkSnapshotsTime.abi.Unpack("length", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackLookup is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x20159be7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function lookup(bytes32 _key, uint64 _time) view returns(uint192)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) PackLookup(key [32]byte, time uint64) []byte {
	enc, err := rocketNetworkSnapshotsTime.abi.Pack("lookup", key, time)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLookup is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x20159be7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function lookup(bytes32 _key, uint64 _time) view returns(uint192)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) TryPackLookup(key [32]byte, time uint64) ([]byte, error) {
	return rocketNetworkSnapshotsTime.abi.Pack("lookup", key, time)
}

// UnpackLookup is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x20159be7.
//
// Solidity: function lookup(bytes32 _key, uint64 _time) view returns(uint192)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) UnpackLookup(data []byte) (*big.Int, error) {
	out, err := rocketNetworkSnapshotsTime.abi.Unpack("lookup", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackLookupCheckpoint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x423c2c64.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function lookupCheckpoint(bytes32 _key, uint64 _time) view returns(bool exists, uint64 time, uint192 value)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) PackLookupCheckpoint(key [32]byte, time uint64) []byte {
	enc, err := rocketNetworkSnapshotsTime.abi.Pack("lookupCheckpoint", key, time)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLookupCheckpoint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x423c2c64.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function lookupCheckpoint(bytes32 _key, uint64 _time) view returns(bool exists, uint64 time, uint192 value)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) TryPackLookupCheckpoint(key [32]byte, time uint64) ([]byte, error) {
	return rocketNetworkSnapshotsTime.abi.Pack("lookupCheckpoint", key, time)
}

// LookupCheckpointOutput serves as a container for the return parameters of contract
// method LookupCheckpoint.
type LookupCheckpointOutput struct {
	Exists bool
	Time   uint64
	Value  *big.Int
}

// UnpackLookupCheckpoint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x423c2c64.
//
// Solidity: function lookupCheckpoint(bytes32 _key, uint64 _time) view returns(bool exists, uint64 time, uint192 value)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) UnpackLookupCheckpoint(data []byte) (LookupCheckpointOutput, error) {
	out, err := rocketNetworkSnapshotsTime.abi.Unpack("lookupCheckpoint", data)
	outstruct := new(LookupCheckpointOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Exists = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.Time = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.Value = abi.ConvertType(out[2], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackLookupRecent is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe514dce7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function lookupRecent(bytes32 _key, uint64 _time, uint256 _recency) view returns(uint192)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) PackLookupRecent(key [32]byte, time uint64, recency *big.Int) []byte {
	enc, err := rocketNetworkSnapshotsTime.abi.Pack("lookupRecent", key, time, recency)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLookupRecent is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe514dce7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function lookupRecent(bytes32 _key, uint64 _time, uint256 _recency) view returns(uint192)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) TryPackLookupRecent(key [32]byte, time uint64, recency *big.Int) ([]byte, error) {
	return rocketNetworkSnapshotsTime.abi.Pack("lookupRecent", key, time, recency)
}

// UnpackLookupRecent is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe514dce7.
//
// Solidity: function lookupRecent(bytes32 _key, uint64 _time, uint256 _recency) view returns(uint192)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) UnpackLookupRecent(data []byte) (*big.Int, error) {
	out, err := rocketNetworkSnapshotsTime.abi.Unpack("lookupRecent", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackPush is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6675773d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function push(bytes32 _key, uint192 _value) returns()
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) PackPush(key [32]byte, value *big.Int) []byte {
	enc, err := rocketNetworkSnapshotsTime.abi.Pack("push", key, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPush is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6675773d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function push(bytes32 _key, uint192 _value) returns()
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) TryPackPush(key [32]byte, value *big.Int) ([]byte, error) {
	return rocketNetworkSnapshotsTime.abi.Pack("push", key, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) PackVersion() []byte {
	enc, err := rocketNetworkSnapshotsTime.abi.Pack("version")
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
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) TryPackVersion() ([]byte, error) {
	return rocketNetworkSnapshotsTime.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkSnapshotsTime *RocketNetworkSnapshotsTime) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketNetworkSnapshotsTime.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
