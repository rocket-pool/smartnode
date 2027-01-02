// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaonodetrustedsettingsrewards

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

// RocketDAONodeTrustedSettingsRewardsMetaData contains all meta data concerning the RocketDAONodeTrustedSettingsRewards contract.
var RocketDAONodeTrustedSettingsRewardsMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_network\",\"type\":\"uint256\"}],\"name\":\"getNetworkEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"setSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAONodeTrustedSettingsRewards",
}

// RocketDAONodeTrustedSettingsRewards is an auto generated Go binding around an Ethereum contract.
type RocketDAONodeTrustedSettingsRewards struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAONodeTrustedSettingsRewards) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAONodeTrustedSettingsRewards creates a new instance of RocketDAONodeTrustedSettingsRewards.
func NewRocketDAONodeTrustedSettingsRewards() *RocketDAONodeTrustedSettingsRewards {
	parsed, err := RocketDAONodeTrustedSettingsRewardsMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAONodeTrustedSettingsRewards{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAONodeTrustedSettingsRewards) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedSettingsRewards.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetNetworkEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6dd2623e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNetworkEnabled(uint256 _network) view returns(bool)
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) PackGetNetworkEnabled(network *big.Int) []byte {
	enc, err := rocketDAONodeTrustedSettingsRewards.abi.Pack("getNetworkEnabled", network)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNetworkEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6dd2623e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNetworkEnabled(uint256 _network) view returns(bool)
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) TryPackGetNetworkEnabled(network *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedSettingsRewards.abi.Pack("getNetworkEnabled", network)
}

// UnpackGetNetworkEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6dd2623e.
//
// Solidity: function getNetworkEnabled(uint256 _network) view returns(bool)
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) UnpackGetNetworkEnabled(data []byte) (bool, error) {
	out, err := rocketDAONodeTrustedSettingsRewards.abi.Unpack("getNetworkEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1bfcc24e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) PackGetSettingBool(settingPath string) []byte {
	enc, err := rocketDAONodeTrustedSettingsRewards.abi.Pack("getSettingBool", settingPath)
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
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) TryPackGetSettingBool(settingPath string) ([]byte, error) {
	return rocketDAONodeTrustedSettingsRewards.abi.Pack("getSettingBool", settingPath)
}

// UnpackGetSettingBool is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1bfcc24e.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) UnpackGetSettingBool(data []byte) (bool, error) {
	out, err := rocketDAONodeTrustedSettingsRewards.abi.Unpack("getSettingBool", data)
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
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) PackGetSettingUint(settingPath string) []byte {
	enc, err := rocketDAONodeTrustedSettingsRewards.abi.Pack("getSettingUint", settingPath)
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
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) TryPackGetSettingUint(settingPath string) ([]byte, error) {
	return rocketDAONodeTrustedSettingsRewards.abi.Pack("getSettingUint", settingPath)
}

// UnpackGetSettingUint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc56710ff.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) UnpackGetSettingUint(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsRewards.abi.Unpack("getSettingUint", data)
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
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) PackSetSettingBool(settingPath string, value bool) []byte {
	enc, err := rocketDAONodeTrustedSettingsRewards.abi.Pack("setSettingBool", settingPath, value)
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
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) TryPackSetSettingBool(settingPath string, value bool) ([]byte, error) {
	return rocketDAONodeTrustedSettingsRewards.abi.Pack("setSettingBool", settingPath, value)
}

// PackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) PackSetSettingUint(settingPath string, value *big.Int) []byte {
	enc, err := rocketDAONodeTrustedSettingsRewards.abi.Pack("setSettingUint", settingPath, value)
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
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) TryPackSetSettingUint(settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedSettingsRewards.abi.Pack("setSettingUint", settingPath, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) PackVersion() []byte {
	enc, err := rocketDAONodeTrustedSettingsRewards.abi.Pack("version")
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
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) TryPackVersion() ([]byte, error) {
	return rocketDAONodeTrustedSettingsRewards.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrustedSettingsRewards *RocketDAONodeTrustedSettingsRewards) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAONodeTrustedSettingsRewards.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
