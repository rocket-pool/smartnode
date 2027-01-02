// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketmegapoolpenalties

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

// RocketMegapoolPenaltiesMetaData contains all meta data concerning the RocketMegapoolPenalties contract.
var RocketMegapoolPenaltiesMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"megapool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"block\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"PenaltyApplied\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"megapool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"block\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"PenaltySubmitted\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_megapool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_block\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"executePenalty\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCurrentMaxPenalty\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCurrentPenaltyRunningTotal\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"_time\",\"type\":\"uint64\"}],\"name\":\"getPenaltyRunningTotalAtTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_megapool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_block\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"getVoteCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_megapool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_block\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"penalise\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketMegapoolPenalties",
}

// RocketMegapoolPenalties is an auto generated Go binding around an Ethereum contract.
type RocketMegapoolPenalties struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketMegapoolPenalties) GetABI() abi.ABI {
	return c.abi
}

// NewRocketMegapoolPenalties creates a new instance of RocketMegapoolPenalties.
func NewRocketMegapoolPenalties() *RocketMegapoolPenalties {
	parsed, err := RocketMegapoolPenaltiesMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketMegapoolPenalties{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketMegapoolPenalties) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketMegapoolPenalties *RocketMegapoolPenalties) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketMegapoolPenalties.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackExecutePenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb22ba717.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function executePenalty(address _megapool, uint256 _block, uint256 _amount) returns()
