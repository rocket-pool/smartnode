// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaosecurityproposals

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

// RocketDAOSecurityProposalsMetaData contains all meta data concerning the RocketDAOSecurityProposals contract.
var RocketDAOSecurityProposalsMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"cancel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"execute\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_id\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_memberAddress\",\"type\":\"address\"}],\"name\":\"proposalInvite\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_memberAddress\",\"type\":\"address\"}],\"name\":\"proposalKick\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_memberAddresses\",\"type\":\"address[]\"}],\"name\":\"proposalKickMulti\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_existingMemberAddress\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"_newMemberId\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_newMemberAddress\",\"type\":\"address\"}],\"name\":\"proposalReplace\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingNameSpace\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"proposalSettingAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingNameSpace\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"proposalSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingNameSpace\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"proposalSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_proposalMessage\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"_payload\",\"type\":\"bytes\"}],\"name\":\"propose\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"_support\",\"type\":\"bool\"}],\"name\":\"vote\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "RocketDAOSecurityProposals",
}

// RocketDAOSecurityProposals is an auto generated Go binding around an Ethereum contract.
type RocketDAOSecurityProposals struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOSecurityProposals) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOSecurityProposals creates a new instance of RocketDAOSecurityProposals.
func NewRocketDAOSecurityProposals() *RocketDAOSecurityProposals {
	parsed, err := RocketDAOSecurityProposalsMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOSecurityProposals{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOSecurityProposals) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOSecurityProposals.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackCancel is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x40e58ee5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function cancel(uint256 _proposalID) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) PackCancel(proposalID *big.Int) []byte {
	enc, err := rocketDAOSecurityProposals.abi.Pack("cancel", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCancel is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x40e58ee5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function cancel(uint256 _proposalID) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) TryPackCancel(proposalID *big.Int) ([]byte, error) {
	return rocketDAOSecurityProposals.abi.Pack("cancel", proposalID)
}

// PackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe0d94c1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function execute(uint256 _proposalID) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) PackExecute(proposalID *big.Int) []byte {
	enc, err := rocketDAOSecurityProposals.abi.Pack("execute", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe0d94c1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function execute(uint256 _proposalID) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) TryPackExecute(proposalID *big.Int) ([]byte, error) {
	return rocketDAOSecurityProposals.abi.Pack("execute", proposalID)
}

// PackProposalInvite is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7920cd60.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalInvite(string _id, address _memberAddress) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) PackProposalInvite(id string, memberAddress common.Address) []byte {
	enc, err := rocketDAOSecurityProposals.abi.Pack("proposalInvite", id, memberAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalInvite is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7920cd60.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalInvite(string _id, address _memberAddress) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) TryPackProposalInvite(id string, memberAddress common.Address) ([]byte, error) {
	return rocketDAOSecurityProposals.abi.Pack("proposalInvite", id, memberAddress)
}

// PackProposalKick is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x370bc6dc.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalKick(address _memberAddress) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) PackProposalKick(memberAddress common.Address) []byte {
	enc, err := rocketDAOSecurityProposals.abi.Pack("proposalKick", memberAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalKick is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x370bc6dc.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalKick(address _memberAddress) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) TryPackProposalKick(memberAddress common.Address) ([]byte, error) {
	return rocketDAOSecurityProposals.abi.Pack("proposalKick", memberAddress)
}

// PackProposalKickMulti is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6ecbd0ca.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalKickMulti(address[] _memberAddresses) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) PackProposalKickMulti(memberAddresses []common.Address) []byte {
	enc, err := rocketDAOSecurityProposals.abi.Pack("proposalKickMulti", memberAddresses)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalKickMulti is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6ecbd0ca.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalKickMulti(address[] _memberAddresses) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) TryPackProposalKickMulti(memberAddresses []common.Address) ([]byte, error) {
	return rocketDAOSecurityProposals.abi.Pack("proposalKickMulti", memberAddresses)
}

