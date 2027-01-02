// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketminipoolbondreducer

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

// RocketMinipoolBondReducerMetaData contains all meta data concerning the RocketMinipoolBondReducer contract.
var RocketMinipoolBondReducerMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"minipool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"member\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"CancelReductionVoted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"minipool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ReductionCancelled\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipoolAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_newBondAmount\",\"type\":\"uint256\"}],\"name\":\"beginReduceBondAmount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipoolAddress\",\"type\":\"address\"}],\"name\":\"canReduceBondAmount\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipoolAddress\",\"type\":\"address\"}],\"name\":\"getLastBondReductionPrevNodeFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipoolAddress\",\"type\":\"address\"}],\"name\":\"getLastBondReductionPrevValue\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipoolAddress\",\"type\":\"address\"}],\"name\":\"getLastBondReductionTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipoolAddress\",\"type\":\"address\"}],\"name\":\"getReduceBondCancelled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipoolAddress\",\"type\":\"address\"}],\"name\":\"getReduceBondTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipoolAddress\",\"type\":\"address\"}],\"name\":\"getReduceBondValue\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reduceBondAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipoolAddress\",\"type\":\"address\"}],\"name\":\"voteCancelReduction\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "RocketMinipoolBondReducer",
}

// RocketMinipoolBondReducer is an auto generated Go binding around an Ethereum contract.
type RocketMinipoolBondReducer struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketMinipoolBondReducer) GetABI() abi.ABI {
	return c.abi
}

