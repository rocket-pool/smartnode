// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaoprotocol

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

// RocketDAOProtocolMetaData contains all meta data concerning the RocketDAOProtocol contract.
var RocketDAOProtocolMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BootstrapDisabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"block\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BootstrapProtocolDAOEnabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"id\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"memberAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BootstrapSecurityInvite\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"memberAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BootstrapSecurityKick\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingContractName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingPath\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"value\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BootstrapSettingAddress\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingContractName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingPath\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"value\",\"type\":\"address[]\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BootstrapSettingAddressList\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingContractName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingPath\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"value\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BootstrapSettingBool\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"trustedNodePercent\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"protocolPercent\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nodePercent\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BootstrapSettingClaimers\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string[]\",\"name\":\"settingContractNames\",\"type\":\"string[]\"},{\"indexed\":false,\"internalType\":\"string[]\",\"name\":\"settingPaths\",\"type\":\"string[]\"},{\"indexed\":false,\"internalType\":\"enumSettingType[]\",\"name\":\"types\",\"type\":\"uint8[]\"},{\"indexed\":false,\"internalType\":\"bytes[]\",\"name\":\"values\",\"type\":\"bytes[]\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BootstrapSettingMulti\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingContractName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"settingPath\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BootstrapSettingUint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"invoiceID\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"recipientAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BootstrapSpendTreasury\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"contractName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"recipientAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountPerPeriod\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"periodLength\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"startTime\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"numPeriods\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BootstrapTreasuryNewContract\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"contractName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"recipientAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountPerPeriod\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"periodLength\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"numPeriods\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BootstrapTreasuryUpdateContract\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_confirmDisableBootstrapMode\",\"type\":\"bool\"}],\"name\":\"bootstrapDisable\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"bootstrapEnableGovernance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_id\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_memberAddress\",\"type\":\"address\"}],\"name\":\"bootstrapSecurityInvite\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_memberAddress\",\"type\":\"address\"}],\"name\":\"bootstrapSecurityKick\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingContractName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"bootstrapSettingAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingContractName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address[]\",\"name\":\"_value\",\"type\":\"address[]\"}],\"name\":\"bootstrapSettingAddressList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingContractName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"bootstrapSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_trustedNodePercent\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_protocolPercent\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_nodePercent\",\"type\":\"uint256\"}],\"name\":\"bootstrapSettingClaimers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string[]\",\"name\":\"_settingContractNames\",\"type\":\"string[]\"},{\"internalType\":\"string[]\",\"name\":\"_settingPaths\",\"type\":\"string[]\"},{\"internalType\":\"enumSettingType[]\",\"name\":\"_types\",\"type\":\"uint8[]\"},{\"internalType\":\"bytes[]\",\"name\":\"_values\",\"type\":\"bytes[]\"}],\"name\":\"bootstrapSettingMulti\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingContractName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"bootstrapSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_invoiceID\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_recipientAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"bootstrapSpendTreasury\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_contractName\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_recipientAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amountPerPeriod\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_periodLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_startTime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_numPeriods\",\"type\":\"uint256\"}],\"name\":\"bootstrapTreasuryNewContract\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_contractName\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_recipientAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amountPerPeriod\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_periodLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_numPeriods\",\"type\":\"uint256\"}],\"name\":\"bootstrapTreasuryUpdateContract\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBootstrapModeDisabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getMemberLastProposalTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAOProtocol",
}

// RocketDAOProtocol is an auto generated Go binding around an Ethereum contract.
type RocketDAOProtocol struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOProtocol) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOProtocol creates a new instance of RocketDAOProtocol.
func NewRocketDAOProtocol() *RocketDAOProtocol {
	parsed, err := RocketDAOProtocolMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOProtocol{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOProtocol) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOProtocol *RocketDAOProtocol) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOProtocol.abi.Pack("", _rocketStorageAddress)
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
func (rocketDAOProtocol *RocketDAOProtocol) PackBootstrapDisable(confirmDisableBootstrapMode bool) []byte {
	enc, err := rocketDAOProtocol.abi.Pack("bootstrapDisable", confirmDisableBootstrapMode)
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
func (rocketDAOProtocol *RocketDAOProtocol) TryPackBootstrapDisable(confirmDisableBootstrapMode bool) ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("bootstrapDisable", confirmDisableBootstrapMode)
}

