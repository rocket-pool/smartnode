// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketnetworkbalances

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

// RocketNetworkBalancesMetaData contains all meta data concerning the RocketNetworkBalances contract.
var RocketNetworkBalancesMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"block\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"slotTimestamp\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalEth\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"stakingEth\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rethSupply\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"}],\"name\":\"BalancesSubmitted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"block\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"slotTimestamp\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalEth\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"stakingEth\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rethSupply\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"}],\"name\":\"BalancesUpdated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_block\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_slotTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_totalEth\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_stakingEth\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_rethSupply\",\"type\":\"uint256\"}],\"name\":\"executeUpdateBalances\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBalancesBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBalancesTimestamp\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getETHUtilizationRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getStakingETHBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalETHBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalRETHSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_block\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_slotTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_totalEth\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_stakingEth\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_rethSupply\",\"type\":\"uint256\"}],\"name\":\"submitBalances\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketNetworkBalances",
}

// RocketNetworkBalances is an auto generated Go binding around an Ethereum contract.
type RocketNetworkBalances struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketNetworkBalances) GetABI() abi.ABI {
	return c.abi
}

// NewRocketNetworkBalances creates a new instance of RocketNetworkBalances.
func NewRocketNetworkBalances() *RocketNetworkBalances {
	parsed, err := RocketNetworkBalancesMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketNetworkBalances{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketNetworkBalances) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketNetworkBalances *RocketNetworkBalances) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketNetworkBalances.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackExecuteUpdateBalances is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x89c51c7c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function executeUpdateBalances(uint256 _block, uint256 _slotTimestamp, uint256 _totalEth, uint256 _stakingEth, uint256 _rethSupply) returns()
func (rocketNetworkBalances *RocketNetworkBalances) PackExecuteUpdateBalances(block *big.Int, slotTimestamp *big.Int, totalEth *big.Int, stakingEth *big.Int, rethSupply *big.Int) []byte {
	enc, err := rocketNetworkBalances.abi.Pack("executeUpdateBalances", block, slotTimestamp, totalEth, stakingEth, rethSupply)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExecuteUpdateBalances is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x89c51c7c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function executeUpdateBalances(uint256 _block, uint256 _slotTimestamp, uint256 _totalEth, uint256 _stakingEth, uint256 _rethSupply) returns()
func (rocketNetworkBalances *RocketNetworkBalances) TryPackExecuteUpdateBalances(block *big.Int, slotTimestamp *big.Int, totalEth *big.Int, stakingEth *big.Int, rethSupply *big.Int) ([]byte, error) {
	return rocketNetworkBalances.abi.Pack("executeUpdateBalances", block, slotTimestamp, totalEth, stakingEth, rethSupply)
}

// PackGetBalancesBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9100c13d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getBalancesBlock() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) PackGetBalancesBlock() []byte {
	enc, err := rocketNetworkBalances.abi.Pack("getBalancesBlock")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetBalancesBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9100c13d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getBalancesBlock() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) TryPackGetBalancesBlock() ([]byte, error) {
	return rocketNetworkBalances.abi.Pack("getBalancesBlock")
}

// UnpackGetBalancesBlock is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9100c13d.
//
// Solidity: function getBalancesBlock() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) UnpackGetBalancesBlock(data []byte) (*big.Int, error) {
	out, err := rocketNetworkBalances.abi.Unpack("getBalancesBlock", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetBalancesTimestamp is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8e0ebd87.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getBalancesTimestamp() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) PackGetBalancesTimestamp() []byte {
	enc, err := rocketNetworkBalances.abi.Pack("getBalancesTimestamp")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetBalancesTimestamp is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8e0ebd87.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getBalancesTimestamp() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) TryPackGetBalancesTimestamp() ([]byte, error) {
	return rocketNetworkBalances.abi.Pack("getBalancesTimestamp")
}

