// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaoprotocolproposals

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

// RocketDAOProtocolProposalsMetaData contains all meta data concerning the RocketDAOProtocolProposals contract.
var RocketDAOProtocolProposalsMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"id\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"memberAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalSecurityInvite\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"memberAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalSecurityKick\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"memberAddresses\",\"type\":\"address[]\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalSecurityKickMulti\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"existingMemberAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"newMemberId\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newMemberAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalSecurityReplace\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingContractName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingPath\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"value\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalSettingAddress\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingContractName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingPath\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"value\",\"type\":\"address[]\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalSettingAddressList\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingContractName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingPath\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"value\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalSettingBool\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"trustedNodePercent\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"protocolPercent\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nodePercent\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalSettingRewardsClaimers\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingContractName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingPath\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalSettingUint\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_id\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_memberAddress\",\"type\":\"address\"}],\"name\":\"proposalSecurityInvite\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_memberAddress\",\"type\":\"address\"}],\"name\":\"proposalSecurityKick\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_memberAddresses\",\"type\":\"address[]\"}],\"name\":\"proposalSecurityKickMulti\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_existingMemberAddress\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"_newMemberId\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_newMemberAddress\",\"type\":\"address\"}],\"name\":\"proposalSecurityReplace\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingContractName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"proposalSettingAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingContractName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address[]\",\"name\":\"_value\",\"type\":\"address[]\"}],\"name\":\"proposalSettingAddressList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingContractName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"proposalSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string[]\",\"name\":\"_settingContractNames\",\"type\":\"string[]\"},{\"internalType\":\"string[]\",\"name\":\"_settingPaths\",\"type\":\"string[]\"},{\"internalType\":\"enumSettingType[]\",\"name\":\"_types\",\"type\":\"uint8[]\"},{\"internalType\":\"bytes[]\",\"name\":\"_data\",\"type\":\"bytes[]\"}],\"name\":\"proposalSettingMulti\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_trustedNodePercent\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_protocolPercent\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_nodePercent\",\"type\":\"uint256\"}],\"name\":\"proposalSettingRewardsClaimers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingContractName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"proposalSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_contractName\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_recipientAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amountPerPeriod\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_periodLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_startTime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_numPeriods\",\"type\":\"uint256\"}],\"name\":\"proposalTreasuryNewContract\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_invoiceID\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_recipientAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"proposalTreasuryOneTimeSpend\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_contractName\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_recipientAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amountPerPeriod\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_periodLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_numPeriods\",\"type\":\"uint256\"}],\"name\":\"proposalTreasuryUpdateContract\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAOProtocolProposals",
}

// RocketDAOProtocolProposals is an auto generated Go binding around an Ethereum contract.
type RocketDAOProtocolProposals struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOProtocolProposals) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOProtocolProposals creates a new instance of RocketDAOProtocolProposals.
func NewRocketDAOProtocolProposals() *RocketDAOProtocolProposals {
	parsed, err := RocketDAOProtocolProposalsMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOProtocolProposals{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOProtocolProposals) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackProposalSecurityInvite is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf944c19f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSecurityInvite(string _id, address _memberAddress) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackProposalSecurityInvite(id string, memberAddress common.Address) []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("proposalSecurityInvite", id, memberAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalSecurityInvite is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf944c19f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalSecurityInvite(string _id, address _memberAddress) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) TryPackProposalSecurityInvite(id string, memberAddress common.Address) ([]byte, error) {
	return rocketDAOProtocolProposals.abi.Pack("proposalSecurityInvite", id, memberAddress)
}

// PackProposalSecurityKick is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcb6bff3a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSecurityKick(address _memberAddress) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackProposalSecurityKick(memberAddress common.Address) []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("proposalSecurityKick", memberAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalSecurityKick is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcb6bff3a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalSecurityKick(address _memberAddress) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) TryPackProposalSecurityKick(memberAddress common.Address) ([]byte, error) {
	return rocketDAOProtocolProposals.abi.Pack("proposalSecurityKick", memberAddress)
}