// PackProposalReplace is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf38bf2e7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalReplace(address _existingMemberAddress, string _newMemberId, address _newMemberAddress) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) PackProposalReplace(existingMemberAddress common.Address, newMemberId string, newMemberAddress common.Address) []byte {
	enc, err := rocketDAOSecurityProposals.abi.Pack("proposalReplace", existingMemberAddress, newMemberId, newMemberAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalReplace is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf38bf2e7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalReplace(address _existingMemberAddress, string _newMemberId, address _newMemberAddress) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) TryPackProposalReplace(existingMemberAddress common.Address, newMemberId string, newMemberAddress common.Address) ([]byte, error) {
	return rocketDAOSecurityProposals.abi.Pack("proposalReplace", existingMemberAddress, newMemberId, newMemberAddress)
}

// PackProposalSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0643072a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSettingAddress(string _settingNameSpace, string _settingPath, address _value) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) PackProposalSettingAddress(settingNameSpace string, settingPath string, value common.Address) []byte {
	enc, err := rocketDAOSecurityProposals.abi.Pack("proposalSettingAddress", settingNameSpace, settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0643072a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalSettingAddress(string _settingNameSpace, string _settingPath, address _value) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) TryPackProposalSettingAddress(settingNameSpace string, settingPath string, value common.Address) ([]byte, error) {
	return rocketDAOSecurityProposals.abi.Pack("proposalSettingAddress", settingNameSpace, settingPath, value)
}

// PackProposalSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe993dc9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSettingBool(string _settingNameSpace, string _settingPath, bool _value) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) PackProposalSettingBool(settingNameSpace string, settingPath string, value bool) []byte {
	enc, err := rocketDAOSecurityProposals.abi.Pack("proposalSettingBool", settingNameSpace, settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe993dc9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalSettingBool(string _settingNameSpace, string _settingPath, bool _value) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) TryPackProposalSettingBool(settingNameSpace string, settingPath string, value bool) ([]byte, error) {
	return rocketDAOSecurityProposals.abi.Pack("proposalSettingBool", settingNameSpace, settingPath, value)
}

// PackProposalSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xed1cd9f7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSettingUint(string _settingNameSpace, string _settingPath, uint256 _value) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) PackProposalSettingUint(settingNameSpace string, settingPath string, value *big.Int) []byte {
	enc, err := rocketDAOSecurityProposals.abi.Pack("proposalSettingUint", settingNameSpace, settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xed1cd9f7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalSettingUint(string _settingNameSpace, string _settingPath, uint256 _value) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) TryPackProposalSettingUint(settingNameSpace string, settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAOSecurityProposals.abi.Pack("proposalSettingUint", settingNameSpace, settingPath, value)
}

// PackPropose is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd02b8976.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function propose(string _proposalMessage, bytes _payload) returns(uint256)
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) PackPropose(proposalMessage string, payload []byte) []byte {
	enc, err := rocketDAOSecurityProposals.abi.Pack("propose", proposalMessage, payload)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPropose is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd02b8976.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function propose(string _proposalMessage, bytes _payload) returns(uint256)
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) TryPackPropose(proposalMessage string, payload []byte) ([]byte, error) {
	return rocketDAOSecurityProposals.abi.Pack("propose", proposalMessage, payload)
}

// UnpackPropose is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd02b8976.
//
// Solidity: function propose(string _proposalMessage, bytes _payload) returns(uint256)
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) UnpackPropose(data []byte) (*big.Int, error) {
	out, err := rocketDAOSecurityProposals.abi.Unpack("propose", data)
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
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) PackVersion() []byte {
	enc, err := rocketDAOSecurityProposals.abi.Pack("version")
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
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) TryPackVersion() ([]byte, error) {
	return rocketDAOSecurityProposals.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOSecurityProposals.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackVote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc9d27afe.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function vote(uint256 _proposalID, bool _support) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) PackVote(proposalID *big.Int, support bool) []byte {
	enc, err := rocketDAOSecurityProposals.abi.Pack("vote", proposalID, support)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc9d27afe.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function vote(uint256 _proposalID, bool _support) returns()
func (rocketDAOSecurityProposals *RocketDAOSecurityProposals) TryPackVote(proposalID *big.Int, support bool) ([]byte, error) {
	return rocketDAOSecurityProposals.abi.Pack("vote", proposalID, support)
}
