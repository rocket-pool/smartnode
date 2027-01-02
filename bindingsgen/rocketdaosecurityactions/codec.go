// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaosecurityactions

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

// RocketDAOSecurityActionsMetaData contains all meta data concerning the RocketDAOSecurityActions contract.
var RocketDAOSecurityActionsMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ActionJoined\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ActionKick\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ActionLeave\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ActionRequestLeave\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"actionJoin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_memberAddress\",\"type\":\"address\"}],\"name\":\"actionKick\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_memberAddresses\",\"type\":\"address[]\"}],\"name\":\"actionKickMulti\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"actionLeave\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"actionRequestLeave\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAOSecurityActions",
}

// RocketDAOSecurityActions is an auto generated Go binding around an Ethereum contract.
type RocketDAOSecurityActions struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOSecurityActions) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOSecurityActions creates a new instance of RocketDAOSecurityActions.
func NewRocketDAOSecurityActions() *RocketDAOSecurityActions {
	parsed, err := RocketDAOSecurityActionsMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOSecurityActions{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOSecurityActions) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOSecurityActions *RocketDAOSecurityActions) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOSecurityActions.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackActionJoin is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x37a787d7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function actionJoin() returns()
func (rocketDAOSecurityActions *RocketDAOSecurityActions) PackActionJoin() []byte {
	enc, err := rocketDAOSecurityActions.abi.Pack("actionJoin")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackActionJoin is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x37a787d7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function actionJoin() returns()
func (rocketDAOSecurityActions *RocketDAOSecurityActions) TryPackActionJoin() ([]byte, error) {
	return rocketDAOSecurityActions.abi.Pack("actionJoin")
}

// PackActionKick is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1e355d92.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function actionKick(address _memberAddress) returns()
func (rocketDAOSecurityActions *RocketDAOSecurityActions) PackActionKick(memberAddress common.Address) []byte {
	enc, err := rocketDAOSecurityActions.abi.Pack("actionKick", memberAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackActionKick is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1e355d92.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function actionKick(address _memberAddress) returns()
func (rocketDAOSecurityActions *RocketDAOSecurityActions) TryPackActionKick(memberAddress common.Address) ([]byte, error) {
	return rocketDAOSecurityActions.abi.Pack("actionKick", memberAddress)
}

// PackActionKickMulti is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe0f7e1aa.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function actionKickMulti(address[] _memberAddresses) returns()
func (rocketDAOSecurityActions *RocketDAOSecurityActions) PackActionKickMulti(memberAddresses []common.Address) []byte {
	enc, err := rocketDAOSecurityActions.abi.Pack("actionKickMulti", memberAddresses)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackActionKickMulti is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe0f7e1aa.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function actionKickMulti(address[] _memberAddresses) returns()
func (rocketDAOSecurityActions *RocketDAOSecurityActions) TryPackActionKickMulti(memberAddresses []common.Address) ([]byte, error) {
	return rocketDAOSecurityActions.abi.Pack("actionKickMulti", memberAddresses)
}

// PackActionLeave is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9afa9a68.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function actionLeave() returns()
func (rocketDAOSecurityActions *RocketDAOSecurityActions) PackActionLeave() []byte {
	enc, err := rocketDAOSecurityActions.abi.Pack("actionLeave")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackActionLeave is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9afa9a68.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function actionLeave() returns()
func (rocketDAOSecurityActions *RocketDAOSecurityActions) TryPackActionLeave() ([]byte, error) {
	return rocketDAOSecurityActions.abi.Pack("actionLeave")
}

// PackActionRequestLeave is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2785e874.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function actionRequestLeave() returns()
func (rocketDAOSecurityActions *RocketDAOSecurityActions) PackActionRequestLeave() []byte {
	enc, err := rocketDAOSecurityActions.abi.Pack("actionRequestLeave")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackActionRequestLeave is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2785e874.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function actionRequestLeave() returns()
func (rocketDAOSecurityActions *RocketDAOSecurityActions) TryPackActionRequestLeave() ([]byte, error) {
	return rocketDAOSecurityActions.abi.Pack("actionRequestLeave")
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOSecurityActions *RocketDAOSecurityActions) PackVersion() []byte {
	enc, err := rocketDAOSecurityActions.abi.Pack("version")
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
func (rocketDAOSecurityActions *RocketDAOSecurityActions) TryPackVersion() ([]byte, error) {
	return rocketDAOSecurityActions.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOSecurityActions *RocketDAOSecurityActions) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOSecurityActions.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketDAOSecurityActionsActionJoined represents a ActionJoined event raised by the RocketDAOSecurityActions contract.
type RocketDAOSecurityActionsActionJoined struct {
	NodeAddress common.Address
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketDAOSecurityActionsActionJoinedEventName = "ActionJoined"

// ContractEventName returns the user-defined event name.
func (RocketDAOSecurityActionsActionJoined) ContractEventName() string {
	return RocketDAOSecurityActionsActionJoinedEventName
}

// UnpackActionJoinedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ActionJoined(address indexed nodeAddress, uint256 time)
func (rocketDAOSecurityActions *RocketDAOSecurityActions) UnpackActionJoinedEvent(log *types.Log) (*RocketDAOSecurityActionsActionJoined, error) {
	event := "ActionJoined"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOSecurityActions.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOSecurityActionsActionJoined)
	if len(log.Data) > 0 {
		if err := rocketDAOSecurityActions.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOSecurityActions.abi.Events[event].Inputs {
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

// RocketDAOSecurityActionsActionKick represents a ActionKick event raised by the RocketDAOSecurityActions contract.
type RocketDAOSecurityActionsActionKick struct {
	NodeAddress common.Address
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketDAOSecurityActionsActionKickEventName = "ActionKick"

// ContractEventName returns the user-defined event name.
func (RocketDAOSecurityActionsActionKick) ContractEventName() string {
	return RocketDAOSecurityActionsActionKickEventName
}

// UnpackActionKickEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ActionKick(address indexed nodeAddress, uint256 time)
func (rocketDAOSecurityActions *RocketDAOSecurityActions) UnpackActionKickEvent(log *types.Log) (*RocketDAOSecurityActionsActionKick, error) {
	event := "ActionKick"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOSecurityActions.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOSecurityActionsActionKick)
	if len(log.Data) > 0 {
		if err := rocketDAOSecurityActions.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOSecurityActions.abi.Events[event].Inputs {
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

// RocketDAOSecurityActionsActionLeave represents a ActionLeave event raised by the RocketDAOSecurityActions contract.
type RocketDAOSecurityActionsActionLeave struct {
	NodeAddress common.Address
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketDAOSecurityActionsActionLeaveEventName = "ActionLeave"

// ContractEventName returns the user-defined event name.
func (RocketDAOSecurityActionsActionLeave) ContractEventName() string {
	return RocketDAOSecurityActionsActionLeaveEventName
}

// UnpackActionLeaveEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ActionLeave(address indexed nodeAddress, uint256 time)
func (rocketDAOSecurityActions *RocketDAOSecurityActions) UnpackActionLeaveEvent(log *types.Log) (*RocketDAOSecurityActionsActionLeave, error) {
	event := "ActionLeave"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOSecurityActions.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOSecurityActionsActionLeave)
	if len(log.Data) > 0 {
		if err := rocketDAOSecurityActions.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOSecurityActions.abi.Events[event].Inputs {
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

// RocketDAOSecurityActionsActionRequestLeave represents a ActionRequestLeave event raised by the RocketDAOSecurityActions contract.
type RocketDAOSecurityActionsActionRequestLeave struct {
	NodeAddress common.Address
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketDAOSecurityActionsActionRequestLeaveEventName = "ActionRequestLeave"

// ContractEventName returns the user-defined event name.
func (RocketDAOSecurityActionsActionRequestLeave) ContractEventName() string {
	return RocketDAOSecurityActionsActionRequestLeaveEventName
}

// UnpackActionRequestLeaveEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ActionRequestLeave(address indexed nodeAddress, uint256 time)
func (rocketDAOSecurityActions *RocketDAOSecurityActions) UnpackActionRequestLeaveEvent(log *types.Log) (*RocketDAOSecurityActionsActionRequestLeave, error) {
	event := "ActionRequestLeave"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOSecurityActions.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOSecurityActionsActionRequestLeave)
	if len(log.Data) > 0 {
		if err := rocketDAOSecurityActions.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOSecurityActions.abi.Events[event].Inputs {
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
