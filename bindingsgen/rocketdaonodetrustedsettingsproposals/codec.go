// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaonodetrustedsettingsproposals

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

// RocketDAONodeTrustedSettingsProposalsMetaData contains all meta data concerning the RocketDAONodeTrustedSettingsProposals contract.
var RocketDAONodeTrustedSettingsProposalsMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getActionTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCooldownTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getExecuteTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVoteDelayTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVoteTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"setSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAONodeTrustedSettingsProposals",
}

// RocketDAONodeTrustedSettingsProposals is an auto generated Go binding around an Ethereum contract.
type RocketDAONodeTrustedSettingsProposals struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAONodeTrustedSettingsProposals) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAONodeTrustedSettingsProposals creates a new instance of RocketDAONodeTrustedSettingsProposals.
func NewRocketDAONodeTrustedSettingsProposals() *RocketDAONodeTrustedSettingsProposals {
	parsed, err := RocketDAONodeTrustedSettingsProposalsMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAONodeTrustedSettingsProposals{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAONodeTrustedSettingsProposals) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedSettingsProposals.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetActionTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x75bb09c6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getActionTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) PackGetActionTime() []byte {
	enc, err := rocketDAONodeTrustedSettingsProposals.abi.Pack("getActionTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetActionTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x75bb09c6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getActionTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) TryPackGetActionTime() ([]byte, error) {
	return rocketDAONodeTrustedSettingsProposals.abi.Pack("getActionTime")
}

// UnpackGetActionTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x75bb09c6.
//
// Solidity: function getActionTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) UnpackGetActionTime(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsProposals.abi.Unpack("getActionTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetCooldownTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8f2a02b4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCooldownTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) PackGetCooldownTime() []byte {
	enc, err := rocketDAONodeTrustedSettingsProposals.abi.Pack("getCooldownTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetCooldownTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8f2a02b4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getCooldownTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) TryPackGetCooldownTime() ([]byte, error) {
	return rocketDAONodeTrustedSettingsProposals.abi.Pack("getCooldownTime")
}

// UnpackGetCooldownTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8f2a02b4.
//
// Solidity: function getCooldownTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) UnpackGetCooldownTime(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsProposals.abi.Unpack("getCooldownTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetExecuteTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0a092a4e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getExecuteTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) PackGetExecuteTime() []byte {
	enc, err := rocketDAONodeTrustedSettingsProposals.abi.Pack("getExecuteTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetExecuteTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0a092a4e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getExecuteTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) TryPackGetExecuteTime() ([]byte, error) {
	return rocketDAONodeTrustedSettingsProposals.abi.Pack("getExecuteTime")
}

// UnpackGetExecuteTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0a092a4e.
//
// Solidity: function getExecuteTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) UnpackGetExecuteTime(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsProposals.abi.Unpack("getExecuteTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1bfcc24e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) PackGetSettingBool(settingPath string) []byte {
	enc, err := rocketDAONodeTrustedSettingsProposals.abi.Pack("getSettingBool", settingPath)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1bfcc24e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) TryPackGetSettingBool(settingPath string) ([]byte, error) {
	return rocketDAONodeTrustedSettingsProposals.abi.Pack("getSettingBool", settingPath)
}

// UnpackGetSettingBool is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1bfcc24e.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) UnpackGetSettingBool(data []byte) (bool, error) {
	out, err := rocketDAONodeTrustedSettingsProposals.abi.Unpack("getSettingBool", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc56710ff.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) PackGetSettingUint(settingPath string) []byte {
	enc, err := rocketDAONodeTrustedSettingsProposals.abi.Pack("getSettingUint", settingPath)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc56710ff.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) TryPackGetSettingUint(settingPath string) ([]byte, error) {
	return rocketDAONodeTrustedSettingsProposals.abi.Pack("getSettingUint", settingPath)
}

// UnpackGetSettingUint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc56710ff.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) UnpackGetSettingUint(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsProposals.abi.Unpack("getSettingUint", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVoteDelayTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x10f66424.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVoteDelayTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) PackGetVoteDelayTime() []byte {
	enc, err := rocketDAONodeTrustedSettingsProposals.abi.Pack("getVoteDelayTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVoteDelayTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x10f66424.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVoteDelayTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) TryPackGetVoteDelayTime() ([]byte, error) {
	return rocketDAONodeTrustedSettingsProposals.abi.Pack("getVoteDelayTime")
}

// UnpackGetVoteDelayTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x10f66424.
//
// Solidity: function getVoteDelayTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) UnpackGetVoteDelayTime(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsProposals.abi.Unpack("getVoteDelayTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVoteTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa8301dbc.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVoteTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) PackGetVoteTime() []byte {
	enc, err := rocketDAONodeTrustedSettingsProposals.abi.Pack("getVoteTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVoteTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa8301dbc.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVoteTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) TryPackGetVoteTime() ([]byte, error) {
	return rocketDAONodeTrustedSettingsProposals.abi.Pack("getVoteTime")
}

// UnpackGetVoteTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa8301dbc.
//
// Solidity: function getVoteTime() view returns(uint256)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) UnpackGetVoteTime(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsProposals.abi.Unpack("getVoteTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackSetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a57d018.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingBool(string _settingPath, bool _value) returns()
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) PackSetSettingBool(settingPath string, value bool) []byte {
	enc, err := rocketDAONodeTrustedSettingsProposals.abi.Pack("setSettingBool", settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a57d018.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setSettingBool(string _settingPath, bool _value) returns()
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) TryPackSetSettingBool(settingPath string, value bool) ([]byte, error) {
	return rocketDAONodeTrustedSettingsProposals.abi.Pack("setSettingBool", settingPath, value)
}

// PackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) PackSetSettingUint(settingPath string, value *big.Int) []byte {
	enc, err := rocketDAONodeTrustedSettingsProposals.abi.Pack("setSettingUint", settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) TryPackSetSettingUint(settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedSettingsProposals.abi.Pack("setSettingUint", settingPath, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) PackVersion() []byte {
	enc, err := rocketDAONodeTrustedSettingsProposals.abi.Pack("version")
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
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) TryPackVersion() ([]byte, error) {
	return rocketDAONodeTrustedSettingsProposals.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrustedSettingsProposals *RocketDAONodeTrustedSettingsProposals) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAONodeTrustedSettingsProposals.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