func (rocketMegapoolPenalties *RocketMegapoolPenalties) PackExecutePenalty(megapool common.Address, block *big.Int, amount *big.Int) []byte {
	enc, err := rocketMegapoolPenalties.abi.Pack("executePenalty", megapool, block, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExecutePenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb22ba717.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function executePenalty(address _megapool, uint256 _block, uint256 _amount) returns()
func (rocketMegapoolPenalties *RocketMegapoolPenalties) TryPackExecutePenalty(megapool common.Address, block *big.Int, amount *big.Int) ([]byte, error) {
	return rocketMegapoolPenalties.abi.Pack("executePenalty", megapool, block, amount)
}

// PackGetCurrentMaxPenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8100eb0e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCurrentMaxPenalty() view returns(uint256)
func (rocketMegapoolPenalties *RocketMegapoolPenalties) PackGetCurrentMaxPenalty() []byte {
	enc, err := rocketMegapoolPenalties.abi.Pack("getCurrentMaxPenalty")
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
func (rocketMegapoolPenalties *RocketMegapoolPenalties) TryPackGetCurrentMaxPenalty() ([]byte, error) {
	return rocketMegapoolPenalties.abi.Pack("getCurrentMaxPenalty")
}

// UnpackGetCurrentMaxPenalty is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8100eb0e.
//
// Solidity: function getCurrentMaxPenalty() view returns(uint256)
func (rocketMegapoolPenalties *RocketMegapoolPenalties) UnpackGetCurrentMaxPenalty(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolPenalties.abi.Unpack("getCurrentMaxPenalty", data)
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
func (rocketMegapoolPenalties *RocketMegapoolPenalties) PackGetCurrentPenaltyRunningTotal() []byte {
	enc, err := rocketMegapoolPenalties.abi.Pack("getCurrentPenaltyRunningTotal")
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
func (rocketMegapoolPenalties *RocketMegapoolPenalties) TryPackGetCurrentPenaltyRunningTotal() ([]byte, error) {
	return rocketMegapoolPenalties.abi.Pack("getCurrentPenaltyRunningTotal")
}

// UnpackGetCurrentPenaltyRunningTotal is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x51ba4c6a.
//
// Solidity: function getCurrentPenaltyRunningTotal() view returns(uint256)
func (rocketMegapoolPenalties *RocketMegapoolPenalties) UnpackGetCurrentPenaltyRunningTotal(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolPenalties.abi.Unpack("getCurrentPenaltyRunningTotal", data)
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
func (rocketMegapoolPenalties *RocketMegapoolPenalties) PackGetPenaltyRunningTotalAtTime(time uint64) []byte {
	enc, err := rocketMegapoolPenalties.abi.Pack("getPenaltyRunningTotalAtTime", time)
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
func (rocketMegapoolPenalties *RocketMegapoolPenalties) TryPackGetPenaltyRunningTotalAtTime(time uint64) ([]byte, error) {
	return rocketMegapoolPenalties.abi.Pack("getPenaltyRunningTotalAtTime", time)
}

// UnpackGetPenaltyRunningTotalAtTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xcb1f589d.
//
// Solidity: function getPenaltyRunningTotalAtTime(uint64 _time) view returns(uint256)
func (rocketMegapoolPenalties *RocketMegapoolPenalties) UnpackGetPenaltyRunningTotalAtTime(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolPenalties.abi.Unpack("getPenaltyRunningTotalAtTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVoteCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xaa9ebdf3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVoteCount(address _megapool, uint256 _block, uint256 _amount) view returns(uint256)
func (rocketMegapoolPenalties *RocketMegapoolPenalties) PackGetVoteCount(megapool common.Address, block *big.Int, amount *big.Int) []byte {
	enc, err := rocketMegapoolPenalties.abi.Pack("getVoteCount", megapool, block, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVoteCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xaa9ebdf3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVoteCount(address _megapool, uint256 _block, uint256 _amount) view returns(uint256)
func (rocketMegapoolPenalties *RocketMegapoolPenalties) TryPackGetVoteCount(megapool common.Address, block *big.Int, amount *big.Int) ([]byte, error) {
	return rocketMegapoolPenalties.abi.Pack("getVoteCount", megapool, block, amount)
}

// UnpackGetVoteCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xaa9ebdf3.
//
// Solidity: function getVoteCount(address _megapool, uint256 _block, uint256 _amount) view returns(uint256)
func (rocketMegapoolPenalties *RocketMegapoolPenalties) UnpackGetVoteCount(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolPenalties.abi.Unpack("getVoteCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackPenalise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1c635e40.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function penalise(address _megapool, uint256 _block, uint256 _amount) returns()
func (rocketMegapoolPenalties *RocketMegapoolPenalties) PackPenalise(megapool common.Address, block *big.Int, amount *big.Int) []byte {
	enc, err := rocketMegapoolPenalties.abi.Pack("penalise", megapool, block, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPenalise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1c635e40.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function penalise(address _megapool, uint256 _block, uint256 _amount) returns()
func (rocketMegapoolPenalties *RocketMegapoolPenalties) TryPackPenalise(megapool common.Address, block *big.Int, amount *big.Int) ([]byte, error) {
	return rocketMegapoolPenalties.abi.Pack("penalise", megapool, block, amount)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketMegapoolPenalties *RocketMegapoolPenalties) PackVersion() []byte {
	enc, err := rocketMegapoolPenalties.abi.Pack("version")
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
func (rocketMegapoolPenalties *RocketMegapoolPenalties) TryPackVersion() ([]byte, error) {
	return rocketMegapoolPenalties.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketMegapoolPenalties *RocketMegapoolPenalties) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketMegapoolPenalties.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketMegapoolPenaltiesPenaltyApplied represents a PenaltyApplied event raised by the RocketMegapoolPenalties contract.
type RocketMegapoolPenaltiesPenaltyApplied struct {
	Megapool common.Address
	Block    *big.Int
	Amount   *big.Int
	Time     *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolPenaltiesPenaltyAppliedEventName = "PenaltyApplied"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolPenaltiesPenaltyApplied) ContractEventName() string {
	return RocketMegapoolPenaltiesPenaltyAppliedEventName
}

// UnpackPenaltyAppliedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event PenaltyApplied(address indexed megapool, uint256 block, uint256 amount, uint256 time)
func (rocketMegapoolPenalties *RocketMegapoolPenalties) UnpackPenaltyAppliedEvent(log *types.Log) (*RocketMegapoolPenaltiesPenaltyApplied, error) {
	event := "PenaltyApplied"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolPenalties.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolPenaltiesPenaltyApplied)
	if len(log.Data) > 0 {
		if err := rocketMegapoolPenalties.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolPenalties.abi.Events[event].Inputs {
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

// RocketMegapoolPenaltiesPenaltySubmitted represents a PenaltySubmitted event raised by the RocketMegapoolPenalties contract.
type RocketMegapoolPenaltiesPenaltySubmitted struct {
	From     common.Address
	Megapool common.Address
	Block    *big.Int
	Amount   *big.Int
	Time     *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolPenaltiesPenaltySubmittedEventName = "PenaltySubmitted"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolPenaltiesPenaltySubmitted) ContractEventName() string {
	return RocketMegapoolPenaltiesPenaltySubmittedEventName
}

// UnpackPenaltySubmittedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event PenaltySubmitted(address indexed from, address megapool, uint256 block, uint256 amount, uint256 time)
func (rocketMegapoolPenalties *RocketMegapoolPenalties) UnpackPenaltySubmittedEvent(log *types.Log) (*RocketMegapoolPenaltiesPenaltySubmitted, error) {
	event := "PenaltySubmitted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolPenalties.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolPenaltiesPenaltySubmitted)
	if len(log.Data) > 0 {
		if err := rocketMegapoolPenalties.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolPenalties.abi.Events[event].Inputs {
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
