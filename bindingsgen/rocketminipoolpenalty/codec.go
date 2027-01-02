// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketminipoolpenalty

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

// RocketMinipoolPenaltyMetaData contains all meta data concerning the RocketMinipoolPenalty contract.
var RocketMinipoolPenaltyMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rate\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MaxPenaltyRateUpdated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"getMaxPenaltyRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipoolAddress\",\"type\":\"address\"}],\"name\":\"getPenaltyRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_rate\",\"type\":\"uint256\"}],\"name\":\"setMaxPenaltyRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_minipoolAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_rate\",\"type\":\"uint256\"}],\"name\":\"setPenaltyRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketMinipoolPenalty",
}

// RocketMinipoolPenalty is an auto generated Go binding around an Ethereum contract.
type RocketMinipoolPenalty struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketMinipoolPenalty) GetABI() abi.ABI {
	return c.abi
}

// NewRocketMinipoolPenalty creates a new instance of RocketMinipoolPenalty.
func NewRocketMinipoolPenalty() *RocketMinipoolPenalty {
	parsed, err := RocketMinipoolPenaltyMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketMinipoolPenalty{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketMinipoolPenalty) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketMinipoolPenalty *RocketMinipoolPenalty) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketMinipoolPenalty.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetMaxPenaltyRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0342f30c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMaxPenaltyRate() view returns(uint256)
func (rocketMinipoolPenalty *RocketMinipoolPenalty) PackGetMaxPenaltyRate() []byte {
	enc, err := rocketMinipoolPenalty.abi.Pack("getMaxPenaltyRate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMaxPenaltyRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0342f30c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMaxPenaltyRate() view returns(uint256)
func (rocketMinipoolPenalty *RocketMinipoolPenalty) TryPackGetMaxPenaltyRate() ([]byte, error) {
	return rocketMinipoolPenalty.abi.Pack("getMaxPenaltyRate")
}

// UnpackGetMaxPenaltyRate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0342f30c.
//
// Solidity: function getMaxPenaltyRate() view returns(uint256)
func (rocketMinipoolPenalty *RocketMinipoolPenalty) UnpackGetMaxPenaltyRate(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolPenalty.abi.Unpack("getMaxPenaltyRate", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPenaltyRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa1e8487d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPenaltyRate(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolPenalty *RocketMinipoolPenalty) PackGetPenaltyRate(minipoolAddress common.Address) []byte {
	enc, err := rocketMinipoolPenalty.abi.Pack("getPenaltyRate", minipoolAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPenaltyRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa1e8487d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPenaltyRate(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolPenalty *RocketMinipoolPenalty) TryPackGetPenaltyRate(minipoolAddress common.Address) ([]byte, error) {
	return rocketMinipoolPenalty.abi.Pack("getPenaltyRate", minipoolAddress)
}

// UnpackGetPenaltyRate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa1e8487d.
//
// Solidity: function getPenaltyRate(address _minipoolAddress) view returns(uint256)
func (rocketMinipoolPenalty *RocketMinipoolPenalty) UnpackGetPenaltyRate(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolPenalty.abi.Unpack("getPenaltyRate", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackSetMaxPenaltyRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9d8ab73.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setMaxPenaltyRate(uint256 _rate) returns()
func (rocketMinipoolPenalty *RocketMinipoolPenalty) PackSetMaxPenaltyRate(rate *big.Int) []byte {
	enc, err := rocketMinipoolPenalty.abi.Pack("setMaxPenaltyRate", rate)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetMaxPenaltyRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9d8ab73.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setMaxPenaltyRate(uint256 _rate) returns()
func (rocketMinipoolPenalty *RocketMinipoolPenalty) TryPackSetMaxPenaltyRate(rate *big.Int) ([]byte, error) {
	return rocketMinipoolPenalty.abi.Pack("setMaxPenaltyRate", rate)
}

// PackSetPenaltyRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa889458e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setPenaltyRate(address _minipoolAddress, uint256 _rate) returns()
func (rocketMinipoolPenalty *RocketMinipoolPenalty) PackSetPenaltyRate(minipoolAddress common.Address, rate *big.Int) []byte {
	enc, err := rocketMinipoolPenalty.abi.Pack("setPenaltyRate", minipoolAddress, rate)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetPenaltyRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa889458e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setPenaltyRate(address _minipoolAddress, uint256 _rate) returns()
func (rocketMinipoolPenalty *RocketMinipoolPenalty) TryPackSetPenaltyRate(minipoolAddress common.Address, rate *big.Int) ([]byte, error) {
	return rocketMinipoolPenalty.abi.Pack("setPenaltyRate", minipoolAddress, rate)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketMinipoolPenalty *RocketMinipoolPenalty) PackVersion() []byte {
	enc, err := rocketMinipoolPenalty.abi.Pack("version")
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
func (rocketMinipoolPenalty *RocketMinipoolPenalty) TryPackVersion() ([]byte, error) {
	return rocketMinipoolPenalty.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketMinipoolPenalty *RocketMinipoolPenalty) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketMinipoolPenalty.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketMinipoolPenaltyMaxPenaltyRateUpdated represents a MaxPenaltyRateUpdated event raised by the RocketMinipoolPenalty contract.
type RocketMinipoolPenaltyMaxPenaltyRateUpdated struct {
	Rate *big.Int
	Time *big.Int
	Raw  *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolPenaltyMaxPenaltyRateUpdatedEventName = "MaxPenaltyRateUpdated"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolPenaltyMaxPenaltyRateUpdated) ContractEventName() string {
	return RocketMinipoolPenaltyMaxPenaltyRateUpdatedEventName
}

// UnpackMaxPenaltyRateUpdatedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MaxPenaltyRateUpdated(uint256 rate, uint256 time)
func (rocketMinipoolPenalty *RocketMinipoolPenalty) UnpackMaxPenaltyRateUpdatedEvent(log *types.Log) (*RocketMinipoolPenaltyMaxPenaltyRateUpdated, error) {
	event := "MaxPenaltyRateUpdated"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolPenalty.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolPenaltyMaxPenaltyRateUpdated)
	if len(log.Data) > 0 {
		if err := rocketMinipoolPenalty.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolPenalty.abi.Events[event].Inputs {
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
