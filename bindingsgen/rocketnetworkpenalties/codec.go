// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketnetworkpenalties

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

// RocketNetworkPenaltiesMetaData contains all meta data concerning the RocketNetworkPenalties contract.
var RocketNetworkPenaltiesMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"minipool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"block\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"PenaltyApplied\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"minipool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"block\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"PenaltySubmitted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"minipool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"penalty\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"PenaltyUpdated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_block\",\"type\":\"uint256\"}],\"name\":\"executeUpdatePenalty\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCurrentMaxPenalty\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCurrentPenaltyRunningTotal\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipool\",\"type\":\"address\"}],\"name\":\"getPenaltyCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"_time\",\"type\":\"uint64\"}],\"name\":\"getPenaltyRunningTotalAtTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_block\",\"type\":\"uint256\"}],\"name\":\"getVoteCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_block\",\"type\":\"uint256\"}],\"name\":\"submitPenalty\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketNetworkPenalties",
}

// RocketNetworkPenalties is an auto generated Go binding around an Ethereum contract.
type RocketNetworkPenalties struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketNetworkPenalties) GetABI() abi.ABI {
	return c.abi
}

// NewRocketNetworkPenalties creates a new instance of RocketNetworkPenalties.
func NewRocketNetworkPenalties() *RocketNetworkPenalties {
	parsed, err := RocketNetworkPenaltiesMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketNetworkPenalties{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketNetworkPenalties) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketNetworkPenalties *RocketNetworkPenalties) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketNetworkPenalties.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackExecuteUpdatePenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb9ab7762.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function executeUpdatePenalty(address _minipool, uint256 _block) returns()
func (rocketNetworkPenalties *RocketNetworkPenalties) PackExecuteUpdatePenalty(minipool common.Address, block *big.Int) []byte {
	enc, err := rocketNetworkPenalties.abi.Pack("executeUpdatePenalty", minipool, block)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExecuteUpdatePenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb9ab7762.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function executeUpdatePenalty(address _minipool, uint256 _block) returns()
func (rocketNetworkPenalties *RocketNetworkPenalties) TryPackExecuteUpdatePenalty(minipool common.Address, block *big.Int) ([]byte, error) {
	return rocketNetworkPenalties.abi.Pack("executeUpdatePenalty", minipool, block)
}

// PackGetCurrentMaxPenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8100eb0e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCurrentMaxPenalty() view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) PackGetCurrentMaxPenalty() []byte {
	enc, err := rocketNetworkPenalties.abi.Pack("getCurrentMaxPenalty")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetCurrentMaxPenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8100eb0e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getCurrentMaxPenalty() view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) TryPackGetCurrentMaxPenalty() ([]byte, error) {
	return rocketNetworkPenalties.abi.Pack("getCurrentMaxPenalty")
}

// UnpackGetCurrentMaxPenalty is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8100eb0e.
//
// Solidity: function getCurrentMaxPenalty() view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) UnpackGetCurrentMaxPenalty(data []byte) (*big.Int, error) {
	out, err := rocketNetworkPenalties.abi.Unpack("getCurrentMaxPenalty", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetCurrentPenaltyRunningTotal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x51ba4c6a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCurrentPenaltyRunningTotal() view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) PackGetCurrentPenaltyRunningTotal() []byte {
	enc, err := rocketNetworkPenalties.abi.Pack("getCurrentPenaltyRunningTotal")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetCurrentPenaltyRunningTotal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x51ba4c6a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getCurrentPenaltyRunningTotal() view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) TryPackGetCurrentPenaltyRunningTotal() ([]byte, error) {
	return rocketNetworkPenalties.abi.Pack("getCurrentPenaltyRunningTotal")
}

// UnpackGetCurrentPenaltyRunningTotal is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x51ba4c6a.
//
// Solidity: function getCurrentPenaltyRunningTotal() view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) UnpackGetCurrentPenaltyRunningTotal(data []byte) (*big.Int, error) {
	out, err := rocketNetworkPenalties.abi.Unpack("getCurrentPenaltyRunningTotal", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPenaltyCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf8bfd151.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPenaltyCount(address _minipool) view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) PackGetPenaltyCount(minipool common.Address) []byte {
	enc, err := rocketNetworkPenalties.abi.Pack("getPenaltyCount", minipool)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPenaltyCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf8bfd151.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPenaltyCount(address _minipool) view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) TryPackGetPenaltyCount(minipool common.Address) ([]byte, error) {
	return rocketNetworkPenalties.abi.Pack("getPenaltyCount", minipool)
}

// UnpackGetPenaltyCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf8bfd151.
//
// Solidity: function getPenaltyCount(address _minipool) view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) UnpackGetPenaltyCount(data []byte) (*big.Int, error) {
	out, err := rocketNetworkPenalties.abi.Unpack("getPenaltyCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPenaltyRunningTotalAtTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcb1f589d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPenaltyRunningTotalAtTime(uint64 _time) view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) PackGetPenaltyRunningTotalAtTime(time uint64) []byte {
	enc, err := rocketNetworkPenalties.abi.Pack("getPenaltyRunningTotalAtTime", time)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPenaltyRunningTotalAtTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcb1f589d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPenaltyRunningTotalAtTime(uint64 _time) view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) TryPackGetPenaltyRunningTotalAtTime(time uint64) ([]byte, error) {
	return rocketNetworkPenalties.abi.Pack("getPenaltyRunningTotalAtTime", time)
}

// UnpackGetPenaltyRunningTotalAtTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xcb1f589d.
//
// Solidity: function getPenaltyRunningTotalAtTime(uint64 _time) view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) UnpackGetPenaltyRunningTotalAtTime(data []byte) (*big.Int, error) {
	out, err := rocketNetworkPenalties.abi.Unpack("getPenaltyRunningTotalAtTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVoteCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x25b6bec7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVoteCount(address _minipool, uint256 _block) view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) PackGetVoteCount(minipool common.Address, block *big.Int) []byte {
	enc, err := rocketNetworkPenalties.abi.Pack("getVoteCount", minipool, block)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVoteCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x25b6bec7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVoteCount(address _minipool, uint256 _block) view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) TryPackGetVoteCount(minipool common.Address, block *big.Int) ([]byte, error) {
	return rocketNetworkPenalties.abi.Pack("getVoteCount", minipool, block)
}

// UnpackGetVoteCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x25b6bec7.
//
// Solidity: function getVoteCount(address _minipool, uint256 _block) view returns(uint256)
func (rocketNetworkPenalties *RocketNetworkPenalties) UnpackGetVoteCount(data []byte) (*big.Int, error) {
	out, err := rocketNetworkPenalties.abi.Unpack("getVoteCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackSubmitPenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6e29ce20.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function submitPenalty(address _minipool, uint256 _block) returns()
func (rocketNetworkPenalties *RocketNetworkPenalties) PackSubmitPenalty(minipool common.Address, block *big.Int) []byte {
	enc, err := rocketNetworkPenalties.abi.Pack("submitPenalty", minipool, block)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSubmitPenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6e29ce20.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function submitPenalty(address _minipool, uint256 _block) returns()
func (rocketNetworkPenalties *RocketNetworkPenalties) TryPackSubmitPenalty(minipool common.Address, block *big.Int) ([]byte, error) {
	return rocketNetworkPenalties.abi.Pack("submitPenalty", minipool, block)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkPenalties *RocketNetworkPenalties) PackVersion() []byte {
	enc, err := rocketNetworkPenalties.abi.Pack("version")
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
func (rocketNetworkPenalties *RocketNetworkPenalties) TryPackVersion() ([]byte, error) {
	return rocketNetworkPenalties.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkPenalties *RocketNetworkPenalties) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketNetworkPenalties.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketNetworkPenaltiesPenaltyApplied represents a PenaltyApplied event raised by the RocketNetworkPenalties contract.
type RocketNetworkPenaltiesPenaltyApplied struct {
	Minipool common.Address
	Block    *big.Int
	Time     *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const RocketNetworkPenaltiesPenaltyAppliedEventName = "PenaltyApplied"

// ContractEventName returns the user-defined event name.
func (RocketNetworkPenaltiesPenaltyApplied) ContractEventName() string {
	return RocketNetworkPenaltiesPenaltyAppliedEventName
}

// UnpackPenaltyAppliedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event PenaltyApplied(address indexed minipool, uint256 block, uint256 time)
func (rocketNetworkPenalties *RocketNetworkPenalties) UnpackPenaltyAppliedEvent(log *types.Log) (*RocketNetworkPenaltiesPenaltyApplied, error) {
	event := "PenaltyApplied"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNetworkPenalties.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNetworkPenaltiesPenaltyApplied)
	if len(log.Data) > 0 {
		if err := rocketNetworkPenalties.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNetworkPenalties.abi.Events[event].Inputs {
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

// RocketNetworkPenaltiesPenaltySubmitted represents a PenaltySubmitted event raised by the RocketNetworkPenalties contract.
type RocketNetworkPenaltiesPenaltySubmitted struct {
	From     common.Address
	Minipool common.Address
	Block    *big.Int
	Time     *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const RocketNetworkPenaltiesPenaltySubmittedEventName = "PenaltySubmitted"

// ContractEventName returns the user-defined event name.
func (RocketNetworkPenaltiesPenaltySubmitted) ContractEventName() string {
	return RocketNetworkPenaltiesPenaltySubmittedEventName
}

// UnpackPenaltySubmittedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event PenaltySubmitted(address indexed from, address indexed minipool, uint256 block, uint256 time)
func (rocketNetworkPenalties *RocketNetworkPenalties) UnpackPenaltySubmittedEvent(log *types.Log) (*RocketNetworkPenaltiesPenaltySubmitted, error) {
	event := "PenaltySubmitted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNetworkPenalties.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNetworkPenaltiesPenaltySubmitted)
	if len(log.Data) > 0 {
		if err := rocketNetworkPenalties.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNetworkPenalties.abi.Events[event].Inputs {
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

// RocketNetworkPenaltiesPenaltyUpdated represents a PenaltyUpdated event raised by the RocketNetworkPenalties contract.
type RocketNetworkPenaltiesPenaltyUpdated struct {
	Minipool common.Address
	Penalty  *big.Int
	Time     *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const RocketNetworkPenaltiesPenaltyUpdatedEventName = "PenaltyUpdated"

// ContractEventName returns the user-defined event name.
func (RocketNetworkPenaltiesPenaltyUpdated) ContractEventName() string {
	return RocketNetworkPenaltiesPenaltyUpdatedEventName
}

// UnpackPenaltyUpdatedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event PenaltyUpdated(address indexed minipool, uint256 penalty, uint256 time)
func (rocketNetworkPenalties *RocketNetworkPenalties) UnpackPenaltyUpdatedEvent(log *types.Log) (*RocketNetworkPenaltiesPenaltyUpdated, error) {
	event := "PenaltyUpdated"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNetworkPenalties.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNetworkPenaltiesPenaltyUpdated)
	if len(log.Data) > 0 {
		if err := rocketNetworkPenalties.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNetworkPenalties.abi.Events[event].Inputs {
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
