// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketminipoolqueue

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

// RocketMinipoolQueueMetaData contains all meta data concerning the RocketMinipoolQueue contract.
var RocketMinipoolQueueMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"minipool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"queueId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MinipoolDequeued\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"minipool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"queueId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MinipoolEnqueued\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"minipool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"queueId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MinipoolRemoved\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"enumMinipoolDeposit\",\"name\":\"_depositType\",\"type\":\"uint8\"}],\"name\":\"dequeueMinipoolByDepositLegacy\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"minipoolAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_maxToDequeue\",\"type\":\"uint256\"}],\"name\":\"dequeueMinipools\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"minipoolAddress\",\"type\":\"address[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipool\",\"type\":\"address\"}],\"name\":\"enqueueMinipool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getContainsLegacy\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getEffectiveCapacity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumMinipoolDeposit\",\"name\":\"_depositType\",\"type\":\"uint8\"}],\"name\":\"getLengthLegacy\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getMinipoolAt\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipool\",\"type\":\"address\"}],\"name\":\"getMinipoolPosition\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNextCapacityLegacy\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNextDepositLegacy\",\"outputs\":[{\"internalType\":\"enumMinipoolDeposit\",\"name\":\"\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalCapacity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumMinipoolDeposit\",\"name\":\"_depositType\",\"type\":\"uint8\"}],\"name\":\"removeMinipool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketMinipoolQueue",
}

// RocketMinipoolQueue is an auto generated Go binding around an Ethereum contract.
type RocketMinipoolQueue struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketMinipoolQueue) GetABI() abi.ABI {
	return c.abi
}

// NewRocketMinipoolQueue creates a new instance of RocketMinipoolQueue.
func NewRocketMinipoolQueue() *RocketMinipoolQueue {
	parsed, err := RocketMinipoolQueueMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketMinipoolQueue{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketMinipoolQueue) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketMinipoolQueue *RocketMinipoolQueue) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackDequeueMinipoolByDepositLegacy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe99f75c8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function dequeueMinipoolByDepositLegacy(uint8 _depositType) returns(address minipoolAddress)
func (rocketMinipoolQueue *RocketMinipoolQueue) PackDequeueMinipoolByDepositLegacy(depositType uint8) []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("dequeueMinipoolByDepositLegacy", depositType)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDequeueMinipoolByDepositLegacy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe99f75c8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function dequeueMinipoolByDepositLegacy(uint8 _depositType) returns(address minipoolAddress)
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackDequeueMinipoolByDepositLegacy(depositType uint8) ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("dequeueMinipoolByDepositLegacy", depositType)
}

// UnpackDequeueMinipoolByDepositLegacy is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe99f75c8.
//
// Solidity: function dequeueMinipoolByDepositLegacy(uint8 _depositType) returns(address minipoolAddress)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackDequeueMinipoolByDepositLegacy(data []byte) (common.Address, error) {
	out, err := rocketMinipoolQueue.abi.Unpack("dequeueMinipoolByDepositLegacy", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackDequeueMinipools is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7e0e497b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function dequeueMinipools(uint256 _maxToDequeue) returns(address[] minipoolAddress)
func (rocketMinipoolQueue *RocketMinipoolQueue) PackDequeueMinipools(maxToDequeue *big.Int) []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("dequeueMinipools", maxToDequeue)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDequeueMinipools is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7e0e497b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function dequeueMinipools(uint256 _maxToDequeue) returns(address[] minipoolAddress)
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackDequeueMinipools(maxToDequeue *big.Int) ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("dequeueMinipools", maxToDequeue)
}

// UnpackDequeueMinipools is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7e0e497b.
//
// Solidity: function dequeueMinipools(uint256 _maxToDequeue) returns(address[] minipoolAddress)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackDequeueMinipools(data []byte) ([]common.Address, error) {
	out, err := rocketMinipoolQueue.abi.Unpack("dequeueMinipools", data)
	if err != nil {
		return *new([]common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	return out0, nil
}

// PackEnqueueMinipool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2f3eb409.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function enqueueMinipool(address _minipool) returns()
func (rocketMinipoolQueue *RocketMinipoolQueue) PackEnqueueMinipool(minipool common.Address) []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("enqueueMinipool", minipool)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEnqueueMinipool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2f3eb409.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function enqueueMinipool(address _minipool) returns()
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackEnqueueMinipool(minipool common.Address) ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("enqueueMinipool", minipool)
}

// PackGetContainsLegacy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8ed80453.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getContainsLegacy() view returns(bool)
func (rocketMinipoolQueue *RocketMinipoolQueue) PackGetContainsLegacy() []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("getContainsLegacy")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetContainsLegacy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8ed80453.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getContainsLegacy() view returns(bool)
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackGetContainsLegacy() ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("getContainsLegacy")
}