// UnpackGetBalancesTimestamp is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8e0ebd87.
//
// Solidity: function getBalancesTimestamp() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) UnpackGetBalancesTimestamp(data []byte) (*big.Int, error) {
	out, err := rocketNetworkBalances.abi.Unpack("getBalancesTimestamp", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetETHUtilizationRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9dba66af.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getETHUtilizationRate() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) PackGetETHUtilizationRate() []byte {
	enc, err := rocketNetworkBalances.abi.Pack("getETHUtilizationRate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetETHUtilizationRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9dba66af.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getETHUtilizationRate() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) TryPackGetETHUtilizationRate() ([]byte, error) {
	return rocketNetworkBalances.abi.Pack("getETHUtilizationRate")
}

// UnpackGetETHUtilizationRate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9dba66af.
//
// Solidity: function getETHUtilizationRate() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) UnpackGetETHUtilizationRate(data []byte) (*big.Int, error) {
	out, err := rocketNetworkBalances.abi.Unpack("getETHUtilizationRate", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetStakingETHBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf1eda634.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getStakingETHBalance() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) PackGetStakingETHBalance() []byte {
	enc, err := rocketNetworkBalances.abi.Pack("getStakingETHBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetStakingETHBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf1eda634.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getStakingETHBalance() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) TryPackGetStakingETHBalance() ([]byte, error) {
	return rocketNetworkBalances.abi.Pack("getStakingETHBalance")
}

// UnpackGetStakingETHBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf1eda634.
//
// Solidity: function getStakingETHBalance() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) UnpackGetStakingETHBalance(data []byte) (*big.Int, error) {
	out, err := rocketNetworkBalances.abi.Unpack("getStakingETHBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetTotalETHBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x964d042c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTotalETHBalance() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) PackGetTotalETHBalance() []byte {
	enc, err := rocketNetworkBalances.abi.Pack("getTotalETHBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTotalETHBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x964d042c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTotalETHBalance() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) TryPackGetTotalETHBalance() ([]byte, error) {
	return rocketNetworkBalances.abi.Pack("getTotalETHBalance")
}

// UnpackGetTotalETHBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x964d042c.
//
// Solidity: function getTotalETHBalance() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) UnpackGetTotalETHBalance(data []byte) (*big.Int, error) {
	out, err := rocketNetworkBalances.abi.Unpack("getTotalETHBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetTotalRETHSupply is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc4c8d0ad.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTotalRETHSupply() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) PackGetTotalRETHSupply() []byte {
	enc, err := rocketNetworkBalances.abi.Pack("getTotalRETHSupply")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTotalRETHSupply is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc4c8d0ad.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTotalRETHSupply() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) TryPackGetTotalRETHSupply() ([]byte, error) {
	return rocketNetworkBalances.abi.Pack("getTotalRETHSupply")
}

// UnpackGetTotalRETHSupply is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc4c8d0ad.
//
// Solidity: function getTotalRETHSupply() view returns(uint256)
func (rocketNetworkBalances *RocketNetworkBalances) UnpackGetTotalRETHSupply(data []byte) (*big.Int, error) {
	out, err := rocketNetworkBalances.abi.Unpack("getTotalRETHSupply", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackSubmitBalances is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x979611ea.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function submitBalances(uint256 _block, uint256 _slotTimestamp, uint256 _totalEth, uint256 _stakingEth, uint256 _rethSupply) returns()
func (rocketNetworkBalances *RocketNetworkBalances) PackSubmitBalances(block *big.Int, slotTimestamp *big.Int, totalEth *big.Int, stakingEth *big.Int, rethSupply *big.Int) []byte {
	enc, err := rocketNetworkBalances.abi.Pack("submitBalances", block, slotTimestamp, totalEth, stakingEth, rethSupply)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSubmitBalances is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x979611ea.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function submitBalances(uint256 _block, uint256 _slotTimestamp, uint256 _totalEth, uint256 _stakingEth, uint256 _rethSupply) returns()
func (rocketNetworkBalances *RocketNetworkBalances) TryPackSubmitBalances(block *big.Int, slotTimestamp *big.Int, totalEth *big.Int, stakingEth *big.Int, rethSupply *big.Int) ([]byte, error) {
	return rocketNetworkBalances.abi.Pack("submitBalances", block, slotTimestamp, totalEth, stakingEth, rethSupply)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkBalances *RocketNetworkBalances) PackVersion() []byte {
	enc, err := rocketNetworkBalances.abi.Pack("version")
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
func (rocketNetworkBalances *RocketNetworkBalances) TryPackVersion() ([]byte, error) {
	return rocketNetworkBalances.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkBalances *RocketNetworkBalances) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketNetworkBalances.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketNetworkBalancesBalancesSubmitted represents a BalancesSubmitted event raised by the RocketNetworkBalances contract.
type RocketNetworkBalancesBalancesSubmitted struct {
	From           common.Address
	Block          *big.Int
	SlotTimestamp  *big.Int
	TotalEth       *big.Int
	StakingEth     *big.Int
	RethSupply     *big.Int
	BlockTimestamp *big.Int
	Raw            *types.Log // Blockchain specific contextual infos
}

const RocketNetworkBalancesBalancesSubmittedEventName = "BalancesSubmitted"

// ContractEventName returns the user-defined event name.
func (RocketNetworkBalancesBalancesSubmitted) ContractEventName() string {
	return RocketNetworkBalancesBalancesSubmittedEventName
}

// UnpackBalancesSubmittedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BalancesSubmitted(address indexed from, uint256 block, uint256 slotTimestamp, uint256 totalEth, uint256 stakingEth, uint256 rethSupply, uint256 blockTimestamp)
func (rocketNetworkBalances *RocketNetworkBalances) UnpackBalancesSubmittedEvent(log *types.Log) (*RocketNetworkBalancesBalancesSubmitted, error) {
	event := "BalancesSubmitted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNetworkBalances.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNetworkBalancesBalancesSubmitted)
	if len(log.Data) > 0 {
		if err := rocketNetworkBalances.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNetworkBalances.abi.Events[event].Inputs {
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

// RocketNetworkBalancesBalancesUpdated represents a BalancesUpdated event raised by the RocketNetworkBalances contract.
type RocketNetworkBalancesBalancesUpdated struct {
	Block          *big.Int
	SlotTimestamp  *big.Int
	TotalEth       *big.Int
	StakingEth     *big.Int
	RethSupply     *big.Int
	BlockTimestamp *big.Int
	Raw            *types.Log // Blockchain specific contextual infos
}

const RocketNetworkBalancesBalancesUpdatedEventName = "BalancesUpdated"

// ContractEventName returns the user-defined event name.
func (RocketNetworkBalancesBalancesUpdated) ContractEventName() string {
	return RocketNetworkBalancesBalancesUpdatedEventName
}

// UnpackBalancesUpdatedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BalancesUpdated(uint256 indexed block, uint256 slotTimestamp, uint256 totalEth, uint256 stakingEth, uint256 rethSupply, uint256 blockTimestamp)
func (rocketNetworkBalances *RocketNetworkBalances) UnpackBalancesUpdatedEvent(log *types.Log) (*RocketNetworkBalancesBalancesUpdated, error) {
	event := "BalancesUpdated"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNetworkBalances.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNetworkBalancesBalancesUpdated)
	if len(log.Data) > 0 {
		if err := rocketNetworkBalances.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNetworkBalances.abi.Events[event].Inputs {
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
