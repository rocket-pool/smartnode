// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaonodetrusted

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

// RocketDAONodeTrustedMetaData contains all meta data concerning the RocketDAONodeTrusted contract.
var RocketDAONodeTrustedMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_confirmDisableBootstrapMode\",\"type\":\"bool\"}],\"name\":\"bootstrapDisable\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_id\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_url\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"bootstrapMember\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingContractName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"bootstrapSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingContractName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"bootstrapSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"typeArg\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_contractAbi\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_contractAddress\",\"type\":\"address\"}],\"name\":\"bootstrapUpgrade\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"decrementMemberUnbondedValidatorCount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBootstrapModeDisabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getMemberAt\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMemberCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getMemberID\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getMemberIsChallenged\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getMemberIsValid\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getMemberJoinedTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getMemberLastProposalTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMemberMinRequired\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_proposalType\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getMemberProposalExecutedTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMemberQuorumVotesRequired\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getMemberRPLBondAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getMemberUnbondedValidatorCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getMemberUrl\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"incrementMemberUnbondedValidatorCount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_id\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_url\",\"type\":\"string\"}],\"name\":\"memberJoinRequired\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAONodeTrusted",
}

// RocketDAONodeTrusted is an auto generated Go binding around an Ethereum contract.
type RocketDAONodeTrusted struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAONodeTrusted) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAONodeTrusted creates a new instance of RocketDAONodeTrusted.
func NewRocketDAONodeTrusted() *RocketDAONodeTrusted {
	parsed, err := RocketDAONodeTrustedMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAONodeTrusted{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAONodeTrusted) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackBootstrapDisable is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe1503944.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapDisable(bool _confirmDisableBootstrapMode) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackBootstrapDisable(confirmDisableBootstrapMode bool) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("bootstrapDisable", confirmDisableBootstrapMode)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapDisable is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe1503944.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapDisable(bool _confirmDisableBootstrapMode) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackBootstrapDisable(confirmDisableBootstrapMode bool) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("bootstrapDisable", confirmDisableBootstrapMode)
}

// PackBootstrapMember is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x48795904.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapMember(string _id, string _url, address _nodeAddress) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackBootstrapMember(id string, url string, nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("bootstrapMember", id, url, nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapMember is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x48795904.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapMember(string _id, string _url, address _nodeAddress) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackBootstrapMember(id string, url string, nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("bootstrapMember", id, url, nodeAddress)
}

// PackBootstrapSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc3edad14.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapSettingBool(string _settingContractName, string _settingPath, bool _value) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackBootstrapSettingBool(settingContractName string, settingPath string, value bool) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("bootstrapSettingBool", settingContractName, settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc3edad14.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapSettingBool(string _settingContractName, string _settingPath, bool _value) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackBootstrapSettingBool(settingContractName string, settingPath string, value bool) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("bootstrapSettingBool", settingContractName, settingPath, value)
}

// PackBootstrapSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb3b0db22.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapSettingUint(string _settingContractName, string _settingPath, uint256 _value) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackBootstrapSettingUint(settingContractName string, settingPath string, value *big.Int) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("bootstrapSettingUint", settingContractName, settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb3b0db22.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapSettingUint(string _settingContractName, string _settingPath, uint256 _value) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackBootstrapSettingUint(settingContractName string, settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("bootstrapSettingUint", settingContractName, settingPath, value)
}

// PackBootstrapUpgrade is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb0ad9a1e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapUpgrade(string typeArg, string _name, string _contractAbi, address _contractAddress) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackBootstrapUpgrade(typeArg string, name string, contractAbi string, contractAddress common.Address) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("bootstrapUpgrade", typeArg, name, contractAbi, contractAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapUpgrade is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb0ad9a1e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapUpgrade(string typeArg, string _name, string _contractAbi, address _contractAddress) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackBootstrapUpgrade(typeArg string, name string, contractAbi string, contractAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("bootstrapUpgrade", typeArg, name, contractAbi, contractAddress)
}

// PackDecrementMemberUnbondedValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54d28878.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function decrementMemberUnbondedValidatorCount(address _nodeAddress) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackDecrementMemberUnbondedValidatorCount(nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("decrementMemberUnbondedValidatorCount", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDecrementMemberUnbondedValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54d28878.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function decrementMemberUnbondedValidatorCount(address _nodeAddress) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackDecrementMemberUnbondedValidatorCount(nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("decrementMemberUnbondedValidatorCount", nodeAddress)
}

// PackGetBootstrapModeDisabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf54746e4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getBootstrapModeDisabled() view returns(bool)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackGetBootstrapModeDisabled() []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("getBootstrapModeDisabled")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetBootstrapModeDisabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf54746e4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getBootstrapModeDisabled() view returns(bool)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackGetBootstrapModeDisabled() ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("getBootstrapModeDisabled")
}

// UnpackGetBootstrapModeDisabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf54746e4.
//
// Solidity: function getBootstrapModeDisabled() view returns(bool)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackGetBootstrapModeDisabled(data []byte) (bool, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("getBootstrapModeDisabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetMemberAt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe992c817.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberAt(uint256 _index) view returns(address)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackGetMemberAt(index *big.Int) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("getMemberAt", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberAt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe992c817.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberAt(uint256 _index) view returns(address)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackGetMemberAt(index *big.Int) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("getMemberAt", index)
}

// UnpackGetMemberAt is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe992c817.
//
// Solidity: function getMemberAt(uint256 _index) view returns(address)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackGetMemberAt(data []byte) (common.Address, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("getMemberAt", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetMemberCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x997072f7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberCount() view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackGetMemberCount() []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("getMemberCount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x997072f7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberCount() view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackGetMemberCount() ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("getMemberCount")
}

// UnpackGetMemberCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x997072f7.
//
// Solidity: function getMemberCount() view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackGetMemberCount(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("getMemberCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMemberID is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3e2d45d1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberID(address _nodeAddress) view returns(string)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackGetMemberID(nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("getMemberID", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberID is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3e2d45d1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberID(address _nodeAddress) view returns(string)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackGetMemberID(nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("getMemberID", nodeAddress)
}

// UnpackGetMemberID is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3e2d45d1.
//
// Solidity: function getMemberID(address _nodeAddress) view returns(string)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackGetMemberID(data []byte) (string, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("getMemberID", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackGetMemberIsChallenged is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7a1b2327.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberIsChallenged(address _nodeAddress) view returns(bool)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackGetMemberIsChallenged(nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("getMemberIsChallenged", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberIsChallenged is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7a1b2327.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberIsChallenged(address _nodeAddress) view returns(bool)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackGetMemberIsChallenged(nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("getMemberIsChallenged", nodeAddress)
}

// UnpackGetMemberIsChallenged is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7a1b2327.
//
// Solidity: function getMemberIsChallenged(address _nodeAddress) view returns(bool)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackGetMemberIsChallenged(data []byte) (bool, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("getMemberIsChallenged", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetMemberIsValid is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5dc33bdd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberIsValid(address _nodeAddress) view returns(bool)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackGetMemberIsValid(nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("getMemberIsValid", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberIsValid is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5dc33bdd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberIsValid(address _nodeAddress) view returns(bool)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackGetMemberIsValid(nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("getMemberIsValid", nodeAddress)
}

// UnpackGetMemberIsValid is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5dc33bdd.
//
// Solidity: function getMemberIsValid(address _nodeAddress) view returns(bool)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackGetMemberIsValid(data []byte) (bool, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("getMemberIsValid", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetMemberJoinedTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5987956e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberJoinedTime(address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackGetMemberJoinedTime(nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("getMemberJoinedTime", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberJoinedTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5987956e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberJoinedTime(address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackGetMemberJoinedTime(nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("getMemberJoinedTime", nodeAddress)
}

// UnpackGetMemberJoinedTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5987956e.
//
// Solidity: function getMemberJoinedTime(address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackGetMemberJoinedTime(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("getMemberJoinedTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMemberLastProposalTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x51553095.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberLastProposalTime(address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackGetMemberLastProposalTime(nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("getMemberLastProposalTime", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberLastProposalTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x51553095.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberLastProposalTime(address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackGetMemberLastProposalTime(nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("getMemberLastProposalTime", nodeAddress)
}

// UnpackGetMemberLastProposalTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x51553095.
//
// Solidity: function getMemberLastProposalTime(address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackGetMemberLastProposalTime(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("getMemberLastProposalTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMemberMinRequired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1eb7b2a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberMinRequired() pure returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackGetMemberMinRequired() []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("getMemberMinRequired")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberMinRequired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1eb7b2a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberMinRequired() pure returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackGetMemberMinRequired() ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("getMemberMinRequired")
}