// UnpackGetContainsLegacy is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8ed80453.
//
// Solidity: function getContainsLegacy() view returns(bool)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackGetContainsLegacy(data []byte) (bool, error) {
	out, err := rocketMinipoolQueue.abi.Unpack("getContainsLegacy", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetEffectiveCapacity is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe60b40bf.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getEffectiveCapacity() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) PackGetEffectiveCapacity() []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("getEffectiveCapacity")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetEffectiveCapacity is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe60b40bf.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getEffectiveCapacity() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackGetEffectiveCapacity() ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("getEffectiveCapacity")
}

// UnpackGetEffectiveCapacity is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe60b40bf.
//
// Solidity: function getEffectiveCapacity() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackGetEffectiveCapacity(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolQueue.abi.Unpack("getEffectiveCapacity", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbe1c766b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLength() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) PackGetLength() []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("getLength")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbe1c766b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLength() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackGetLength() ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("getLength")
}

// UnpackGetLength is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xbe1c766b.
//
// Solidity: function getLength() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackGetLength(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolQueue.abi.Unpack("getLength", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLengthLegacy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e83d2d7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLengthLegacy(uint8 _depositType) view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) PackGetLengthLegacy(depositType uint8) []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("getLengthLegacy", depositType)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLengthLegacy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e83d2d7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLengthLegacy(uint8 _depositType) view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackGetLengthLegacy(depositType uint8) ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("getLengthLegacy", depositType)
}

// UnpackGetLengthLegacy is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5e83d2d7.
//
// Solidity: function getLengthLegacy(uint8 _depositType) view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackGetLengthLegacy(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolQueue.abi.Unpack("getLengthLegacy", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMinipoolAt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeff7319f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMinipoolAt(uint256 _index) view returns(address)
func (rocketMinipoolQueue *RocketMinipoolQueue) PackGetMinipoolAt(index *big.Int) []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("getMinipoolAt", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMinipoolAt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeff7319f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMinipoolAt(uint256 _index) view returns(address)
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackGetMinipoolAt(index *big.Int) ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("getMinipoolAt", index)
}

// UnpackGetMinipoolAt is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xeff7319f.
//
// Solidity: function getMinipoolAt(uint256 _index) view returns(address)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackGetMinipoolAt(data []byte) (common.Address, error) {
	out, err := rocketMinipoolQueue.abi.Unpack("getMinipoolAt", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetMinipoolPosition is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x043887b4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMinipoolPosition(address _minipool) view returns(int256)
func (rocketMinipoolQueue *RocketMinipoolQueue) PackGetMinipoolPosition(minipool common.Address) []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("getMinipoolPosition", minipool)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMinipoolPosition is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x043887b4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMinipoolPosition(address _minipool) view returns(int256)
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackGetMinipoolPosition(minipool common.Address) ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("getMinipoolPosition", minipool)
}

// UnpackGetMinipoolPosition is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x043887b4.
//
// Solidity: function getMinipoolPosition(address _minipool) view returns(int256)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackGetMinipoolPosition(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolQueue.abi.Unpack("getMinipoolPosition", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNextCapacityLegacy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x80d8ad9c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNextCapacityLegacy() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) PackGetNextCapacityLegacy() []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("getNextCapacityLegacy")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNextCapacityLegacy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x80d8ad9c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNextCapacityLegacy() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackGetNextCapacityLegacy() ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("getNextCapacityLegacy")
}

// UnpackGetNextCapacityLegacy is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x80d8ad9c.
//
// Solidity: function getNextCapacityLegacy() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackGetNextCapacityLegacy(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolQueue.abi.Unpack("getNextCapacityLegacy", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNextDepositLegacy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x04b5466b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNextDepositLegacy() view returns(uint8, uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) PackGetNextDepositLegacy() []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("getNextDepositLegacy")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNextDepositLegacy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x04b5466b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNextDepositLegacy() view returns(uint8, uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackGetNextDepositLegacy() ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("getNextDepositLegacy")
}

// GetNextDepositLegacyOutput serves as a container for the return parameters of contract
// method GetNextDepositLegacy.
type GetNextDepositLegacyOutput struct {
	Arg0 uint8
	Arg1 *big.Int
}

