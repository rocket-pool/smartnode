// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaonodetrustedproposals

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

// RocketDAONodeTrustedProposalsMetaData contains all meta data concerning the RocketDAONodeTrustedProposals contract.
var RocketDAONodeTrustedProposalsMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"cancel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"execute\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_id\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_url\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"proposalInvite\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_rplFine\",\"type\":\"uint256\"}],\"name\":\"proposalKick\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"proposalLeave\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingContractName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"proposalSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingContractName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"proposalSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"typeArg\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_contractAbi\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_contractAddress\",\"type\":\"address\"}],\"name\":\"proposalUpgrade\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_proposalMessage\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"_payload\",\"type\":\"bytes\"}],\"name\":\"propose\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"_support\",\"type\":\"bool\"}],\"name\":\"vote\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "RocketDAONodeTrustedProposals",
}

// RocketDAONodeTrustedProposals is an auto generated Go binding around an Ethereum contract.
type RocketDAONodeTrustedProposals struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAONodeTrustedProposals) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAONodeTrustedProposals creates a new instance of RocketDAONodeTrustedProposals.
func NewRocketDAONodeTrustedProposals() *RocketDAONodeTrustedProposals {
	parsed, err := RocketDAONodeTrustedProposalsMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAONodeTrustedProposals{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAONodeTrustedProposals) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedProposals.abi.Pack("", _rocketStorageAddress)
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
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) PackCancel(proposalID *big.Int) []byte {
	enc, err := rocketDAONodeTrustedProposals.abi.Pack("cancel", proposalID)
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
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) TryPackCancel(proposalID *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedProposals.abi.Pack("cancel", proposalID)
}

// PackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe0d94c1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function execute(uint256 _proposalID) returns()
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) PackExecute(proposalID *big.Int) []byte {
	enc, err := rocketDAONodeTrustedProposals.abi.Pack("execute", proposalID)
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
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) TryPackExecute(proposalID *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedProposals.abi.Pack("execute", proposalID)
}

// PackProposalInvite is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8f14a324.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalInvite(string _id, string _url, address _nodeAddress) returns()
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) PackProposalInvite(id string, url string, nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedProposals.abi.Pack("proposalInvite", id, url, nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalInvite is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8f14a324.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalInvite(string _id, string _url, address _nodeAddress) returns()
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) TryPackProposalInvite(id string, url string, nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrustedProposals.abi.Pack("proposalInvite", id, url, nodeAddress)
}

// PackProposalKick is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc2cdcc1d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalKick(address _nodeAddress, uint256 _rplFine) returns()
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) PackProposalKick(nodeAddress common.Address, rplFine *big.Int) []byte {
	enc, err := rocketDAONodeTrustedProposals.abi.Pack("proposalKick", nodeAddress, rplFine)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalKick is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc2cdcc1d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalKick(address _nodeAddress, uint256 _rplFine) returns()
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) TryPackProposalKick(nodeAddress common.Address, rplFine *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedProposals.abi.Pack("proposalKick", nodeAddress, rplFine)
}

// PackProposalLeave is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6297e3ad.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalLeave(address _nodeAddress) returns()
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) PackProposalLeave(nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedProposals.abi.Pack("proposalLeave", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalLeave is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6297e3ad.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalLeave(address _nodeAddress) returns()
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) TryPackProposalLeave(nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrustedProposals.abi.Pack("proposalLeave", nodeAddress)
}

// PackProposalSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe993dc9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSettingBool(string _settingContractName, string _settingPath, bool _value) returns()
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) PackProposalSettingBool(settingContractName string, settingPath string, value bool) []byte {
	enc, err := rocketDAONodeTrustedProposals.abi.Pack("proposalSettingBool", settingContractName, settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe993dc9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalSettingBool(string _settingContractName, string _settingPath, bool _value) returns()
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) TryPackProposalSettingBool(settingContractName string, settingPath string, value bool) ([]byte, error) {
	return rocketDAONodeTrustedProposals.abi.Pack("proposalSettingBool", settingContractName, settingPath, value)
}

// PackProposalSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xed1cd9f7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSettingUint(string _settingContractName, string _settingPath, uint256 _value) returns()
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) PackProposalSettingUint(settingContractName string, settingPath string, value *big.Int) []byte {
	enc, err := rocketDAONodeTrustedProposals.abi.Pack("proposalSettingUint", settingContractName, settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xed1cd9f7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalSettingUint(string _settingContractName, string _settingPath, uint256 _value) returns()
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) TryPackProposalSettingUint(settingContractName string, settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedProposals.abi.Pack("proposalSettingUint", settingContractName, settingPath, value)
}

// PackProposalUpgrade is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdfc970ef.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalUpgrade(string typeArg, string _name, string _contractAbi, address _contractAddress) returns()
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) PackProposalUpgrade(typeArg string, name string, contractAbi string, contractAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedProposals.abi.Pack("proposalUpgrade", typeArg, name, contractAbi, contractAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalUpgrade is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdfc970ef.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalUpgrade(string typeArg, string _name, string _contractAbi, address _contractAddress) returns()
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) TryPackProposalUpgrade(typeArg string, name string, contractAbi string, contractAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrustedProposals.abi.Pack("proposalUpgrade", typeArg, name, contractAbi, contractAddress)
}

// PackPropose is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd02b8976.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function propose(string _proposalMessage, bytes _payload) returns(uint256)
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) PackPropose(proposalMessage string, payload []byte) []byte {
	enc, err := rocketDAONodeTrustedProposals.abi.Pack("propose", proposalMessage, payload)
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
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) TryPackPropose(proposalMessage string, payload []byte) ([]byte, error) {
	return rocketDAONodeTrustedProposals.abi.Pack("propose", proposalMessage, payload)
}

// UnpackPropose is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd02b8976.
//
// Solidity: function propose(string _proposalMessage, bytes _payload) returns(uint256)
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) UnpackPropose(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedProposals.abi.Unpack("propose", data)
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
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) PackVersion() []byte {
	enc, err := rocketDAONodeTrustedProposals.abi.Pack("version")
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
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) TryPackVersion() ([]byte, error) {
	return rocketDAONodeTrustedProposals.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAONodeTrustedProposals.abi.Unpack("version", data)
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
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) PackVote(proposalID *big.Int, support bool) []byte {
	enc, err := rocketDAONodeTrustedProposals.abi.Pack("vote", proposalID, support)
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
func (rocketDAONodeTrustedProposals *RocketDAONodeTrustedProposals) TryPackVote(proposalID *big.Int, support bool) ([]byte, error) {
	return rocketDAONodeTrustedProposals.abi.Pack("vote", proposalID, support)
}
