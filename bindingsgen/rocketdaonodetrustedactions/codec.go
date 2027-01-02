// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaonodetrustedactions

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

// RocketDAONodeTrustedActionsMetaData contains all meta data concerning the RocketDAONodeTrustedActions contract.
var RocketDAONodeTrustedActionsMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeChallengedAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeChallengeDeciderAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"success\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ActionChallengeDecided\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeChallengedAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeChallengerAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ActionChallengeMade\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rplBondAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ActionJoined\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rplBondAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ActionKick\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rplBondAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ActionLeave\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"actionChallengeDecide\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"actionChallengeMake\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"actionJoin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"actionJoinRequired\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_rplFine\",\"type\":\"uint256\"}],\"name\":\"actionKick\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_rplBondRefundAddress\",\"type\":\"address\"}],\"name\":\"actionLeave\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAONodeTrustedActions",
}

// RocketDAONodeTrustedActions is an auto generated Go binding around an Ethereum contract.
type RocketDAONodeTrustedActions struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAONodeTrustedActions) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAONodeTrustedActions creates a new instance of RocketDAONodeTrustedActions.
func NewRocketDAONodeTrustedActions() *RocketDAONodeTrustedActions {
	parsed, err := RocketDAONodeTrustedActionsMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAONodeTrustedActions{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAONodeTrustedActions) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedActions.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackActionChallengeDecide is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x15be2573.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function actionChallengeDecide(address _nodeAddress) returns()
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) PackActionChallengeDecide(nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedActions.abi.Pack("actionChallengeDecide", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackActionChallengeDecide is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x15be2573.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function actionChallengeDecide(address _nodeAddress) returns()
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) TryPackActionChallengeDecide(nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrustedActions.abi.Pack("actionChallengeDecide", nodeAddress)
}

// PackActionChallengeMake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa1ecb11b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function actionChallengeMake(address _nodeAddress) payable returns()
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) PackActionChallengeMake(nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedActions.abi.Pack("actionChallengeMake", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackActionChallengeMake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa1ecb11b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function actionChallengeMake(address _nodeAddress) payable returns()
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) TryPackActionChallengeMake(nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrustedActions.abi.Pack("actionChallengeMake", nodeAddress)
}

// PackActionJoin is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x37a787d7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function actionJoin() returns()
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) PackActionJoin() []byte {
	enc, err := rocketDAONodeTrustedActions.abi.Pack("actionJoin")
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
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) TryPackActionJoin() ([]byte, error) {
	return rocketDAONodeTrustedActions.abi.Pack("actionJoin")
}

// PackActionJoinRequired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa8026242.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function actionJoinRequired(address _nodeAddress) returns()
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) PackActionJoinRequired(nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedActions.abi.Pack("actionJoinRequired", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackActionJoinRequired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa8026242.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function actionJoinRequired(address _nodeAddress) returns()
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) TryPackActionJoinRequired(nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrustedActions.abi.Pack("actionJoinRequired", nodeAddress)
}

// PackActionKick is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x35dfabd9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function actionKick(address _nodeAddress, uint256 _rplFine) returns()
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) PackActionKick(nodeAddress common.Address, rplFine *big.Int) []byte {
	enc, err := rocketDAONodeTrustedActions.abi.Pack("actionKick", nodeAddress, rplFine)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackActionKick is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x35dfabd9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function actionKick(address _nodeAddress, uint256 _rplFine) returns()
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) TryPackActionKick(nodeAddress common.Address, rplFine *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedActions.abi.Pack("actionKick", nodeAddress, rplFine)
}