// NewRocketMinipoolBondReducer creates a new instance of RocketMinipoolBondReducer.
func NewRocketMinipoolBondReducer() *RocketMinipoolBondReducer {
	parsed, err := RocketMinipoolBondReducerMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketMinipoolBondReducer{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketMinipoolBondReducer) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketMinipoolBondReducer.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackBeginReduceBondAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9c0f9801.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function beginReduceBondAmount(address _minipoolAddress, uint256 _newBondAmount) returns()
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) PackBeginReduceBondAmount(minipoolAddress common.Address, newBondAmount *big.Int) []byte {
	enc, err := rocketMinipoolBondReducer.abi.Pack("beginReduceBondAmount", minipoolAddress, newBondAmount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBeginReduceBondAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9c0f9801.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function beginReduceBondAmount(address _minipoolAddress, uint256 _newBondAmount) returns()
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) TryPackBeginReduceBondAmount(minipoolAddress common.Address, newBondAmount *big.Int) ([]byte, error) {
	return rocketMinipoolBondReducer.abi.Pack("beginReduceBondAmount", minipoolAddress, newBondAmount)
}

// PackCanReduceBondAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x94d49334.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function canReduceBondAmount(address _minipoolAddress) view returns(bool)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) PackCanReduceBondAmount(minipoolAddress common.Address) []byte {
	enc, err := rocketMinipoolBondReducer.abi.Pack("canReduceBondAmount", minipoolAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCanReduceBondAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x94d49334.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function canReduceBondAmount(address _minipoolAddress) view returns(bool)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) TryPackCanReduceBondAmount(minipoolAddress common.Address) ([]byte, error) {
	return rocketMinipoolBondReducer.abi.Pack("canReduceBondAmount", minipoolAddress)
}

// UnpackCanReduceBondAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x94d49334.
//
// Solidity: function canReduceBondAmount(address _minipoolAddress) view returns(bool)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) UnpackCanReduceBondAmount(data []byte) (bool, error) {
	out, err := rocketMinipoolBondReducer.abi.Unpack("canReduceBondAmount", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetLastBondReductionPrevNodeFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x179e5279.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLastBondReductionPrevNodeFee(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) PackGetLastBondReductionPrevNodeFee(minipoolAddress common.Address) []byte {
	enc, err := rocketMinipoolBondReducer.abi.Pack("getLastBondReductionPrevNodeFee", minipoolAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLastBondReductionPrevNodeFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x179e5279.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLastBondReductionPrevNodeFee(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) TryPackGetLastBondReductionPrevNodeFee(minipoolAddress common.Address) ([]byte, error) {
	return rocketMinipoolBondReducer.abi.Pack("getLastBondReductionPrevNodeFee", minipoolAddress)
}

// UnpackGetLastBondReductionPrevNodeFee is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x179e5279.
//
// Solidity: function getLastBondReductionPrevNodeFee(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) UnpackGetLastBondReductionPrevNodeFee(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolBondReducer.abi.Unpack("getLastBondReductionPrevNodeFee", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLastBondReductionPrevValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x81037f20.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLastBondReductionPrevValue(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) PackGetLastBondReductionPrevValue(minipoolAddress common.Address) []byte {
	enc, err := rocketMinipoolBondReducer.abi.Pack("getLastBondReductionPrevValue", minipoolAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLastBondReductionPrevValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x81037f20.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLastBondReductionPrevValue(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) TryPackGetLastBondReductionPrevValue(minipoolAddress common.Address) ([]byte, error) {
	return rocketMinipoolBondReducer.abi.Pack("getLastBondReductionPrevValue", minipoolAddress)
}

// UnpackGetLastBondReductionPrevValue is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x81037f20.
//
// Solidity: function getLastBondReductionPrevValue(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) UnpackGetLastBondReductionPrevValue(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolBondReducer.abi.Unpack("getLastBondReductionPrevValue", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLastBondReductionTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x138f3d0d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLastBondReductionTime(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) PackGetLastBondReductionTime(minipoolAddress common.Address) []byte {
	enc, err := rocketMinipoolBondReducer.abi.Pack("getLastBondReductionTime", minipoolAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLastBondReductionTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x138f3d0d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLastBondReductionTime(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) TryPackGetLastBondReductionTime(minipoolAddress common.Address) ([]byte, error) {
	return rocketMinipoolBondReducer.abi.Pack("getLastBondReductionTime", minipoolAddress)
}

// UnpackGetLastBondReductionTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x138f3d0d.
//
// Solidity: function getLastBondReductionTime(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) UnpackGetLastBondReductionTime(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolBondReducer.abi.Unpack("getLastBondReductionTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetReduceBondCancelled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x46505530.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getReduceBondCancelled(address _minipoolAddress) view returns(bool)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) PackGetReduceBondCancelled(minipoolAddress common.Address) []byte {
	enc, err := rocketMinipoolBondReducer.abi.Pack("getReduceBondCancelled", minipoolAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetReduceBondCancelled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x46505530.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getReduceBondCancelled(address _minipoolAddress) view returns(bool)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) TryPackGetReduceBondCancelled(minipoolAddress common.Address) ([]byte, error) {
	return rocketMinipoolBondReducer.abi.Pack("getReduceBondCancelled", minipoolAddress)
}

// UnpackGetReduceBondCancelled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x46505530.
//
// Solidity: function getReduceBondCancelled(address _minipoolAddress) view returns(bool)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) UnpackGetReduceBondCancelled(data []byte) (bool, error) {
	out, err := rocketMinipoolBondReducer.abi.Unpack("getReduceBondCancelled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetReduceBondTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb3b4c656.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getReduceBondTime(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) PackGetReduceBondTime(minipoolAddress common.Address) []byte {
	enc, err := rocketMinipoolBondReducer.abi.Pack("getReduceBondTime", minipoolAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetReduceBondTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb3b4c656.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getReduceBondTime(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) TryPackGetReduceBondTime(minipoolAddress common.Address) ([]byte, error) {
	return rocketMinipoolBondReducer.abi.Pack("getReduceBondTime", minipoolAddress)
}

// UnpackGetReduceBondTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb3b4c656.
//
// Solidity: function getReduceBondTime(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) UnpackGetReduceBondTime(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolBondReducer.abi.Unpack("getReduceBondTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetReduceBondValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcb98f793.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getReduceBondValue(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) PackGetReduceBondValue(minipoolAddress common.Address) []byte {
	enc, err := rocketMinipoolBondReducer.abi.Pack("getReduceBondValue", minipoolAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetReduceBondValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcb98f793.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getReduceBondValue(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) TryPackGetReduceBondValue(minipoolAddress common.Address) ([]byte, error) {
	return rocketMinipoolBondReducer.abi.Pack("getReduceBondValue", minipoolAddress)
}

// UnpackGetReduceBondValue is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xcb98f793.
//
// Solidity: function getReduceBondValue(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) UnpackGetReduceBondValue(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolBondReducer.abi.Unpack("getReduceBondValue", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackReduceBondAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd191ea9c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function reduceBondAmount() returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) PackReduceBondAmount() []byte {
	enc, err := rocketMinipoolBondReducer.abi.Pack("reduceBondAmount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackReduceBondAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd191ea9c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function reduceBondAmount() returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) TryPackReduceBondAmount() ([]byte, error) {
	return rocketMinipoolBondReducer.abi.Pack("reduceBondAmount")
}

// UnpackReduceBondAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd191ea9c.
//
// Solidity: function reduceBondAmount() returns(uint256)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) UnpackReduceBondAmount(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolBondReducer.abi.Unpack("reduceBondAmount", data)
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
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) PackVersion() []byte {
	enc, err := rocketMinipoolBondReducer.abi.Pack("version")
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
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) TryPackVersion() ([]byte, error) {
	return rocketMinipoolBondReducer.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketMinipoolBondReducer.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackVoteCancelReduction is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x34f643b2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function voteCancelReduction(address _minipoolAddress) returns()
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) PackVoteCancelReduction(minipoolAddress common.Address) []byte {
	enc, err := rocketMinipoolBondReducer.abi.Pack("voteCancelReduction", minipoolAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVoteCancelReduction is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x34f643b2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function voteCancelReduction(address _minipoolAddress) returns()
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) TryPackVoteCancelReduction(minipoolAddress common.Address) ([]byte, error) {
	return rocketMinipoolBondReducer.abi.Pack("voteCancelReduction", minipoolAddress)
}

// RocketMinipoolBondReducerCancelReductionVoted represents a CancelReductionVoted event raised by the RocketMinipoolBondReducer contract.
type RocketMinipoolBondReducerCancelReductionVoted struct {
	Minipool common.Address
	Member   common.Address
	Time     *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolBondReducerCancelReductionVotedEventName = "CancelReductionVoted"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolBondReducerCancelReductionVoted) ContractEventName() string {
	return RocketMinipoolBondReducerCancelReductionVotedEventName
}

// UnpackCancelReductionVotedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event CancelReductionVoted(address indexed minipool, address indexed member, uint256 time)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) UnpackCancelReductionVotedEvent(log *types.Log) (*RocketMinipoolBondReducerCancelReductionVoted, error) {
	event := "CancelReductionVoted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolBondReducer.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolBondReducerCancelReductionVoted)
	if len(log.Data) > 0 {
		if err := rocketMinipoolBondReducer.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolBondReducer.abi.Events[event].Inputs {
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

// RocketMinipoolBondReducerReductionCancelled represents a ReductionCancelled event raised by the RocketMinipoolBondReducer contract.
type RocketMinipoolBondReducerReductionCancelled struct {
	Minipool common.Address
	Time     *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolBondReducerReductionCancelledEventName = "ReductionCancelled"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolBondReducerReductionCancelled) ContractEventName() string {
	return RocketMinipoolBondReducerReductionCancelledEventName
}

// UnpackReductionCancelledEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ReductionCancelled(address indexed minipool, uint256 time)
func (rocketMinipoolBondReducer *RocketMinipoolBondReducer) UnpackReductionCancelledEvent(log *types.Log) (*RocketMinipoolBondReducerReductionCancelled, error) {
	event := "ReductionCancelled"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolBondReducer.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolBondReducerReductionCancelled)
	if len(log.Data) > 0 {
		if err := rocketMinipoolBondReducer.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolBondReducer.abi.Events[event].Inputs {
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
