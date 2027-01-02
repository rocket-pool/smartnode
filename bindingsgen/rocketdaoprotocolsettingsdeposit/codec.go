// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaoprotocolsettingsdeposit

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

// RocketDAOProtocolSettingsDepositMetaData contains all meta data concerning the RocketDAOProtocolSettingsDeposit contract.
var RocketDAOProtocolSettingsDepositMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getAssignDepositsEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDepositEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDepositFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getExpressQueueRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getExpressQueueTicketsBaseProvision\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMaximumDepositAssignments\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMaximumDepositPoolSize\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMaximumDepositSocialisedAssignments\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMinimumDeposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddressList\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"setSettingAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address[]\",\"name\":\"_value\",\"type\":\"address[]\"}],\"name\":\"setSettingAddressList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"setSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAOProtocolSettingsDeposit",
}

// RocketDAOProtocolSettingsDeposit is an auto generated Go binding around an Ethereum contract.
type RocketDAOProtocolSettingsDeposit struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOProtocolSettingsDeposit) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOProtocolSettingsDeposit creates a new instance of RocketDAOProtocolSettingsDeposit.
func NewRocketDAOProtocolSettingsDeposit() *RocketDAOProtocolSettingsDeposit {
	parsed, err := RocketDAOProtocolSettingsDepositMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOProtocolSettingsDeposit{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOProtocolSettingsDeposit) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetAssignDepositsEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x47fa434a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getAssignDepositsEnabled() view returns(bool)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackGetAssignDepositsEnabled() []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("getAssignDepositsEnabled")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetAssignDepositsEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x47fa434a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getAssignDepositsEnabled() view returns(bool)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackGetAssignDepositsEnabled() ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("getAssignDepositsEnabled")
}

// UnpackGetAssignDepositsEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x47fa434a.
//
// Solidity: function getAssignDepositsEnabled() view returns(bool)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) UnpackGetAssignDepositsEnabled(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsDeposit.abi.Unpack("getAssignDepositsEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetDepositEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6ada7847.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDepositEnabled() view returns(bool)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackGetDepositEnabled() []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("getDepositEnabled")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetDepositEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6ada7847.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getDepositEnabled() view returns(bool)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackGetDepositEnabled() ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("getDepositEnabled")
}

// UnpackGetDepositEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6ada7847.
//
// Solidity: function getDepositEnabled() view returns(bool)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) UnpackGetDepositEnabled(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsDeposit.abi.Unpack("getDepositEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetDepositFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0de705b5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDepositFee() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackGetDepositFee() []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("getDepositFee")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetDepositFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0de705b5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getDepositFee() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackGetDepositFee() ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("getDepositFee")
}

// UnpackGetDepositFee is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0de705b5.
//
// Solidity: function getDepositFee() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) UnpackGetDepositFee(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsDeposit.abi.Unpack("getDepositFee", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetExpressQueueRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1aff58eb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getExpressQueueRate() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackGetExpressQueueRate() []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("getExpressQueueRate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetExpressQueueRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1aff58eb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getExpressQueueRate() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackGetExpressQueueRate() ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("getExpressQueueRate")
}

// UnpackGetExpressQueueRate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1aff58eb.
//
// Solidity: function getExpressQueueRate() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) UnpackGetExpressQueueRate(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsDeposit.abi.Unpack("getExpressQueueRate", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetExpressQueueTicketsBaseProvision is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf5429d54.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getExpressQueueTicketsBaseProvision() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackGetExpressQueueTicketsBaseProvision() []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("getExpressQueueTicketsBaseProvision")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetExpressQueueTicketsBaseProvision is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf5429d54.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getExpressQueueTicketsBaseProvision() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackGetExpressQueueTicketsBaseProvision() ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("getExpressQueueTicketsBaseProvision")
}

// UnpackGetExpressQueueTicketsBaseProvision is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf5429d54.
//
// Solidity: function getExpressQueueTicketsBaseProvision() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) UnpackGetExpressQueueTicketsBaseProvision(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsDeposit.abi.Unpack("getExpressQueueTicketsBaseProvision", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMaximumDepositAssignments is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3b474a65.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMaximumDepositAssignments() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackGetMaximumDepositAssignments() []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("getMaximumDepositAssignments")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMaximumDepositAssignments is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3b474a65.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMaximumDepositAssignments() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackGetMaximumDepositAssignments() ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("getMaximumDepositAssignments")
}

