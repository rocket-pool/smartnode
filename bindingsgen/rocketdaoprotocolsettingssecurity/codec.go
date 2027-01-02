// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaoprotocolsettingssecurity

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

// RocketDAOProtocolSettingsSecurityMetaData contains all meta data concerning the RocketDAOProtocolSettingsSecurity contract.
var RocketDAOProtocolSettingsSecurityMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getActionTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getExecuteTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLeaveTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getQuorum\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddressList\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUpgradeDelay\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUpgradeVetoQuorum\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVoteTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"setSettingAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address[]\",\"name\":\"_value\",\"type\":\"address[]\"}],\"name\":\"setSettingAddressList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"setSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAOProtocolSettingsSecurity",
}

// RocketDAOProtocolSettingsSecurity is an auto generated Go binding around an Ethereum contract.
type RocketDAOProtocolSettingsSecurity struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOProtocolSettingsSecurity) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOProtocolSettingsSecurity creates a new instance of RocketDAOProtocolSettingsSecurity.
func NewRocketDAOProtocolSettingsSecurity() *RocketDAOProtocolSettingsSecurity {
	parsed, err := RocketDAOProtocolSettingsSecurityMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOProtocolSettingsSecurity{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOProtocolSettingsSecurity) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("", _rocketStorageAddress)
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
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackGetActionTime() []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("getActionTime")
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
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackGetActionTime() ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("getActionTime")
}

// UnpackGetActionTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x75bb09c6.
//
// Solidity: function getActionTime() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) UnpackGetActionTime(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsSecurity.abi.Unpack("getActionTime", data)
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
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackGetExecuteTime() []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("getExecuteTime")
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
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackGetExecuteTime() ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("getExecuteTime")
}

// UnpackGetExecuteTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0a092a4e.
//
// Solidity: function getExecuteTime() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) UnpackGetExecuteTime(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsSecurity.abi.Unpack("getExecuteTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLeaveTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x11b5e486.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLeaveTime() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackGetLeaveTime() []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("getLeaveTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLeaveTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x11b5e486.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLeaveTime() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackGetLeaveTime() ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("getLeaveTime")
}

// UnpackGetLeaveTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x11b5e486.
//
// Solidity: function getLeaveTime() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) UnpackGetLeaveTime(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsSecurity.abi.Unpack("getLeaveTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc26c12eb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getQuorum() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackGetQuorum() []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("getQuorum")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc26c12eb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getQuorum() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackGetQuorum() ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("getQuorum")
}

// UnpackGetQuorum is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc26c12eb.
//
// Solidity: function getQuorum() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) UnpackGetQuorum(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsSecurity.abi.Unpack("getQuorum", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1386a244.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSettingAddress(string _settingPath) view returns(address)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackGetSettingAddress(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("getSettingAddress", settingPath)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1386a244.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSettingAddress(string _settingPath) view returns(address)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackGetSettingAddress(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("getSettingAddress", settingPath)
}

// UnpackGetSettingAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1386a244.
//
// Solidity: function getSettingAddress(string _settingPath) view returns(address)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) UnpackGetSettingAddress(data []byte) (common.Address, error) {
	out, err := rocketDAOProtocolSettingsSecurity.abi.Unpack("getSettingAddress", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x232c187a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSettingAddressList(string _settingPath) view returns(address[])
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackGetSettingAddressList(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("getSettingAddressList", settingPath)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x232c187a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSettingAddressList(string _settingPath) view returns(address[])
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackGetSettingAddressList(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("getSettingAddressList", settingPath)
}

// UnpackGetSettingAddressList is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x232c187a.
//
// Solidity: function getSettingAddressList(string _settingPath) view returns(address[])
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) UnpackGetSettingAddressList(data []byte) ([]common.Address, error) {
	out, err := rocketDAOProtocolSettingsSecurity.abi.Unpack("getSettingAddressList", data)
	if err != nil {
		return *new([]common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	return out0, nil
}

// PackGetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1bfcc24e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackGetSettingBool(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("getSettingBool", settingPath)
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
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackGetSettingBool(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("getSettingBool", settingPath)
}

// UnpackGetSettingBool is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1bfcc24e.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) UnpackGetSettingBool(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsSecurity.abi.Unpack("getSettingBool", data)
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
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackGetSettingUint(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("getSettingUint", settingPath)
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
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackGetSettingUint(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("getSettingUint", settingPath)
}

// UnpackGetSettingUint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc56710ff.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) UnpackGetSettingUint(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsSecurity.abi.Unpack("getSettingUint", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetUpgradeDelay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdff5dc08.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUpgradeDelay() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackGetUpgradeDelay() []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("getUpgradeDelay")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUpgradeDelay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdff5dc08.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUpgradeDelay() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackGetUpgradeDelay() ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("getUpgradeDelay")
}

// UnpackGetUpgradeDelay is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdff5dc08.
//
// Solidity: function getUpgradeDelay() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) UnpackGetUpgradeDelay(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsSecurity.abi.Unpack("getUpgradeDelay", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetUpgradeVetoQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x79fdcad1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUpgradeVetoQuorum() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackGetUpgradeVetoQuorum() []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("getUpgradeVetoQuorum")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUpgradeVetoQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x79fdcad1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUpgradeVetoQuorum() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackGetUpgradeVetoQuorum() ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("getUpgradeVetoQuorum")
}

// UnpackGetUpgradeVetoQuorum is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x79fdcad1.
//
// Solidity: function getUpgradeVetoQuorum() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) UnpackGetUpgradeVetoQuorum(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsSecurity.abi.Unpack("getUpgradeVetoQuorum", data)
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
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackGetVoteTime() []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("getVoteTime")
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
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackGetVoteTime() ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("getVoteTime")
}

// UnpackGetVoteTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa8301dbc.
//
// Solidity: function getVoteTime() view returns(uint256)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) UnpackGetVoteTime(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsSecurity.abi.Unpack("getVoteTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackSetSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd6cd921e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingAddress(string _settingPath, address _value) returns()
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackSetSettingAddress(settingPath string, value common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("setSettingAddress", settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd6cd921e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setSettingAddress(string _settingPath, address _value) returns()
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackSetSettingAddress(settingPath string, value common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("setSettingAddress", settingPath, value)
}

// PackSetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1826005.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingAddressList(string _settingPath, address[] _value) returns()
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackSetSettingAddressList(settingPath string, value []common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("setSettingAddressList", settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1826005.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setSettingAddressList(string _settingPath, address[] _value) returns()
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackSetSettingAddressList(settingPath string, value []common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("setSettingAddressList", settingPath, value)
}

// PackSetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a57d018.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingBool(string _settingPath, bool _value) returns()
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackSetSettingBool(settingPath string, value bool) []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("setSettingBool", settingPath, value)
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
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackSetSettingBool(settingPath string, value bool) ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("setSettingBool", settingPath, value)
}

// PackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackSetSettingUint(settingPath string, value *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("setSettingUint", settingPath, value)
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
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackSetSettingUint(settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("setSettingUint", settingPath, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) PackVersion() []byte {
	enc, err := rocketDAOProtocolSettingsSecurity.abi.Pack("version")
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
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) TryPackVersion() ([]byte, error) {
	return rocketDAOProtocolSettingsSecurity.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsSecurity *RocketDAOProtocolSettingsSecurity) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolSettingsSecurity.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
