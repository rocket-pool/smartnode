// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketmegapoolproxy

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

// RocketMegapoolProxyMetaData contains all meta data concerning the RocketMegapoolProxy contract.
var RocketMegapoolProxyMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorage\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldDelegate\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newDelegate\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"DelegateUpgraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"EtherReceived\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"state\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"UseLatestUpdated\",\"type\":\"event\"},{\"stateMutability\":\"payable\",\"type\":\"fallback\"},{\"inputs\":[],\"name\":\"delegateUpgrade\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDelegate\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDelegateExpired\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getEffectiveDelegate\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUseLatestDelegate\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"initialise\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_state\",\"type\":\"bool\"}],\"name\":\"setUseLatestDelegate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "RocketMegapoolProxy",
}

// RocketMegapoolProxy is an auto generated Go binding around an Ethereum contract.
type RocketMegapoolProxy struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketMegapoolProxy) GetABI() abi.ABI {
	return c.abi
}

// NewRocketMegapoolProxy creates a new instance of RocketMegapoolProxy.
func NewRocketMegapoolProxy() *RocketMegapoolProxy {
	parsed, err := RocketMegapoolProxyMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketMegapoolProxy{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketMegapoolProxy) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorage) returns()
func (rocketMegapoolProxy *RocketMegapoolProxy) PackConstructor(_rocketStorage common.Address) []byte {
	enc, err := rocketMegapoolProxy.abi.Pack("", _rocketStorage)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackDelegateUpgrade is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x26d1c068.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function delegateUpgrade() returns()
func (rocketMegapoolProxy *RocketMegapoolProxy) PackDelegateUpgrade() []byte {
	enc, err := rocketMegapoolProxy.abi.Pack("delegateUpgrade")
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
func (rocketMegapoolProxy *RocketMegapoolProxy) TryPackDelegateUpgrade() ([]byte, error) {
	return rocketMegapoolProxy.abi.Pack("delegateUpgrade")
}

// PackGetDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbc7f3b50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDelegate() view returns(address)
func (rocketMegapoolProxy *RocketMegapoolProxy) PackGetDelegate() []byte {
	enc, err := rocketMegapoolProxy.abi.Pack("getDelegate")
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
func (rocketMegapoolProxy *RocketMegapoolProxy) TryPackGetDelegate() ([]byte, error) {
	return rocketMegapoolProxy.abi.Pack("getDelegate")
}

// UnpackGetDelegate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xbc7f3b50.
//
// Solidity: function getDelegate() view returns(address)
func (rocketMegapoolProxy *RocketMegapoolProxy) UnpackGetDelegate(data []byte) (common.Address, error) {
	out, err := rocketMegapoolProxy.abi.Unpack("getDelegate", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetDelegateExpired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2221dae7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDelegateExpired() view returns(bool)
func (rocketMegapoolProxy *RocketMegapoolProxy) PackGetDelegateExpired() []byte {
	enc, err := rocketMegapoolProxy.abi.Pack("getDelegateExpired")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetDelegateExpired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2221dae7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getDelegateExpired() view returns(bool)
func (rocketMegapoolProxy *RocketMegapoolProxy) TryPackGetDelegateExpired() ([]byte, error) {
	return rocketMegapoolProxy.abi.Pack("getDelegateExpired")
}

// UnpackGetDelegateExpired is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2221dae7.
//
// Solidity: function getDelegateExpired() view returns(bool)
func (rocketMegapoolProxy *RocketMegapoolProxy) UnpackGetDelegateExpired(data []byte) (bool, error) {
	out, err := rocketMegapoolProxy.abi.Unpack("getDelegateExpired", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetEffectiveDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1dcef0bf.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getEffectiveDelegate() view returns(address)
func (rocketMegapoolProxy *RocketMegapoolProxy) PackGetEffectiveDelegate() []byte {
	enc, err := rocketMegapoolProxy.abi.Pack("getEffectiveDelegate")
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
func (rocketMegapoolProxy *RocketMegapoolProxy) TryPackGetEffectiveDelegate() ([]byte, error) {
	return rocketMegapoolProxy.abi.Pack("getEffectiveDelegate")
}

// UnpackGetEffectiveDelegate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1dcef0bf.
//
// Solidity: function getEffectiveDelegate() view returns(address)
func (rocketMegapoolProxy *RocketMegapoolProxy) UnpackGetEffectiveDelegate(data []byte) (common.Address, error) {
	out, err := rocketMegapoolProxy.abi.Unpack("getEffectiveDelegate", data)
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
func (rocketMegapoolProxy *RocketMegapoolProxy) PackGetUseLatestDelegate() []byte {
	enc, err := rocketMegapoolProxy.abi.Pack("getUseLatestDelegate")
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
func (rocketMegapoolProxy *RocketMegapoolProxy) TryPackGetUseLatestDelegate() ([]byte, error) {
	return rocketMegapoolProxy.abi.Pack("getUseLatestDelegate")
}

// UnpackGetUseLatestDelegate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8ee7d0cb.
//
// Solidity: function getUseLatestDelegate() view returns(bool)
func (rocketMegapoolProxy *RocketMegapoolProxy) UnpackGetUseLatestDelegate(data []byte) (bool, error) {
	out, err := rocketMegapoolProxy.abi.Unpack("getUseLatestDelegate", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackInitialise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9d6a890f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function initialise(address _nodeAddress) returns()
func (rocketMegapoolProxy *RocketMegapoolProxy) PackInitialise(nodeAddress common.Address) []byte {
	enc, err := rocketMegapoolProxy.abi.Pack("initialise", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackInitialise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9d6a890f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function initialise(address _nodeAddress) returns()
func (rocketMegapoolProxy *RocketMegapoolProxy) TryPackInitialise(nodeAddress common.Address) ([]byte, error) {
	return rocketMegapoolProxy.abi.Pack("initialise", nodeAddress)
}

// PackSetUseLatestDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x52def61d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setUseLatestDelegate(bool _state) returns()
func (rocketMegapoolProxy *RocketMegapoolProxy) PackSetUseLatestDelegate(state bool) []byte {
	enc, err := rocketMegapoolProxy.abi.Pack("setUseLatestDelegate", state)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetUseLatestDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x52def61d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setUseLatestDelegate(bool _state) returns()
func (rocketMegapoolProxy *RocketMegapoolProxy) TryPackSetUseLatestDelegate(state bool) ([]byte, error) {
	return rocketMegapoolProxy.abi.Pack("setUseLatestDelegate", state)
}

// RocketMegapoolProxyDelegateUpgraded represents a DelegateUpgraded event raised by the RocketMegapoolProxy contract.
type RocketMegapoolProxyDelegateUpgraded struct {
	OldDelegate common.Address
	NewDelegate common.Address
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolProxyDelegateUpgradedEventName = "DelegateUpgraded"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolProxyDelegateUpgraded) ContractEventName() string {
	return RocketMegapoolProxyDelegateUpgradedEventName
}

// UnpackDelegateUpgradedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event DelegateUpgraded(address oldDelegate, address newDelegate, uint256 time)
func (rocketMegapoolProxy *RocketMegapoolProxy) UnpackDelegateUpgradedEvent(log *types.Log) (*RocketMegapoolProxyDelegateUpgraded, error) {
	event := "DelegateUpgraded"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolProxy.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolProxyDelegateUpgraded)
	if len(log.Data) > 0 {
		if err := rocketMegapoolProxy.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolProxy.abi.Events[event].Inputs {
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

// RocketMegapoolProxyEtherReceived represents a EtherReceived event raised by the RocketMegapoolProxy contract.
type RocketMegapoolProxyEtherReceived struct {
	From   common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolProxyEtherReceivedEventName = "EtherReceived"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolProxyEtherReceived) ContractEventName() string {
	return RocketMegapoolProxyEtherReceivedEventName
}

// UnpackEtherReceivedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event EtherReceived(address indexed from, uint256 amount, uint256 time)
func (rocketMegapoolProxy *RocketMegapoolProxy) UnpackEtherReceivedEvent(log *types.Log) (*RocketMegapoolProxyEtherReceived, error) {
	event := "EtherReceived"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolProxy.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolProxyEtherReceived)
	if len(log.Data) > 0 {
		if err := rocketMegapoolProxy.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolProxy.abi.Events[event].Inputs {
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

// RocketMegapoolProxyUseLatestUpdated represents a UseLatestUpdated event raised by the RocketMegapoolProxy contract.
type RocketMegapoolProxyUseLatestUpdated struct {
	State bool
	Time  *big.Int
	Raw   *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolProxyUseLatestUpdatedEventName = "UseLatestUpdated"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolProxyUseLatestUpdated) ContractEventName() string {
	return RocketMegapoolProxyUseLatestUpdatedEventName
}

// UnpackUseLatestUpdatedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event UseLatestUpdated(bool state, uint256 time)
func (rocketMegapoolProxy *RocketMegapoolProxy) UnpackUseLatestUpdatedEvent(log *types.Log) (*RocketMegapoolProxyUseLatestUpdated, error) {
	event := "UseLatestUpdated"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolProxy.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolProxyUseLatestUpdated)
	if len(log.Data) > 0 {
		if err := rocketMegapoolProxy.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolProxy.abi.Events[event].Inputs {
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