// PackProposalSecurityKickMulti is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7f0b2871.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSecurityKickMulti(address[] _memberAddresses) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackProposalSecurityKickMulti(memberAddresses []common.Address) []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("proposalSecurityKickMulti", memberAddresses)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalSecurityKickMulti is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7f0b2871.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalSecurityKickMulti(address[] _memberAddresses) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) TryPackProposalSecurityKickMulti(memberAddresses []common.Address) ([]byte, error) {
	return rocketDAOProtocolProposals.abi.Pack("proposalSecurityKickMulti", memberAddresses)
}

// PackProposalSecurityReplace is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x25cad59b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSecurityReplace(address _existingMemberAddress, string _newMemberId, address _newMemberAddress) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackProposalSecurityReplace(existingMemberAddress common.Address, newMemberId string, newMemberAddress common.Address) []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("proposalSecurityReplace", existingMemberAddress, newMemberId, newMemberAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalSecurityReplace is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x25cad59b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalSecurityReplace(address _existingMemberAddress, string _newMemberId, address _newMemberAddress) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) TryPackProposalSecurityReplace(existingMemberAddress common.Address, newMemberId string, newMemberAddress common.Address) ([]byte, error) {
	return rocketDAOProtocolProposals.abi.Pack("proposalSecurityReplace", existingMemberAddress, newMemberId, newMemberAddress)
}

// PackProposalSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0643072a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSettingAddress(string _settingContractName, string _settingPath, address _value) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackProposalSettingAddress(settingContractName string, settingPath string, value common.Address) []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("proposalSettingAddress", settingContractName, settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0643072a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalSettingAddress(string _settingContractName, string _settingPath, address _value) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) TryPackProposalSettingAddress(settingContractName string, settingPath string, value common.Address) ([]byte, error) {
	return rocketDAOProtocolProposals.abi.Pack("proposalSettingAddress", settingContractName, settingPath, value)
}

// PackProposalSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7eb4702d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSettingAddressList(string _settingContractName, string _settingPath, address[] _value) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackProposalSettingAddressList(settingContractName string, settingPath string, value []common.Address) []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("proposalSettingAddressList", settingContractName, settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7eb4702d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalSettingAddressList(string _settingContractName, string _settingPath, address[] _value) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) TryPackProposalSettingAddressList(settingContractName string, settingPath string, value []common.Address) ([]byte, error) {
	return rocketDAOProtocolProposals.abi.Pack("proposalSettingAddressList", settingContractName, settingPath, value)
}

// PackProposalSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe993dc9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSettingBool(string _settingContractName, string _settingPath, bool _value) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackProposalSettingBool(settingContractName string, settingPath string, value bool) []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("proposalSettingBool", settingContractName, settingPath, value)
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
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) TryPackProposalSettingBool(settingContractName string, settingPath string, value bool) ([]byte, error) {
	return rocketDAOProtocolProposals.abi.Pack("proposalSettingBool", settingContractName, settingPath, value)
}

// PackProposalSettingMulti is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x56e3d249.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSettingMulti(string[] _settingContractNames, string[] _settingPaths, uint8[] _types, bytes[] _data) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackProposalSettingMulti(settingContractNames []string, settingPaths []string, types []uint8, data [][]byte) []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("proposalSettingMulti", settingContractNames, settingPaths, types, data)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalSettingMulti is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x56e3d249.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalSettingMulti(string[] _settingContractNames, string[] _settingPaths, uint8[] _types, bytes[] _data) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) TryPackProposalSettingMulti(settingContractNames []string, settingPaths []string, types []uint8, data [][]byte) ([]byte, error) {
	return rocketDAOProtocolProposals.abi.Pack("proposalSettingMulti", settingContractNames, settingPaths, types, data)
}

// PackProposalSettingRewardsClaimers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7727fe62.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSettingRewardsClaimers(uint256 _trustedNodePercent, uint256 _protocolPercent, uint256 _nodePercent) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackProposalSettingRewardsClaimers(trustedNodePercent *big.Int, protocolPercent *big.Int, nodePercent *big.Int) []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("proposalSettingRewardsClaimers", trustedNodePercent, protocolPercent, nodePercent)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalSettingRewardsClaimers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7727fe62.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalSettingRewardsClaimers(uint256 _trustedNodePercent, uint256 _protocolPercent, uint256 _nodePercent) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) TryPackProposalSettingRewardsClaimers(trustedNodePercent *big.Int, protocolPercent *big.Int, nodePercent *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposals.abi.Pack("proposalSettingRewardsClaimers", trustedNodePercent, protocolPercent, nodePercent)
}

// PackProposalSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xed1cd9f7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalSettingUint(string _settingContractName, string _settingPath, uint256 _value) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackProposalSettingUint(settingContractName string, settingPath string, value *big.Int) []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("proposalSettingUint", settingContractName, settingPath, value)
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
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) TryPackProposalSettingUint(settingContractName string, settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposals.abi.Pack("proposalSettingUint", settingContractName, settingPath, value)
}

// PackProposalTreasuryNewContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x896bdda8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalTreasuryNewContract(string _contractName, address _recipientAddress, uint256 _amountPerPeriod, uint256 _periodLength, uint256 _startTime, uint256 _numPeriods) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackProposalTreasuryNewContract(contractName string, recipientAddress common.Address, amountPerPeriod *big.Int, periodLength *big.Int, startTime *big.Int, numPeriods *big.Int) []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("proposalTreasuryNewContract", contractName, recipientAddress, amountPerPeriod, periodLength, startTime, numPeriods)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalTreasuryNewContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x896bdda8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalTreasuryNewContract(string _contractName, address _recipientAddress, uint256 _amountPerPeriod, uint256 _periodLength, uint256 _startTime, uint256 _numPeriods) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) TryPackProposalTreasuryNewContract(contractName string, recipientAddress common.Address, amountPerPeriod *big.Int, periodLength *big.Int, startTime *big.Int, numPeriods *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposals.abi.Pack("proposalTreasuryNewContract", contractName, recipientAddress, amountPerPeriod, periodLength, startTime, numPeriods)
}

// PackProposalTreasuryOneTimeSpend is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3edb05f7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalTreasuryOneTimeSpend(string _invoiceID, address _recipientAddress, uint256 _amount) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackProposalTreasuryOneTimeSpend(invoiceID string, recipientAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("proposalTreasuryOneTimeSpend", invoiceID, recipientAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalTreasuryOneTimeSpend is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3edb05f7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalTreasuryOneTimeSpend(string _invoiceID, address _recipientAddress, uint256 _amount) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) TryPackProposalTreasuryOneTimeSpend(invoiceID string, recipientAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposals.abi.Pack("proposalTreasuryOneTimeSpend", invoiceID, recipientAddress, amount)
}

// PackProposalTreasuryUpdateContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x811ffb2a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalTreasuryUpdateContract(string _contractName, address _recipientAddress, uint256 _amountPerPeriod, uint256 _periodLength, uint256 _numPeriods) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackProposalTreasuryUpdateContract(contractName string, recipientAddress common.Address, amountPerPeriod *big.Int, periodLength *big.Int, numPeriods *big.Int) []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("proposalTreasuryUpdateContract", contractName, recipientAddress, amountPerPeriod, periodLength, numPeriods)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalTreasuryUpdateContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x811ffb2a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalTreasuryUpdateContract(string _contractName, address _recipientAddress, uint256 _amountPerPeriod, uint256 _periodLength, uint256 _numPeriods) returns()
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) TryPackProposalTreasuryUpdateContract(contractName string, recipientAddress common.Address, amountPerPeriod *big.Int, periodLength *big.Int, numPeriods *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposals.abi.Pack("proposalTreasuryUpdateContract", contractName, recipientAddress, amountPerPeriod, periodLength, numPeriods)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) PackVersion() []byte {
	enc, err := rocketDAOProtocolProposals.abi.Pack("version")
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
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) TryPackVersion() ([]byte, error) {
	return rocketDAOProtocolProposals.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolProposals.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketDAOProtocolProposalsProposalSecurityInvite represents a ProposalSecurityInvite event raised by the RocketDAOProtocolProposals contract.
type RocketDAOProtocolProposalsProposalSecurityInvite struct {
	Id            string
	MemberAddress common.Address
	Time          *big.Int
	Raw           *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalsProposalSecurityInviteEventName = "ProposalSecurityInvite"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalsProposalSecurityInvite) ContractEventName() string {
	return RocketDAOProtocolProposalsProposalSecurityInviteEventName
}

// UnpackProposalSecurityInviteEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalSecurityInvite(string id, address memberAddress, uint256 time)
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) UnpackProposalSecurityInviteEvent(log *types.Log) (*RocketDAOProtocolProposalsProposalSecurityInvite, error) {
	event := "ProposalSecurityInvite"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposals.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalsProposalSecurityInvite)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposals.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposals.abi.Events[event].Inputs {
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

// RocketDAOProtocolProposalsProposalSecurityKick represents a ProposalSecurityKick event raised by the RocketDAOProtocolProposals contract.
type RocketDAOProtocolProposalsProposalSecurityKick struct {
	MemberAddress common.Address
	Time          *big.Int
	Raw           *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalsProposalSecurityKickEventName = "ProposalSecurityKick"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalsProposalSecurityKick) ContractEventName() string {
	return RocketDAOProtocolProposalsProposalSecurityKickEventName
}

// UnpackProposalSecurityKickEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalSecurityKick(address memberAddress, uint256 time)
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) UnpackProposalSecurityKickEvent(log *types.Log) (*RocketDAOProtocolProposalsProposalSecurityKick, error) {
	event := "ProposalSecurityKick"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposals.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalsProposalSecurityKick)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposals.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposals.abi.Events[event].Inputs {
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

// RocketDAOProtocolProposalsProposalSecurityKickMulti represents a ProposalSecurityKickMulti event raised by the RocketDAOProtocolProposals contract.
type RocketDAOProtocolProposalsProposalSecurityKickMulti struct {
	MemberAddresses []common.Address
	Time            *big.Int
	Raw             *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalsProposalSecurityKickMultiEventName = "ProposalSecurityKickMulti"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalsProposalSecurityKickMulti) ContractEventName() string {
	return RocketDAOProtocolProposalsProposalSecurityKickMultiEventName
}

// UnpackProposalSecurityKickMultiEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalSecurityKickMulti(address[] memberAddresses, uint256 time)
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) UnpackProposalSecurityKickMultiEvent(log *types.Log) (*RocketDAOProtocolProposalsProposalSecurityKickMulti, error) {
	event := "ProposalSecurityKickMulti"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposals.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalsProposalSecurityKickMulti)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposals.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposals.abi.Events[event].Inputs {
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

// RocketDAOProtocolProposalsProposalSecurityReplace represents a ProposalSecurityReplace event raised by the RocketDAOProtocolProposals contract.
type RocketDAOProtocolProposalsProposalSecurityReplace struct {
	ExistingMemberAddress common.Address
	NewMemberId           string
	NewMemberAddress      common.Address
	Time                  *big.Int
	Raw                   *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalsProposalSecurityReplaceEventName = "ProposalSecurityReplace"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalsProposalSecurityReplace) ContractEventName() string {
	return RocketDAOProtocolProposalsProposalSecurityReplaceEventName
}

// UnpackProposalSecurityReplaceEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalSecurityReplace(address existingMemberAddress, string newMemberId, address newMemberAddress, uint256 time)
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) UnpackProposalSecurityReplaceEvent(log *types.Log) (*RocketDAOProtocolProposalsProposalSecurityReplace, error) {
	event := "ProposalSecurityReplace"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposals.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalsProposalSecurityReplace)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposals.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposals.abi.Events[event].Inputs {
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

// RocketDAOProtocolProposalsProposalSettingAddress represents a ProposalSettingAddress event raised by the RocketDAOProtocolProposals contract.
type RocketDAOProtocolProposalsProposalSettingAddress struct {
	SettingContractName string
	SettingPath         string
	Value               common.Address
	Time                *big.Int
	Raw                 *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalsProposalSettingAddressEventName = "ProposalSettingAddress"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalsProposalSettingAddress) ContractEventName() string {
	return RocketDAOProtocolProposalsProposalSettingAddressEventName
}

// UnpackProposalSettingAddressEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalSettingAddress(string settingContractName, string settingPath, address value, uint256 time)
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) UnpackProposalSettingAddressEvent(log *types.Log) (*RocketDAOProtocolProposalsProposalSettingAddress, error) {
	event := "ProposalSettingAddress"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposals.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalsProposalSettingAddress)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposals.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposals.abi.Events[event].Inputs {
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

// RocketDAOProtocolProposalsProposalSettingAddressList represents a ProposalSettingAddressList event raised by the RocketDAOProtocolProposals contract.
type RocketDAOProtocolProposalsProposalSettingAddressList struct {
	SettingContractName string
	SettingPath         string
	Value               []common.Address
	Time                *big.Int
	Raw                 *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalsProposalSettingAddressListEventName = "ProposalSettingAddressList"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalsProposalSettingAddressList) ContractEventName() string {
	return RocketDAOProtocolProposalsProposalSettingAddressListEventName
}

// UnpackProposalSettingAddressListEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalSettingAddressList(string settingContractName, string settingPath, address[] value, uint256 time)
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) UnpackProposalSettingAddressListEvent(log *types.Log) (*RocketDAOProtocolProposalsProposalSettingAddressList, error) {
	event := "ProposalSettingAddressList"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposals.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalsProposalSettingAddressList)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposals.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposals.abi.Events[event].Inputs {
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

// RocketDAOProtocolProposalsProposalSettingBool represents a ProposalSettingBool event raised by the RocketDAOProtocolProposals contract.
type RocketDAOProtocolProposalsProposalSettingBool struct {
	SettingContractName string
	SettingPath         string
	Value               bool
	Time                *big.Int
	Raw                 *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalsProposalSettingBoolEventName = "ProposalSettingBool"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalsProposalSettingBool) ContractEventName() string {
	return RocketDAOProtocolProposalsProposalSettingBoolEventName
}

// UnpackProposalSettingBoolEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalSettingBool(string settingContractName, string settingPath, bool value, uint256 time)
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) UnpackProposalSettingBoolEvent(log *types.Log) (*RocketDAOProtocolProposalsProposalSettingBool, error) {
	event := "ProposalSettingBool"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposals.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalsProposalSettingBool)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposals.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposals.abi.Events[event].Inputs {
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

// RocketDAOProtocolProposalsProposalSettingRewardsClaimers represents a ProposalSettingRewardsClaimers event raised by the RocketDAOProtocolProposals contract.
type RocketDAOProtocolProposalsProposalSettingRewardsClaimers struct {
	TrustedNodePercent *big.Int
	ProtocolPercent    *big.Int
	NodePercent        *big.Int
	Time               *big.Int
	Raw                *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalsProposalSettingRewardsClaimersEventName = "ProposalSettingRewardsClaimers"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalsProposalSettingRewardsClaimers) ContractEventName() string {
	return RocketDAOProtocolProposalsProposalSettingRewardsClaimersEventName
}

// UnpackProposalSettingRewardsClaimersEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalSettingRewardsClaimers(uint256 trustedNodePercent, uint256 protocolPercent, uint256 nodePercent, uint256 time)
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) UnpackProposalSettingRewardsClaimersEvent(log *types.Log) (*RocketDAOProtocolProposalsProposalSettingRewardsClaimers, error) {
	event := "ProposalSettingRewardsClaimers"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposals.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalsProposalSettingRewardsClaimers)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposals.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposals.abi.Events[event].Inputs {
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

// RocketDAOProtocolProposalsProposalSettingUint represents a ProposalSettingUint event raised by the RocketDAOProtocolProposals contract.
type RocketDAOProtocolProposalsProposalSettingUint struct {
	SettingContractName string
	SettingPath         string
	Value               *big.Int
	Time                *big.Int
	Raw                 *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalsProposalSettingUintEventName = "ProposalSettingUint"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalsProposalSettingUint) ContractEventName() string {
	return RocketDAOProtocolProposalsProposalSettingUintEventName
}

// UnpackProposalSettingUintEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalSettingUint(string settingContractName, string settingPath, uint256 value, uint256 time)
func (rocketDAOProtocolProposals *RocketDAOProtocolProposals) UnpackProposalSettingUintEvent(log *types.Log) (*RocketDAOProtocolProposalsProposalSettingUint, error) {
	event := "ProposalSettingUint"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposals.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalsProposalSettingUint)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposals.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposals.abi.Events[event].Inputs {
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