// UnpackGetNextDepositLegacy is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x04b5466b.
//
// Solidity: function getNextDepositLegacy() view returns(uint8, uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackGetNextDepositLegacy(data []byte) (GetNextDepositLegacyOutput, error) {
	out, err := rocketMinipoolQueue.abi.Unpack("getNextDepositLegacy", data)
	outstruct := new(GetNextDepositLegacyOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Arg0 = *abi.ConvertType(out[0], new(uint8)).(*uint8)
	outstruct.Arg1 = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackGetTotalCapacity is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x442c18f3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTotalCapacity() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) PackGetTotalCapacity() []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("getTotalCapacity")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTotalCapacity is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x442c18f3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTotalCapacity() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackGetTotalCapacity() ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("getTotalCapacity")
}

// UnpackGetTotalCapacity is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x442c18f3.
//
// Solidity: function getTotalCapacity() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackGetTotalCapacity(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolQueue.abi.Unpack("getTotalCapacity", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetTotalLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b9eec0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTotalLength() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) PackGetTotalLength() []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("getTotalLength")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTotalLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b9eec0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTotalLength() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackGetTotalLength() ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("getTotalLength")
}

// UnpackGetTotalLength is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x23b9eec0.
//
// Solidity: function getTotalLength() view returns(uint256)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackGetTotalLength(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolQueue.abi.Unpack("getTotalLength", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackRemoveMinipool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xde1bdc8f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function removeMinipool(uint8 _depositType) returns()
func (rocketMinipoolQueue *RocketMinipoolQueue) PackRemoveMinipool(depositType uint8) []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("removeMinipool", depositType)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRemoveMinipool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xde1bdc8f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function removeMinipool(uint8 _depositType) returns()
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackRemoveMinipool(depositType uint8) ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("removeMinipool", depositType)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketMinipoolQueue *RocketMinipoolQueue) PackVersion() []byte {
	enc, err := rocketMinipoolQueue.abi.Pack("version")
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
func (rocketMinipoolQueue *RocketMinipoolQueue) TryPackVersion() ([]byte, error) {
	return rocketMinipoolQueue.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketMinipoolQueue.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketMinipoolQueueMinipoolDequeued represents a MinipoolDequeued event raised by the RocketMinipoolQueue contract.
type RocketMinipoolQueueMinipoolDequeued struct {
	Minipool common.Address
	QueueId  [32]byte
	Time     *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolQueueMinipoolDequeuedEventName = "MinipoolDequeued"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolQueueMinipoolDequeued) ContractEventName() string {
	return RocketMinipoolQueueMinipoolDequeuedEventName
}

// UnpackMinipoolDequeuedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MinipoolDequeued(address indexed minipool, bytes32 indexed queueId, uint256 time)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackMinipoolDequeuedEvent(log *types.Log) (*RocketMinipoolQueueMinipoolDequeued, error) {
	event := "MinipoolDequeued"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolQueue.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolQueueMinipoolDequeued)
	if len(log.Data) > 0 {
		if err := rocketMinipoolQueue.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolQueue.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// RocketMinipoolQueueMinipoolEnqueued represents a MinipoolEnqueued event raised by the RocketMinipoolQueue contract.
type RocketMinipoolQueueMinipoolEnqueued struct {
	Minipool common.Address
	QueueId  [32]byte
	Time     *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolQueueMinipoolEnqueuedEventName = "MinipoolEnqueued"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolQueueMinipoolEnqueued) ContractEventName() string {
	return RocketMinipoolQueueMinipoolEnqueuedEventName
}

// UnpackMinipoolEnqueuedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MinipoolEnqueued(address indexed minipool, bytes32 indexed queueId, uint256 time)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackMinipoolEnqueuedEvent(log *types.Log) (*RocketMinipoolQueueMinipoolEnqueued, error) {
	event := "MinipoolEnqueued"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolQueue.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolQueueMinipoolEnqueued)
	if len(log.Data) > 0 {
		if err := rocketMinipoolQueue.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolQueue.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// RocketMinipoolQueueMinipoolRemoved represents a MinipoolRemoved event raised by the RocketMinipoolQueue contract.
type RocketMinipoolQueueMinipoolRemoved struct {
	Minipool common.Address
	QueueId  [32]byte
	Time     *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolQueueMinipoolRemovedEventName = "MinipoolRemoved"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolQueueMinipoolRemoved) ContractEventName() string {
	return RocketMinipoolQueueMinipoolRemovedEventName
}

// UnpackMinipoolRemovedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MinipoolRemoved(address indexed minipool, bytes32 indexed queueId, uint256 time)
func (rocketMinipoolQueue *RocketMinipoolQueue) UnpackMinipoolRemovedEvent(log *types.Log) (*RocketMinipoolQueueMinipoolRemoved, error) {
	event := "MinipoolRemoved"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolQueue.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolQueueMinipoolRemoved)
	if len(log.Data) > 0 {
		if err := rocketMinipoolQueue.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolQueue.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}