// PackActionLeave is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5df12848.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function actionLeave(address _rplBondRefundAddress) returns()
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) PackActionLeave(rplBondRefundAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedActions.abi.Pack("actionLeave", rplBondRefundAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackActionLeave is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5df12848.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function actionLeave(address _rplBondRefundAddress) returns()
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) TryPackActionLeave(rplBondRefundAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrustedActions.abi.Pack("actionLeave", rplBondRefundAddress)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) PackVersion() []byte {
	enc, err := rocketDAONodeTrustedActions.abi.Pack("version")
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
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) TryPackVersion() ([]byte, error) {
	return rocketDAONodeTrustedActions.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAONodeTrustedActions.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketDAONodeTrustedActionsActionChallengeDecided represents a ActionChallengeDecided event raised by the RocketDAONodeTrustedActions contract.
type RocketDAONodeTrustedActionsActionChallengeDecided struct {
	NodeChallengedAddress       common.Address
	NodeChallengeDeciderAddress common.Address
	Success                     bool
	Time                        *big.Int
	Raw                         *types.Log // Blockchain specific contextual infos
}

const RocketDAONodeTrustedActionsActionChallengeDecidedEventName = "ActionChallengeDecided"

// ContractEventName returns the user-defined event name.
func (RocketDAONodeTrustedActionsActionChallengeDecided) ContractEventName() string {
	return RocketDAONodeTrustedActionsActionChallengeDecidedEventName
}

// UnpackActionChallengeDecidedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ActionChallengeDecided(address indexed nodeChallengedAddress, address indexed nodeChallengeDeciderAddress, bool success, uint256 time)
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) UnpackActionChallengeDecidedEvent(log *types.Log) (*RocketDAONodeTrustedActionsActionChallengeDecided, error) {
	event := "ActionChallengeDecided"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAONodeTrustedActions.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAONodeTrustedActionsActionChallengeDecided)
	if len(log.Data) > 0 {
		if err := rocketDAONodeTrustedActions.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAONodeTrustedActions.abi.Events[event].Inputs {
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

// RocketDAONodeTrustedActionsActionChallengeMade represents a ActionChallengeMade event raised by the RocketDAONodeTrustedActions contract.
type RocketDAONodeTrustedActionsActionChallengeMade struct {
	NodeChallengedAddress common.Address
	NodeChallengerAddress common.Address
	Time                  *big.Int
	Raw                   *types.Log // Blockchain specific contextual infos
}

const RocketDAONodeTrustedActionsActionChallengeMadeEventName = "ActionChallengeMade"

// ContractEventName returns the user-defined event name.
func (RocketDAONodeTrustedActionsActionChallengeMade) ContractEventName() string {
	return RocketDAONodeTrustedActionsActionChallengeMadeEventName
}

// UnpackActionChallengeMadeEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ActionChallengeMade(address indexed nodeChallengedAddress, address indexed nodeChallengerAddress, uint256 time)
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) UnpackActionChallengeMadeEvent(log *types.Log) (*RocketDAONodeTrustedActionsActionChallengeMade, error) {
	event := "ActionChallengeMade"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAONodeTrustedActions.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAONodeTrustedActionsActionChallengeMade)
	if len(log.Data) > 0 {
		if err := rocketDAONodeTrustedActions.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAONodeTrustedActions.abi.Events[event].Inputs {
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

// RocketDAONodeTrustedActionsActionJoined represents a ActionJoined event raised by the RocketDAONodeTrustedActions contract.
type RocketDAONodeTrustedActionsActionJoined struct {
	NodeAddress   common.Address
	RplBondAmount *big.Int
	Time          *big.Int
	Raw           *types.Log // Blockchain specific contextual infos
}

const RocketDAONodeTrustedActionsActionJoinedEventName = "ActionJoined"

// ContractEventName returns the user-defined event name.
func (RocketDAONodeTrustedActionsActionJoined) ContractEventName() string {
	return RocketDAONodeTrustedActionsActionJoinedEventName
}

// UnpackActionJoinedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ActionJoined(address indexed nodeAddress, uint256 rplBondAmount, uint256 time)
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) UnpackActionJoinedEvent(log *types.Log) (*RocketDAONodeTrustedActionsActionJoined, error) {
	event := "ActionJoined"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAONodeTrustedActions.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAONodeTrustedActionsActionJoined)
	if len(log.Data) > 0 {
		if err := rocketDAONodeTrustedActions.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAONodeTrustedActions.abi.Events[event].Inputs {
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

// RocketDAONodeTrustedActionsActionKick represents a ActionKick event raised by the RocketDAONodeTrustedActions contract.
type RocketDAONodeTrustedActionsActionKick struct {
	NodeAddress   common.Address
	RplBondAmount *big.Int
	Time          *big.Int
	Raw           *types.Log // Blockchain specific contextual infos
}

const RocketDAONodeTrustedActionsActionKickEventName = "ActionKick"

// ContractEventName returns the user-defined event name.
func (RocketDAONodeTrustedActionsActionKick) ContractEventName() string {
	return RocketDAONodeTrustedActionsActionKickEventName
}

// UnpackActionKickEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ActionKick(address indexed nodeAddress, uint256 rplBondAmount, uint256 time)
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) UnpackActionKickEvent(log *types.Log) (*RocketDAONodeTrustedActionsActionKick, error) {
	event := "ActionKick"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAONodeTrustedActions.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAONodeTrustedActionsActionKick)
	if len(log.Data) > 0 {
		if err := rocketDAONodeTrustedActions.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAONodeTrustedActions.abi.Events[event].Inputs {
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

// RocketDAONodeTrustedActionsActionLeave represents a ActionLeave event raised by the RocketDAONodeTrustedActions contract.
type RocketDAONodeTrustedActionsActionLeave struct {
	NodeAddress   common.Address
	RplBondAmount *big.Int
	Time          *big.Int
	Raw           *types.Log // Blockchain specific contextual infos
}

const RocketDAONodeTrustedActionsActionLeaveEventName = "ActionLeave"

// ContractEventName returns the user-defined event name.
func (RocketDAONodeTrustedActionsActionLeave) ContractEventName() string {
	return RocketDAONodeTrustedActionsActionLeaveEventName
}

// UnpackActionLeaveEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ActionLeave(address indexed nodeAddress, uint256 rplBondAmount, uint256 time)
func (rocketDAONodeTrustedActions *RocketDAONodeTrustedActions) UnpackActionLeaveEvent(log *types.Log) (*RocketDAONodeTrustedActionsActionLeave, error) {
	event := "ActionLeave"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAONodeTrustedActions.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAONodeTrustedActionsActionLeave)
	if len(log.Data) > 0 {
		if err := rocketDAONodeTrustedActions.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAONodeTrustedActions.abi.Events[event].Inputs {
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