// PackBootstrapEnableGovernance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4c90fd09.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapEnableGovernance() returns()
func (rocketDAOProtocol *RocketDAOProtocol) PackBootstrapEnableGovernance() []byte {
	enc, err := rocketDAOProtocol.abi.Pack("bootstrapEnableGovernance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapEnableGovernance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4c90fd09.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapEnableGovernance() returns()
func (rocketDAOProtocol *RocketDAOProtocol) TryPackBootstrapEnableGovernance() ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("bootstrapEnableGovernance")
}

// PackBootstrapSecurityInvite is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8048b661.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapSecurityInvite(string _id, address _memberAddress) returns()
func (rocketDAOProtocol *RocketDAOProtocol) PackBootstrapSecurityInvite(id string, memberAddress common.Address) []byte {
	enc, err := rocketDAOProtocol.abi.Pack("bootstrapSecurityInvite", id, memberAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapSecurityInvite is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8048b661.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapSecurityInvite(string _id, address _memberAddress) returns()
func (rocketDAOProtocol *RocketDAOProtocol) TryPackBootstrapSecurityInvite(id string, memberAddress common.Address) ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("bootstrapSecurityInvite", id, memberAddress)
}

// PackBootstrapSecurityKick is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf484a22d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapSecurityKick(address _memberAddress) returns()
func (rocketDAOProtocol *RocketDAOProtocol) PackBootstrapSecurityKick(memberAddress common.Address) []byte {
	enc, err := rocketDAOProtocol.abi.Pack("bootstrapSecurityKick", memberAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapSecurityKick is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf484a22d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapSecurityKick(address _memberAddress) returns()
func (rocketDAOProtocol *RocketDAOProtocol) TryPackBootstrapSecurityKick(memberAddress common.Address) ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("bootstrapSecurityKick", memberAddress)
}

// PackBootstrapSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x884c62d9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapSettingAddress(string _settingContractName, string _settingPath, address _value) returns()
func (rocketDAOProtocol *RocketDAOProtocol) PackBootstrapSettingAddress(settingContractName string, settingPath string, value common.Address) []byte {
	enc, err := rocketDAOProtocol.abi.Pack("bootstrapSettingAddress", settingContractName, settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x884c62d9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapSettingAddress(string _settingContractName, string _settingPath, address _value) returns()
func (rocketDAOProtocol *RocketDAOProtocol) TryPackBootstrapSettingAddress(settingContractName string, settingPath string, value common.Address) ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("bootstrapSettingAddress", settingContractName, settingPath, value)
}

// PackBootstrapSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5825b831.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapSettingAddressList(string _settingContractName, string _settingPath, address[] _value) returns()
func (rocketDAOProtocol *RocketDAOProtocol) PackBootstrapSettingAddressList(settingContractName string, settingPath string, value []common.Address) []byte {
	enc, err := rocketDAOProtocol.abi.Pack("bootstrapSettingAddressList", settingContractName, settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5825b831.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapSettingAddressList(string _settingContractName, string _settingPath, address[] _value) returns()
func (rocketDAOProtocol *RocketDAOProtocol) TryPackBootstrapSettingAddressList(settingContractName string, settingPath string, value []common.Address) ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("bootstrapSettingAddressList", settingContractName, settingPath, value)
}

// PackBootstrapSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc3edad14.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapSettingBool(string _settingContractName, string _settingPath, bool _value) returns()
func (rocketDAOProtocol *RocketDAOProtocol) PackBootstrapSettingBool(settingContractName string, settingPath string, value bool) []byte {
	enc, err := rocketDAOProtocol.abi.Pack("bootstrapSettingBool", settingContractName, settingPath, value)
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
func (rocketDAOProtocol *RocketDAOProtocol) TryPackBootstrapSettingBool(settingContractName string, settingPath string, value bool) ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("bootstrapSettingBool", settingContractName, settingPath, value)
}

// PackBootstrapSettingClaimers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7cdab916.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapSettingClaimers(uint256 _trustedNodePercent, uint256 _protocolPercent, uint256 _nodePercent) returns()
func (rocketDAOProtocol *RocketDAOProtocol) PackBootstrapSettingClaimers(trustedNodePercent *big.Int, protocolPercent *big.Int, nodePercent *big.Int) []byte {
	enc, err := rocketDAOProtocol.abi.Pack("bootstrapSettingClaimers", trustedNodePercent, protocolPercent, nodePercent)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapSettingClaimers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7cdab916.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapSettingClaimers(uint256 _trustedNodePercent, uint256 _protocolPercent, uint256 _nodePercent) returns()
func (rocketDAOProtocol *RocketDAOProtocol) TryPackBootstrapSettingClaimers(trustedNodePercent *big.Int, protocolPercent *big.Int, nodePercent *big.Int) ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("bootstrapSettingClaimers", trustedNodePercent, protocolPercent, nodePercent)
}

// PackBootstrapSettingMulti is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x66a90077.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapSettingMulti(string[] _settingContractNames, string[] _settingPaths, uint8[] _types, bytes[] _values) returns()
func (rocketDAOProtocol *RocketDAOProtocol) PackBootstrapSettingMulti(settingContractNames []string, settingPaths []string, types []uint8, values [][]byte) []byte {
	enc, err := rocketDAOProtocol.abi.Pack("bootstrapSettingMulti", settingContractNames, settingPaths, types, values)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapSettingMulti is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x66a90077.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapSettingMulti(string[] _settingContractNames, string[] _settingPaths, uint8[] _types, bytes[] _values) returns()
func (rocketDAOProtocol *RocketDAOProtocol) TryPackBootstrapSettingMulti(settingContractNames []string, settingPaths []string, types []uint8, values [][]byte) ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("bootstrapSettingMulti", settingContractNames, settingPaths, types, values)
}

// PackBootstrapSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb3b0db22.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapSettingUint(string _settingContractName, string _settingPath, uint256 _value) returns()
func (rocketDAOProtocol *RocketDAOProtocol) PackBootstrapSettingUint(settingContractName string, settingPath string, value *big.Int) []byte {
	enc, err := rocketDAOProtocol.abi.Pack("bootstrapSettingUint", settingContractName, settingPath, value)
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
func (rocketDAOProtocol *RocketDAOProtocol) TryPackBootstrapSettingUint(settingContractName string, settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("bootstrapSettingUint", settingContractName, settingPath, value)
}

// PackBootstrapSpendTreasury is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfac77ec7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapSpendTreasury(string _invoiceID, address _recipientAddress, uint256 _amount) returns()
func (rocketDAOProtocol *RocketDAOProtocol) PackBootstrapSpendTreasury(invoiceID string, recipientAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketDAOProtocol.abi.Pack("bootstrapSpendTreasury", invoiceID, recipientAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapSpendTreasury is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfac77ec7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapSpendTreasury(string _invoiceID, address _recipientAddress, uint256 _amount) returns()
func (rocketDAOProtocol *RocketDAOProtocol) TryPackBootstrapSpendTreasury(invoiceID string, recipientAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("bootstrapSpendTreasury", invoiceID, recipientAddress, amount)
}

// PackBootstrapTreasuryNewContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3c94d31e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapTreasuryNewContract(string _contractName, address _recipientAddress, uint256 _amountPerPeriod, uint256 _periodLength, uint256 _startTime, uint256 _numPeriods) returns()
func (rocketDAOProtocol *RocketDAOProtocol) PackBootstrapTreasuryNewContract(contractName string, recipientAddress common.Address, amountPerPeriod *big.Int, periodLength *big.Int, startTime *big.Int, numPeriods *big.Int) []byte {
	enc, err := rocketDAOProtocol.abi.Pack("bootstrapTreasuryNewContract", contractName, recipientAddress, amountPerPeriod, periodLength, startTime, numPeriods)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapTreasuryNewContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3c94d31e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapTreasuryNewContract(string _contractName, address _recipientAddress, uint256 _amountPerPeriod, uint256 _periodLength, uint256 _startTime, uint256 _numPeriods) returns()
func (rocketDAOProtocol *RocketDAOProtocol) TryPackBootstrapTreasuryNewContract(contractName string, recipientAddress common.Address, amountPerPeriod *big.Int, periodLength *big.Int, startTime *big.Int, numPeriods *big.Int) ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("bootstrapTreasuryNewContract", contractName, recipientAddress, amountPerPeriod, periodLength, startTime, numPeriods)
}

// PackBootstrapTreasuryUpdateContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4a102ac6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapTreasuryUpdateContract(string _contractName, address _recipientAddress, uint256 _amountPerPeriod, uint256 _periodLength, uint256 _numPeriods) returns()
func (rocketDAOProtocol *RocketDAOProtocol) PackBootstrapTreasuryUpdateContract(contractName string, recipientAddress common.Address, amountPerPeriod *big.Int, periodLength *big.Int, numPeriods *big.Int) []byte {
	enc, err := rocketDAOProtocol.abi.Pack("bootstrapTreasuryUpdateContract", contractName, recipientAddress, amountPerPeriod, periodLength, numPeriods)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapTreasuryUpdateContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4a102ac6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapTreasuryUpdateContract(string _contractName, address _recipientAddress, uint256 _amountPerPeriod, uint256 _periodLength, uint256 _numPeriods) returns()
func (rocketDAOProtocol *RocketDAOProtocol) TryPackBootstrapTreasuryUpdateContract(contractName string, recipientAddress common.Address, amountPerPeriod *big.Int, periodLength *big.Int, numPeriods *big.Int) ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("bootstrapTreasuryUpdateContract", contractName, recipientAddress, amountPerPeriod, periodLength, numPeriods)
}

// PackGetBootstrapModeDisabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf54746e4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getBootstrapModeDisabled() view returns(bool)
func (rocketDAOProtocol *RocketDAOProtocol) PackGetBootstrapModeDisabled() []byte {
	enc, err := rocketDAOProtocol.abi.Pack("getBootstrapModeDisabled")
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
func (rocketDAOProtocol *RocketDAOProtocol) TryPackGetBootstrapModeDisabled() ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("getBootstrapModeDisabled")
}

// UnpackGetBootstrapModeDisabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf54746e4.
//
// Solidity: function getBootstrapModeDisabled() view returns(bool)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackGetBootstrapModeDisabled(data []byte) (bool, error) {
	out, err := rocketDAOProtocol.abi.Unpack("getBootstrapModeDisabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetMemberLastProposalTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x51553095.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberLastProposalTime(address _nodeAddress) view returns(uint256)
func (rocketDAOProtocol *RocketDAOProtocol) PackGetMemberLastProposalTime(nodeAddress common.Address) []byte {
	enc, err := rocketDAOProtocol.abi.Pack("getMemberLastProposalTime", nodeAddress)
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
func (rocketDAOProtocol *RocketDAOProtocol) TryPackGetMemberLastProposalTime(nodeAddress common.Address) ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("getMemberLastProposalTime", nodeAddress)
}

// UnpackGetMemberLastProposalTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x51553095.
//
// Solidity: function getMemberLastProposalTime(address _nodeAddress) view returns(uint256)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackGetMemberLastProposalTime(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocol.abi.Unpack("getMemberLastProposalTime", data)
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
func (rocketDAOProtocol *RocketDAOProtocol) PackVersion() []byte {
	enc, err := rocketDAOProtocol.abi.Pack("version")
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
func (rocketDAOProtocol *RocketDAOProtocol) TryPackVersion() ([]byte, error) {
	return rocketDAOProtocol.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOProtocol.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketDAOProtocolBootstrapDisabled represents a BootstrapDisabled event raised by the RocketDAOProtocol contract.
type RocketDAOProtocolBootstrapDisabled struct {
	Time *big.Int
	Raw  *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolBootstrapDisabledEventName = "BootstrapDisabled"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolBootstrapDisabled) ContractEventName() string {
	return RocketDAOProtocolBootstrapDisabledEventName
}

// UnpackBootstrapDisabledEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BootstrapDisabled(uint256 time)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackBootstrapDisabledEvent(log *types.Log) (*RocketDAOProtocolBootstrapDisabled, error) {
	event := "BootstrapDisabled"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocol.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolBootstrapDisabled)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocol.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocol.abi.Events[event].Inputs {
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

// RocketDAOProtocolBootstrapProtocolDAOEnabled represents a BootstrapProtocolDAOEnabled event raised by the RocketDAOProtocol contract.
type RocketDAOProtocolBootstrapProtocolDAOEnabled struct {
	Block *big.Int
	Time  *big.Int
	Raw   *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolBootstrapProtocolDAOEnabledEventName = "BootstrapProtocolDAOEnabled"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolBootstrapProtocolDAOEnabled) ContractEventName() string {
	return RocketDAOProtocolBootstrapProtocolDAOEnabledEventName
}

// UnpackBootstrapProtocolDAOEnabledEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BootstrapProtocolDAOEnabled(uint256 block, uint256 time)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackBootstrapProtocolDAOEnabledEvent(log *types.Log) (*RocketDAOProtocolBootstrapProtocolDAOEnabled, error) {
	event := "BootstrapProtocolDAOEnabled"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocol.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolBootstrapProtocolDAOEnabled)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocol.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocol.abi.Events[event].Inputs {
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

// RocketDAOProtocolBootstrapSecurityInvite represents a BootstrapSecurityInvite event raised by the RocketDAOProtocol contract.
type RocketDAOProtocolBootstrapSecurityInvite struct {
	Id            string
	MemberAddress common.Address
	Time          *big.Int
	Raw           *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolBootstrapSecurityInviteEventName = "BootstrapSecurityInvite"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolBootstrapSecurityInvite) ContractEventName() string {
	return RocketDAOProtocolBootstrapSecurityInviteEventName
}

// UnpackBootstrapSecurityInviteEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BootstrapSecurityInvite(string id, address memberAddress, uint256 time)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackBootstrapSecurityInviteEvent(log *types.Log) (*RocketDAOProtocolBootstrapSecurityInvite, error) {
	event := "BootstrapSecurityInvite"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocol.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolBootstrapSecurityInvite)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocol.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocol.abi.Events[event].Inputs {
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

// RocketDAOProtocolBootstrapSecurityKick represents a BootstrapSecurityKick event raised by the RocketDAOProtocol contract.
type RocketDAOProtocolBootstrapSecurityKick struct {
	MemberAddress common.Address
	Time          *big.Int
	Raw           *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolBootstrapSecurityKickEventName = "BootstrapSecurityKick"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolBootstrapSecurityKick) ContractEventName() string {
	return RocketDAOProtocolBootstrapSecurityKickEventName
}

// UnpackBootstrapSecurityKickEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BootstrapSecurityKick(address memberAddress, uint256 time)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackBootstrapSecurityKickEvent(log *types.Log) (*RocketDAOProtocolBootstrapSecurityKick, error) {
	event := "BootstrapSecurityKick"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocol.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolBootstrapSecurityKick)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocol.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocol.abi.Events[event].Inputs {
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

// RocketDAOProtocolBootstrapSettingAddress represents a BootstrapSettingAddress event raised by the RocketDAOProtocol contract.
type RocketDAOProtocolBootstrapSettingAddress struct {
	SettingContractName string
	SettingPath         string
	Value               common.Address
	Time                *big.Int
	Raw                 *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolBootstrapSettingAddressEventName = "BootstrapSettingAddress"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolBootstrapSettingAddress) ContractEventName() string {
	return RocketDAOProtocolBootstrapSettingAddressEventName
}

// UnpackBootstrapSettingAddressEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BootstrapSettingAddress(string settingContractName, string settingPath, address value, uint256 time)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackBootstrapSettingAddressEvent(log *types.Log) (*RocketDAOProtocolBootstrapSettingAddress, error) {
	event := "BootstrapSettingAddress"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocol.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolBootstrapSettingAddress)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocol.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocol.abi.Events[event].Inputs {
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

// RocketDAOProtocolBootstrapSettingAddressList represents a BootstrapSettingAddressList event raised by the RocketDAOProtocol contract.
type RocketDAOProtocolBootstrapSettingAddressList struct {
	SettingContractName string
	SettingPath         string
	Value               []common.Address
	Time                *big.Int
	Raw                 *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolBootstrapSettingAddressListEventName = "BootstrapSettingAddressList"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolBootstrapSettingAddressList) ContractEventName() string {
	return RocketDAOProtocolBootstrapSettingAddressListEventName
}

// UnpackBootstrapSettingAddressListEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BootstrapSettingAddressList(string settingContractName, string settingPath, address[] value, uint256 time)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackBootstrapSettingAddressListEvent(log *types.Log) (*RocketDAOProtocolBootstrapSettingAddressList, error) {
	event := "BootstrapSettingAddressList"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocol.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolBootstrapSettingAddressList)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocol.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocol.abi.Events[event].Inputs {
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

// RocketDAOProtocolBootstrapSettingBool represents a BootstrapSettingBool event raised by the RocketDAOProtocol contract.
type RocketDAOProtocolBootstrapSettingBool struct {
	SettingContractName string
	SettingPath         string
	Value               bool
	Time                *big.Int
	Raw                 *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolBootstrapSettingBoolEventName = "BootstrapSettingBool"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolBootstrapSettingBool) ContractEventName() string {
	return RocketDAOProtocolBootstrapSettingBoolEventName
}

// UnpackBootstrapSettingBoolEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BootstrapSettingBool(string settingContractName, string settingPath, bool value, uint256 time)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackBootstrapSettingBoolEvent(log *types.Log) (*RocketDAOProtocolBootstrapSettingBool, error) {
	event := "BootstrapSettingBool"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocol.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolBootstrapSettingBool)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocol.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocol.abi.Events[event].Inputs {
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

// RocketDAOProtocolBootstrapSettingClaimers represents a BootstrapSettingClaimers event raised by the RocketDAOProtocol contract.
type RocketDAOProtocolBootstrapSettingClaimers struct {
	TrustedNodePercent *big.Int
	ProtocolPercent    *big.Int
	NodePercent        *big.Int
	Time               *big.Int
	Raw                *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolBootstrapSettingClaimersEventName = "BootstrapSettingClaimers"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolBootstrapSettingClaimers) ContractEventName() string {
	return RocketDAOProtocolBootstrapSettingClaimersEventName
}

// UnpackBootstrapSettingClaimersEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BootstrapSettingClaimers(uint256 trustedNodePercent, uint256 protocolPercent, uint256 nodePercent, uint256 time)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackBootstrapSettingClaimersEvent(log *types.Log) (*RocketDAOProtocolBootstrapSettingClaimers, error) {
	event := "BootstrapSettingClaimers"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocol.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolBootstrapSettingClaimers)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocol.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocol.abi.Events[event].Inputs {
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

// RocketDAOProtocolBootstrapSettingMulti represents a BootstrapSettingMulti event raised by the RocketDAOProtocol contract.
type RocketDAOProtocolBootstrapSettingMulti struct {
	SettingContractNames []string
	SettingPaths         []string
	Types                []uint8
	Values               [][]byte
	Time                 *big.Int
	Raw                  *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolBootstrapSettingMultiEventName = "BootstrapSettingMulti"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolBootstrapSettingMulti) ContractEventName() string {
	return RocketDAOProtocolBootstrapSettingMultiEventName
}

// UnpackBootstrapSettingMultiEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BootstrapSettingMulti(string[] settingContractNames, string[] settingPaths, uint8[] types, bytes[] values, uint256 time)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackBootstrapSettingMultiEvent(log *types.Log) (*RocketDAOProtocolBootstrapSettingMulti, error) {
	event := "BootstrapSettingMulti"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocol.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolBootstrapSettingMulti)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocol.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocol.abi.Events[event].Inputs {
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

// RocketDAOProtocolBootstrapSettingUint represents a BootstrapSettingUint event raised by the RocketDAOProtocol contract.
type RocketDAOProtocolBootstrapSettingUint struct {
	SettingContractName string
	SettingPath         string
	Value               *big.Int
	Time                *big.Int
	Raw                 *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolBootstrapSettingUintEventName = "BootstrapSettingUint"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolBootstrapSettingUint) ContractEventName() string {
	return RocketDAOProtocolBootstrapSettingUintEventName
}

// UnpackBootstrapSettingUintEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BootstrapSettingUint(string settingContractName, string settingPath, uint256 value, uint256 time)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackBootstrapSettingUintEvent(log *types.Log) (*RocketDAOProtocolBootstrapSettingUint, error) {
	event := "BootstrapSettingUint"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocol.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolBootstrapSettingUint)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocol.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocol.abi.Events[event].Inputs {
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

// RocketDAOProtocolBootstrapSpendTreasury represents a BootstrapSpendTreasury event raised by the RocketDAOProtocol contract.
type RocketDAOProtocolBootstrapSpendTreasury struct {
	InvoiceID        string
	RecipientAddress common.Address
	Amount           *big.Int
	Time             *big.Int
	Raw              *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolBootstrapSpendTreasuryEventName = "BootstrapSpendTreasury"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolBootstrapSpendTreasury) ContractEventName() string {
	return RocketDAOProtocolBootstrapSpendTreasuryEventName
}

// UnpackBootstrapSpendTreasuryEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BootstrapSpendTreasury(string invoiceID, address recipientAddress, uint256 amount, uint256 time)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackBootstrapSpendTreasuryEvent(log *types.Log) (*RocketDAOProtocolBootstrapSpendTreasury, error) {
	event := "BootstrapSpendTreasury"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocol.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolBootstrapSpendTreasury)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocol.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocol.abi.Events[event].Inputs {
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

// RocketDAOProtocolBootstrapTreasuryNewContract represents a BootstrapTreasuryNewContract event raised by the RocketDAOProtocol contract.
type RocketDAOProtocolBootstrapTreasuryNewContract struct {
	ContractName     string
	RecipientAddress common.Address
	AmountPerPeriod  *big.Int
	PeriodLength     *big.Int
	StartTime        *big.Int
	NumPeriods       *big.Int
	Time             *big.Int
	Raw              *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolBootstrapTreasuryNewContractEventName = "BootstrapTreasuryNewContract"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolBootstrapTreasuryNewContract) ContractEventName() string {
	return RocketDAOProtocolBootstrapTreasuryNewContractEventName
}

// UnpackBootstrapTreasuryNewContractEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BootstrapTreasuryNewContract(string contractName, address recipientAddress, uint256 amountPerPeriod, uint256 periodLength, uint256 startTime, uint256 numPeriods, uint256 time)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackBootstrapTreasuryNewContractEvent(log *types.Log) (*RocketDAOProtocolBootstrapTreasuryNewContract, error) {
	event := "BootstrapTreasuryNewContract"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocol.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolBootstrapTreasuryNewContract)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocol.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocol.abi.Events[event].Inputs {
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

// RocketDAOProtocolBootstrapTreasuryUpdateContract represents a BootstrapTreasuryUpdateContract event raised by the RocketDAOProtocol contract.
type RocketDAOProtocolBootstrapTreasuryUpdateContract struct {
	ContractName     string
	RecipientAddress common.Address
	AmountPerPeriod  *big.Int
	PeriodLength     *big.Int
	NumPeriods       *big.Int
	Time             *big.Int
	Raw              *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolBootstrapTreasuryUpdateContractEventName = "BootstrapTreasuryUpdateContract"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolBootstrapTreasuryUpdateContract) ContractEventName() string {
	return RocketDAOProtocolBootstrapTreasuryUpdateContractEventName
}

// UnpackBootstrapTreasuryUpdateContractEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BootstrapTreasuryUpdateContract(string contractName, address recipientAddress, uint256 amountPerPeriod, uint256 periodLength, uint256 numPeriods, uint256 time)
func (rocketDAOProtocol *RocketDAOProtocol) UnpackBootstrapTreasuryUpdateContractEvent(log *types.Log) (*RocketDAOProtocolBootstrapTreasuryUpdateContract, error) {
	event := "BootstrapTreasuryUpdateContract"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocol.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolBootstrapTreasuryUpdateContract)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocol.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocol.abi.Events[event].Inputs {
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