// UnpackGetMemberMinRequired is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc1eb7b2a.
//
// Solidity: function getMemberMinRequired() pure returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackGetMemberMinRequired(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("getMemberMinRequired", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMemberProposalExecutedTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x803f94e3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberProposalExecutedTime(string _proposalType, address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackGetMemberProposalExecutedTime(proposalType string, nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("getMemberProposalExecutedTime", proposalType, nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberProposalExecutedTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x803f94e3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberProposalExecutedTime(string _proposalType, address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackGetMemberProposalExecutedTime(proposalType string, nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("getMemberProposalExecutedTime", proposalType, nodeAddress)
}

// UnpackGetMemberProposalExecutedTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x803f94e3.
//
// Solidity: function getMemberProposalExecutedTime(string _proposalType, address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackGetMemberProposalExecutedTime(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("getMemberProposalExecutedTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMemberQuorumVotesRequired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x43906fea.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberQuorumVotesRequired() view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackGetMemberQuorumVotesRequired() []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("getMemberQuorumVotesRequired")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberQuorumVotesRequired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x43906fea.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberQuorumVotesRequired() view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackGetMemberQuorumVotesRequired() ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("getMemberQuorumVotesRequired")
}

// UnpackGetMemberQuorumVotesRequired is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x43906fea.
//
// Solidity: function getMemberQuorumVotesRequired() view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackGetMemberQuorumVotesRequired(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("getMemberQuorumVotesRequired", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMemberRPLBondAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x03c86bbd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberRPLBondAmount(address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackGetMemberRPLBondAmount(nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("getMemberRPLBondAmount", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberRPLBondAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x03c86bbd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberRPLBondAmount(address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackGetMemberRPLBondAmount(nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("getMemberRPLBondAmount", nodeAddress)
}

// UnpackGetMemberRPLBondAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x03c86bbd.
//
// Solidity: function getMemberRPLBondAmount(address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackGetMemberRPLBondAmount(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("getMemberRPLBondAmount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMemberUnbondedValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7d89846e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberUnbondedValidatorCount(address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackGetMemberUnbondedValidatorCount(nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("getMemberUnbondedValidatorCount", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberUnbondedValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7d89846e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberUnbondedValidatorCount(address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackGetMemberUnbondedValidatorCount(nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("getMemberUnbondedValidatorCount", nodeAddress)
}

// UnpackGetMemberUnbondedValidatorCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7d89846e.
//
// Solidity: function getMemberUnbondedValidatorCount(address _nodeAddress) view returns(uint256)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackGetMemberUnbondedValidatorCount(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("getMemberUnbondedValidatorCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMemberUrl is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8840fe0c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberUrl(address _nodeAddress) view returns(string)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackGetMemberUrl(nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("getMemberUrl", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberUrl is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8840fe0c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberUrl(address _nodeAddress) view returns(string)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackGetMemberUrl(nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("getMemberUrl", nodeAddress)
}

// UnpackGetMemberUrl is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8840fe0c.
//
// Solidity: function getMemberUrl(address _nodeAddress) view returns(string)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackGetMemberUrl(data []byte) (string, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("getMemberUrl", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackIncrementMemberUnbondedValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x72043ec4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function incrementMemberUnbondedValidatorCount(address _nodeAddress) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackIncrementMemberUnbondedValidatorCount(nodeAddress common.Address) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("incrementMemberUnbondedValidatorCount", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIncrementMemberUnbondedValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x72043ec4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function incrementMemberUnbondedValidatorCount(address _nodeAddress) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackIncrementMemberUnbondedValidatorCount(nodeAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("incrementMemberUnbondedValidatorCount", nodeAddress)
}

// PackMemberJoinRequired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x636e3e41.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function memberJoinRequired(string _id, string _url) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackMemberJoinRequired(id string, url string) []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("memberJoinRequired", id, url)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackMemberJoinRequired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x636e3e41.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function memberJoinRequired(string _id, string _url) returns()
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackMemberJoinRequired(id string, url string) ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("memberJoinRequired", id, url)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) PackVersion() []byte {
	enc, err := rocketDAONodeTrusted.abi.Pack("version")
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
func (rocketDAONodeTrusted *RocketDAONodeTrusted) TryPackVersion() ([]byte, error) {
	return rocketDAONodeTrusted.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrusted *RocketDAONodeTrusted) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAONodeTrusted.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
