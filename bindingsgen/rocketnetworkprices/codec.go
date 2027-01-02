// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketnetworkprices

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

// RocketNetworkPricesMetaData contains all meta data concerning the RocketNetworkPrices contract.
var RocketNetworkPricesMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"block\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"slotTimestamp\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rplPrice\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"PricesSubmitted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"block\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"slotTimestamp\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rplPrice\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"PricesUpdated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_block\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_slotTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_rplPrice\",\"type\":\"uint256\"}],\"name\":\"executeUpdatePrices\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPricesBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRPLPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_block\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_slotTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_rplPrice\",\"type\":\"uint256\"}],\"name\":\"submitPrices\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketNetworkPrices",
}

// RocketNetworkPrices is an auto generated Go binding around an Ethereum contract.
type RocketNetworkPrices struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketNetworkPrices) GetABI() abi.ABI {
	return c.abi
}

// NewRocketNetworkPrices creates a new instance of RocketNetworkPrices.
func NewRocketNetworkPrices() *RocketNetworkPrices {
	parsed, err := RocketNetworkPricesMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketNetworkPrices{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketNetworkPrices) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketNetworkPrices *RocketNetworkPrices) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketNetworkPrices.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackExecuteUpdatePrices is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf75d7ab6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function executeUpdatePrices(uint256 _block, uint256 _slotTimestamp, uint256 _rplPrice) returns()
func (rocketNetworkPrices *RocketNetworkPrices) PackExecuteUpdatePrices(block *big.Int, slotTimestamp *big.Int, rplPrice *big.Int) []byte {
	enc, err := rocketNetworkPrices.abi.Pack("executeUpdatePrices", block, slotTimestamp, rplPrice)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExecuteUpdatePrices is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf75d7ab6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function executeUpdatePrices(uint256 _block, uint256 _slotTimestamp, uint256 _rplPrice) returns()
func (rocketNetworkPrices *RocketNetworkPrices) TryPackExecuteUpdatePrices(block *big.Int, slotTimestamp *big.Int, rplPrice *big.Int) ([]byte, error) {
	return rocketNetworkPrices.abi.Pack("executeUpdatePrices", block, slotTimestamp, rplPrice)
}

// PackGetPricesBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0fe40bcd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPricesBlock() view returns(uint256)
func (rocketNetworkPrices *RocketNetworkPrices) PackGetPricesBlock() []byte {
	enc, err := rocketNetworkPrices.abi.Pack("getPricesBlock")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPricesBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0fe40bcd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPricesBlock() view returns(uint256)
func (rocketNetworkPrices *RocketNetworkPrices) TryPackGetPricesBlock() ([]byte, error) {
	return rocketNetworkPrices.abi.Pack("getPricesBlock")
}

// UnpackGetPricesBlock is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0fe40bcd.
//
// Solidity: function getPricesBlock() view returns(uint256)
func (rocketNetworkPrices *RocketNetworkPrices) UnpackGetPricesBlock(data []byte) (*big.Int, error) {
	out, err := rocketNetworkPrices.abi.Unpack("getPricesBlock", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRPLPrice is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x724d4a09.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRPLPrice() view returns(uint256)
func (rocketNetworkPrices *RocketNetworkPrices) PackGetRPLPrice() []byte {
	enc, err := rocketNetworkPrices.abi.Pack("getRPLPrice")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRPLPrice is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x724d4a09.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRPLPrice() view returns(uint256)
func (rocketNetworkPrices *RocketNetworkPrices) TryPackGetRPLPrice() ([]byte, error) {
	return rocketNetworkPrices.abi.Pack("getRPLPrice")
}

// UnpackGetRPLPrice is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x724d4a09.
//
// Solidity: function getRPLPrice() view returns(uint256)
func (rocketNetworkPrices *RocketNetworkPrices) UnpackGetRPLPrice(data []byte) (*big.Int, error) {
	out, err := rocketNetworkPrices.abi.Unpack("getRPLPrice", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackSubmitPrices is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xba214c3c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function submitPrices(uint256 _block, uint256 _slotTimestamp, uint256 _rplPrice) returns()
func (rocketNetworkPrices *RocketNetworkPrices) PackSubmitPrices(block *big.Int, slotTimestamp *big.Int, rplPrice *big.Int) []byte {
	enc, err := rocketNetworkPrices.abi.Pack("submitPrices", block, slotTimestamp, rplPrice)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSubmitPrices is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xba214c3c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function submitPrices(uint256 _block, uint256 _slotTimestamp, uint256 _rplPrice) returns()
func (rocketNetworkPrices *RocketNetworkPrices) TryPackSubmitPrices(block *big.Int, slotTimestamp *big.Int, rplPrice *big.Int) ([]byte, error) {
	return rocketNetworkPrices.abi.Pack("submitPrices", block, slotTimestamp, rplPrice)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkPrices *RocketNetworkPrices) PackVersion() []byte {
	enc, err := rocketNetworkPrices.abi.Pack("version")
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
func (rocketNetworkPrices *RocketNetworkPrices) TryPackVersion() ([]byte, error) {
	return rocketNetworkPrices.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkPrices *RocketNetworkPrices) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketNetworkPrices.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketNetworkPricesPricesSubmitted represents a PricesSubmitted event raised by the RocketNetworkPrices contract.
type RocketNetworkPricesPricesSubmitted struct {
	From          common.Address
	Block         *big.Int
	SlotTimestamp *big.Int
	RplPrice      *big.Int
	Time          *big.Int
	Raw           *types.Log // Blockchain specific contextual infos
}

const RocketNetworkPricesPricesSubmittedEventName = "PricesSubmitted"

// ContractEventName returns the user-defined event name.
func (RocketNetworkPricesPricesSubmitted) ContractEventName() string {
	return RocketNetworkPricesPricesSubmittedEventName
}

// UnpackPricesSubmittedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event PricesSubmitted(address indexed from, uint256 block, uint256 slotTimestamp, uint256 rplPrice, uint256 time)
func (rocketNetworkPrices *RocketNetworkPrices) UnpackPricesSubmittedEvent(log *types.Log) (*RocketNetworkPricesPricesSubmitted, error) {
	event := "PricesSubmitted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNetworkPrices.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNetworkPricesPricesSubmitted)
	if len(log.Data) > 0 {
		if err := rocketNetworkPrices.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNetworkPrices.abi.Events[event].Inputs {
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

// RocketNetworkPricesPricesUpdated represents a PricesUpdated event raised by the RocketNetworkPrices contract.
type RocketNetworkPricesPricesUpdated struct {
	Block         *big.Int
	SlotTimestamp *big.Int
	RplPrice      *big.Int
	Time          *big.Int
	Raw           *types.Log // Blockchain specific contextual infos
}

const RocketNetworkPricesPricesUpdatedEventName = "PricesUpdated"

// ContractEventName returns the user-defined event name.
func (RocketNetworkPricesPricesUpdated) ContractEventName() string {
	return RocketNetworkPricesPricesUpdatedEventName
}

// UnpackPricesUpdatedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event PricesUpdated(uint256 indexed block, uint256 slotTimestamp, uint256 rplPrice, uint256 time)
func (rocketNetworkPrices *RocketNetworkPrices) UnpackPricesUpdatedEvent(log *types.Log) (*RocketNetworkPricesPricesUpdated, error) {
	event := "PricesUpdated"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNetworkPrices.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNetworkPricesPricesUpdated)
	if len(log.Data) > 0 {
		if err := rocketNetworkPrices.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNetworkPrices.abi.Events[event].Inputs {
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