// UnpackGetMaximumDepositAssignments is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3b474a65.
//
// Solidity: function getMaximumDepositAssignments() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) UnpackGetMaximumDepositAssignments(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsDeposit.abi.Unpack("getMaximumDepositAssignments", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMaximumDepositPoolSize is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfd6ce89e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMaximumDepositPoolSize() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackGetMaximumDepositPoolSize() []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("getMaximumDepositPoolSize")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMaximumDepositPoolSize is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfd6ce89e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMaximumDepositPoolSize() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackGetMaximumDepositPoolSize() ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("getMaximumDepositPoolSize")
}

// UnpackGetMaximumDepositPoolSize is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfd6ce89e.
//
// Solidity: function getMaximumDepositPoolSize() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) UnpackGetMaximumDepositPoolSize(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsDeposit.abi.Unpack("getMaximumDepositPoolSize", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMaximumDepositSocialisedAssignments is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf19b4106.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMaximumDepositSocialisedAssignments() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackGetMaximumDepositSocialisedAssignments() []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("getMaximumDepositSocialisedAssignments")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMaximumDepositSocialisedAssignments is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf19b4106.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMaximumDepositSocialisedAssignments() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackGetMaximumDepositSocialisedAssignments() ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("getMaximumDepositSocialisedAssignments")
}

// UnpackGetMaximumDepositSocialisedAssignments is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf19b4106.
//
// Solidity: function getMaximumDepositSocialisedAssignments() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) UnpackGetMaximumDepositSocialisedAssignments(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsDeposit.abi.Unpack("getMaximumDepositSocialisedAssignments", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMinimumDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x035cf142.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMinimumDeposit() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackGetMinimumDeposit() []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("getMinimumDeposit")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMinimumDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x035cf142.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMinimumDeposit() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackGetMinimumDeposit() ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("getMinimumDeposit")
}

// UnpackGetMinimumDeposit is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x035cf142.
//
// Solidity: function getMinimumDeposit() view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) UnpackGetMinimumDeposit(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsDeposit.abi.Unpack("getMinimumDeposit", data)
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
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackGetSettingAddress(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("getSettingAddress", settingPath)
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
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackGetSettingAddress(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("getSettingAddress", settingPath)
}

// UnpackGetSettingAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1386a244.
//
// Solidity: function getSettingAddress(string _settingPath) view returns(address)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) UnpackGetSettingAddress(data []byte) (common.Address, error) {
	out, err := rocketDAOProtocolSettingsDeposit.abi.Unpack("getSettingAddress", data)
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
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackGetSettingAddressList(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("getSettingAddressList", settingPath)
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
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackGetSettingAddressList(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("getSettingAddressList", settingPath)
}

// UnpackGetSettingAddressList is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x232c187a.
//
// Solidity: function getSettingAddressList(string _settingPath) view returns(address[])
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) UnpackGetSettingAddressList(data []byte) ([]common.Address, error) {
	out, err := rocketDAOProtocolSettingsDeposit.abi.Unpack("getSettingAddressList", data)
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
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackGetSettingBool(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("getSettingBool", settingPath)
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
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackGetSettingBool(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("getSettingBool", settingPath)
}

// UnpackGetSettingBool is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1bfcc24e.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) UnpackGetSettingBool(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsDeposit.abi.Unpack("getSettingBool", data)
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
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackGetSettingUint(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("getSettingUint", settingPath)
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
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackGetSettingUint(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("getSettingUint", settingPath)
}

// UnpackGetSettingUint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc56710ff.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) UnpackGetSettingUint(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsDeposit.abi.Unpack("getSettingUint", data)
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
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackSetSettingAddress(settingPath string, value common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("setSettingAddress", settingPath, value)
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
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackSetSettingAddress(settingPath string, value common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("setSettingAddress", settingPath, value)
}

// PackSetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1826005.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingAddressList(string _settingPath, address[] _value) returns()
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackSetSettingAddressList(settingPath string, value []common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("setSettingAddressList", settingPath, value)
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
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackSetSettingAddressList(settingPath string, value []common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("setSettingAddressList", settingPath, value)
}

// PackSetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a57d018.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingBool(string _settingPath, bool _value) returns()
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackSetSettingBool(settingPath string, value bool) []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("setSettingBool", settingPath, value)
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
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackSetSettingBool(settingPath string, value bool) ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("setSettingBool", settingPath, value)
}

// PackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackSetSettingUint(settingPath string, value *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("setSettingUint", settingPath, value)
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
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackSetSettingUint(settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("setSettingUint", settingPath, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) PackVersion() []byte {
	enc, err := rocketDAOProtocolSettingsDeposit.abi.Pack("version")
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
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) TryPackVersion() ([]byte, error) {
	return rocketDAOProtocolSettingsDeposit.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsDeposit *RocketDAOProtocolSettingsDeposit) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolSettingsDeposit.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
