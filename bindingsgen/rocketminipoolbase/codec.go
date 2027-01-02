// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketminipoolbase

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

// RocketMinipoolBaseMetaData contains all meta data concerning the RocketMinipoolBase contract.
var RocketMinipoolBaseMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldDelegate\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newDelegate\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"DelegateRolledBack\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldDelegate\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newDelegate\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"DelegateUpgraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"EtherReceived\",\"type\":\"event\"},{\"stateMutability\":\"payable\",\"type\":\"fallback\"},{\"inputs\":[],\"name\":\"delegateRollback\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"delegateUpgrade\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDelegate\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getEffectiveDelegate\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPreviousDelegate\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUseLatestDelegate\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_rocketStorage\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"initialise\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_setting\",\"type\":\"bool\"}],\"name\":\"setUseLatestDelegate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "RocketMinipoolBase",
}

// RocketMinipoolBase is an auto generated Go binding around an Ethereum contract.
type RocketMinipoolBase struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketMinipoolBase) GetABI() abi.ABI {
	return c.abi
}

// NewRocketMinipoolBase creates a new instance of RocketMinipoolBase.
func NewRocketMinipoolBase() *RocketMinipoolBase {
	parsed, err := RocketMinipoolBaseMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketMinipoolBase{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketMinipoolBase) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackDelegateRollback is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8dfe8b2d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function delegateRollback() returns()
func (rocketMinipoolBase *RocketMinipoolBase) PackDelegateRollback() []byte {
	enc, err := rocketMinipoolBase.abi.Pack("delegateRollback")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDelegateRollback is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8dfe8b2d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function delegateRollback() returns()
func (rocketMinipoolBase *RocketMinipoolBase) TryPackDelegateRollback() ([]byte, error) {
	return rocketMinipoolBase.abi.Pack("delegateRollback")
}

// PackDelegateUpgrade is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x26d1c068.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function delegateUpgrade() returns()
func (rocketMinipoolBase *RocketMinipoolBase) PackDelegateUpgrade() []byte {
	enc, err := rocketMinipoolBase.abi.Pack("delegateUpgrade")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDelegateUpgrade is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x26d1c068.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function delegateUpgrade() returns()
func (rocketMinipoolBase *RocketMinipoolBase) TryPackDelegateUpgrade() ([]byte, error) {
	return rocketMinipoolBase.abi.Pack("delegateUpgrade")
}

// PackGetDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbc7f3b50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDelegate() view returns(address)
func (rocketMinipoolBase *RocketMinipoolBase) PackGetDelegate() []byte {
	enc, err := rocketMinipoolBase.abi.Pack("getDelegate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbc7f3b50.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getDelegate() view returns(address)
func (rocketMinipoolBase *RocketMinipoolBase) TryPackGetDelegate() ([]byte, error) {
	return rocketMinipoolBase.abi.Pack("getDelegate")
}

// UnpackGetDelegate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xbc7f3b50.
//
// Solidity: function getDelegate() view returns(address)
func (rocketMinipoolBase *RocketMinipoolBase) UnpackGetDelegate(data []byte) (common.Address, error) {
	out, err := rocketMinipoolBase.abi.Unpack("getDelegate", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetEffectiveDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1dcef0bf.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getEffectiveDelegate() view returns(address)
func (rocketMinipoolBase *RocketMinipoolBase) PackGetEffectiveDelegate() []byte {
	enc, err := rocketMinipoolBase.abi.Pack("getEffectiveDelegate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetEffectiveDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1dcef0bf.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getEffectiveDelegate() view returns(address)
func (rocketMinipoolBase *RocketMinipoolBase) TryPackGetEffectiveDelegate() ([]byte, error) {
	return rocketMinipoolBase.abi.Pack("getEffectiveDelegate")
}

// UnpackGetEffectiveDelegate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1dcef0bf.
//
// Solidity: function getEffectiveDelegate() view returns(address)
func (rocketMinipoolBase *RocketMinipoolBase) UnpackGetEffectiveDelegate(data []byte) (common.Address, error) {
	out, err := rocketMinipoolBase.abi.Unpack("getEffectiveDelegate", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetPreviousDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbe1d1d32.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPreviousDelegate() view returns(address)
func (rocketMinipoolBase *RocketMinipoolBase) PackGetPreviousDelegate() []byte {
	enc, err := rocketMinipoolBase.abi.Pack("getPreviousDelegate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPreviousDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbe1d1d32.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPreviousDelegate() view returns(address)
func (rocketMinipoolBase *RocketMinipoolBase) TryPackGetPreviousDelegate() ([]byte, error) {
	return rocketMinipoolBase.abi.Pack("getPreviousDelegate")
}

// UnpackGetPreviousDelegate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xbe1d1d32.
//
// Solidity: function getPreviousDelegate() view returns(address)
func (rocketMinipoolBase *RocketMinipoolBase) UnpackGetPreviousDelegate(data []byte) (common.Address, error) {
	out, err := rocketMinipoolBase.abi.Unpack("getPreviousDelegate", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetUseLatestDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8ee7d0cb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUseLatestDelegate() view returns(bool)
func (rocketMinipoolBase *RocketMinipoolBase) PackGetUseLatestDelegate() []byte {
	enc, err := rocketMinipoolBase.abi.Pack("getUseLatestDelegate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUseLatestDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8ee7d0cb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUseLatestDelegate() view returns(bool)
func (rocketMinipoolBase *RocketMinipoolBase) TryPackGetUseLatestDelegate() ([]byte, error) {
	return rocketMinipoolBase.abi.Pack("getUseLatestDelegate")
}

// UnpackGetUseLatestDelegate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8ee7d0cb.
//
// Solidity: function getUseLatestDelegate() view returns(bool)
func (rocketMinipoolBase *RocketMinipoolBase) UnpackGetUseLatestDelegate(data []byte) (bool, error) {
	out, err := rocketMinipoolBase.abi.Unpack("getUseLatestDelegate", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackInitialise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xef88bf13.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function initialise(address _rocketStorage, address _nodeAddress) returns()
func (rocketMinipoolBase *RocketMinipoolBase) PackInitialise(rocketStorage common.Address, nodeAddress common.Address) []byte {
	enc, err := rocketMinipoolBase.abi.Pack("initialise", rocketStorage, nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackInitialise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xef88bf13.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function initialise(address _rocketStorage, address _nodeAddress) returns()
func (rocketMinipoolBase *RocketMinipoolBase) TryPackInitialise(rocketStorage common.Address, nodeAddress common.Address) ([]byte, error) {
	return rocketMinipoolBase.abi.Pack("initialise", rocketStorage, nodeAddress)
}

// PackSetUseLatestDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x52def61d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setUseLatestDelegate(bool _setting) returns()
func (rocketMinipoolBase *RocketMinipoolBase) PackSetUseLatestDelegate(setting bool) []byte {
	enc, err := rocketMinipoolBase.abi.Pack("setUseLatestDelegate", setting)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetUseLatestDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x52def61d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setUseLatestDelegate(bool _setting) returns()
func (rocketMinipoolBase *RocketMinipoolBase) TryPackSetUseLatestDelegate(setting bool) ([]byte, error) {
	return rocketMinipoolBase.abi.Pack("setUseLatestDelegate", setting)
}

// RocketMinipoolBaseDelegateRolledBack represents a DelegateRolledBack event raised by the RocketMinipoolBase contract.
type RocketMinipoolBaseDelegateRolledBack struct {
	OldDelegate common.Address
	NewDelegate common.Address
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolBaseDelegateRolledBackEventName = "DelegateRolledBack"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolBaseDelegateRolledBack) ContractEventName() string {
	return RocketMinipoolBaseDelegateRolledBackEventName
}

// UnpackDelegateRolledBackEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event DelegateRolledBack(address oldDelegate, address newDelegate, uint256 time)
func (rocketMinipoolBase *RocketMinipoolBase) UnpackDelegateRolledBackEvent(log *types.Log) (*RocketMinipoolBaseDelegateRolledBack, error) {
	event := "DelegateRolledBack"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolBase.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolBaseDelegateRolledBack)
	if len(log.Data) > 0 {
		if err := rocketMinipoolBase.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolBase.abi.Events[event].Inputs {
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

// RocketMinipoolBaseDelegateUpgraded represents a DelegateUpgraded event raised by the RocketMinipoolBase contract.
type RocketMinipoolBaseDelegateUpgraded struct {
	OldDelegate common.Address
	NewDelegate common.Address
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolBaseDelegateUpgradedEventName = "DelegateUpgraded"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolBaseDelegateUpgraded) ContractEventName() string {
	return RocketMinipoolBaseDelegateUpgradedEventName
}

// UnpackDelegateUpgradedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event DelegateUpgraded(address oldDelegate, address newDelegate, uint256 time)
func (rocketMinipoolBase *RocketMinipoolBase) UnpackDelegateUpgradedEvent(log *types.Log) (*RocketMinipoolBaseDelegateUpgraded, error) {
	event := "DelegateUpgraded"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolBase.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolBaseDelegateUpgraded)
	if len(log.Data) > 0 {
		if err := rocketMinipoolBase.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolBase.abi.Events[event].Inputs {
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

// RocketMinipoolBaseEtherReceived represents a EtherReceived event raised by the RocketMinipoolBase contract.
type RocketMinipoolBaseEtherReceived struct {
	From   common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolBaseEtherReceivedEventName = "EtherReceived"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolBaseEtherReceived) ContractEventName() string {
	return RocketMinipoolBaseEtherReceivedEventName
}

// UnpackEtherReceivedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event EtherReceived(address indexed from, uint256 amount, uint256 time)
func (rocketMinipoolBase *RocketMinipoolBase) UnpackEtherReceivedEvent(log *types.Log) (*RocketMinipoolBaseEtherReceived, error) {
	event := "EtherReceived"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolBase.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolBaseEtherReceived)
	if len(log.Data) > 0 {
		if err := rocketMinipoolBase.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolBase.abi.Events[event].Inputs {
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
