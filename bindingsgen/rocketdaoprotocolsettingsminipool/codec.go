// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaoprotocolsettingsminipool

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

// RocketDAOProtocolSettingsMinipoolMetaData contains all meta data concerning the RocketDAOProtocolSettingsMinipool contract.
var RocketDAOProtocolSettingsMinipoolMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getBondReductionEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumMinipoolDeposit\",\"name\":\"_depositType\",\"type\":\"uint8\"}],\"name\":\"getDepositUserAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFullDepositUserAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getHalfDepositUserAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLaunchBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLaunchTimeout\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMaximumCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMaximumPenaltyCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPreLaunchValue\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddressList\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSubmitWithdrawableEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUserDistributeWindowLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUserDistributeWindowStart\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVariableDepositAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_time\",\"type\":\"uint256\"}],\"name\":\"hasUserDistributeWindowPassed\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_time\",\"type\":\"uint256\"}],\"name\":\"isWithinUserDistributeWindow\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"setSettingAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address[]\",\"name\":\"_value\",\"type\":\"address[]\"}],\"name\":\"setSettingAddressList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"setSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAOProtocolSettingsMinipool",
}

// RocketDAOProtocolSettingsMinipool is an auto generated Go binding around an Ethereum contract.
type RocketDAOProtocolSettingsMinipool struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOProtocolSettingsMinipool) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOProtocolSettingsMinipool creates a new instance of RocketDAOProtocolSettingsMinipool.
func NewRocketDAOProtocolSettingsMinipool() *RocketDAOProtocolSettingsMinipool {
	parsed, err := RocketDAOProtocolSettingsMinipoolMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOProtocolSettingsMinipool{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOProtocolSettingsMinipool) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetBondReductionEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd031d7e8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getBondReductionEnabled() view returns(bool)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetBondReductionEnabled() []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getBondReductionEnabled")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetBondReductionEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd031d7e8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getBondReductionEnabled() view returns(bool)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetBondReductionEnabled() ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getBondReductionEnabled")
}

// UnpackGetBondReductionEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd031d7e8.
//
// Solidity: function getBondReductionEnabled() view returns(bool)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetBondReductionEnabled(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getBondReductionEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetDepositUserAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x12800c34.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDepositUserAmount(uint8 _depositType) pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetDepositUserAmount(depositType uint8) []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getDepositUserAmount", depositType)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetDepositUserAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x12800c34.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getDepositUserAmount(uint8 _depositType) pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetDepositUserAmount(depositType uint8) ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getDepositUserAmount", depositType)
}

// UnpackGetDepositUserAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x12800c34.
//
// Solidity: function getDepositUserAmount(uint8 _depositType) pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetDepositUserAmount(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getDepositUserAmount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetFullDepositUserAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcb316c3d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getFullDepositUserAmount() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetFullDepositUserAmount() []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getFullDepositUserAmount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetFullDepositUserAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcb316c3d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getFullDepositUserAmount() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetFullDepositUserAmount() ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getFullDepositUserAmount")
}

// UnpackGetFullDepositUserAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xcb316c3d.
//
// Solidity: function getFullDepositUserAmount() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetFullDepositUserAmount(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getFullDepositUserAmount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetHalfDepositUserAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x162adbfd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getHalfDepositUserAmount() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetHalfDepositUserAmount() []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getHalfDepositUserAmount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetHalfDepositUserAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x162adbfd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getHalfDepositUserAmount() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetHalfDepositUserAmount() ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getHalfDepositUserAmount")
}

// UnpackGetHalfDepositUserAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x162adbfd.
//
// Solidity: function getHalfDepositUserAmount() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetHalfDepositUserAmount(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getHalfDepositUserAmount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLaunchBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x08e50d38.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLaunchBalance() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetLaunchBalance() []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getLaunchBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLaunchBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x08e50d38.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLaunchBalance() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetLaunchBalance() ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getLaunchBalance")
}

// UnpackGetLaunchBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x08e50d38.
//
// Solidity: function getLaunchBalance() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetLaunchBalance(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getLaunchBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLaunchTimeout is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd42916c2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLaunchTimeout() view returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetLaunchTimeout() []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getLaunchTimeout")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLaunchTimeout is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd42916c2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLaunchTimeout() view returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetLaunchTimeout() ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getLaunchTimeout")
}

// UnpackGetLaunchTimeout is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd42916c2.
//
// Solidity: function getLaunchTimeout() view returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetLaunchTimeout(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getLaunchTimeout", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMaximumCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6d4f8d3d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMaximumCount() view returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetMaximumCount() []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getMaximumCount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMaximumCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6d4f8d3d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMaximumCount() view returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetMaximumCount() ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getMaximumCount")
}

// UnpackGetMaximumCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6d4f8d3d.
//
// Solidity: function getMaximumCount() view returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetMaximumCount(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getMaximumCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMaximumPenaltyCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd1b16e45.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMaximumPenaltyCount() view returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetMaximumPenaltyCount() []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getMaximumPenaltyCount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMaximumPenaltyCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd1b16e45.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMaximumPenaltyCount() view returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetMaximumPenaltyCount() ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getMaximumPenaltyCount")
}

// UnpackGetMaximumPenaltyCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd1b16e45.
//
// Solidity: function getMaximumPenaltyCount() view returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetMaximumPenaltyCount(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getMaximumPenaltyCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPreLaunchValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd6047def.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPreLaunchValue() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetPreLaunchValue() []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getPreLaunchValue")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPreLaunchValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd6047def.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPreLaunchValue() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetPreLaunchValue() ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getPreLaunchValue")
}

// UnpackGetPreLaunchValue is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd6047def.
//
// Solidity: function getPreLaunchValue() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetPreLaunchValue(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getPreLaunchValue", data)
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
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetSettingAddress(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getSettingAddress", settingPath)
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
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetSettingAddress(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getSettingAddress", settingPath)
}

// UnpackGetSettingAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1386a244.
//
// Solidity: function getSettingAddress(string _settingPath) view returns(address)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetSettingAddress(data []byte) (common.Address, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getSettingAddress", data)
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
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetSettingAddressList(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getSettingAddressList", settingPath)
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
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetSettingAddressList(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getSettingAddressList", settingPath)
}

// UnpackGetSettingAddressList is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x232c187a.
//
// Solidity: function getSettingAddressList(string _settingPath) view returns(address[])
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetSettingAddressList(data []byte) ([]common.Address, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getSettingAddressList", data)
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
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetSettingBool(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getSettingBool", settingPath)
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
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetSettingBool(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getSettingBool", settingPath)
}

// UnpackGetSettingBool is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1bfcc24e.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetSettingBool(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getSettingBool", data)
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
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetSettingUint(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getSettingUint", settingPath)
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
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetSettingUint(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getSettingUint", settingPath)
}

// UnpackGetSettingUint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc56710ff.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetSettingUint(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getSettingUint", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetSubmitWithdrawableEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x37066cd5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSubmitWithdrawableEnabled() view returns(bool)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetSubmitWithdrawableEnabled() []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getSubmitWithdrawableEnabled")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSubmitWithdrawableEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x37066cd5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSubmitWithdrawableEnabled() view returns(bool)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetSubmitWithdrawableEnabled() ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getSubmitWithdrawableEnabled")
}

// UnpackGetSubmitWithdrawableEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x37066cd5.
//
// Solidity: function getSubmitWithdrawableEnabled() view returns(bool)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetSubmitWithdrawableEnabled(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getSubmitWithdrawableEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetUserDistributeWindowLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x22f8f50b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUserDistributeWindowLength() view returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetUserDistributeWindowLength() []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getUserDistributeWindowLength")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUserDistributeWindowLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x22f8f50b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUserDistributeWindowLength() view returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetUserDistributeWindowLength() ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getUserDistributeWindowLength")
}

// UnpackGetUserDistributeWindowLength is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x22f8f50b.
//
// Solidity: function getUserDistributeWindowLength() view returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetUserDistributeWindowLength(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getUserDistributeWindowLength", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetUserDistributeWindowStart is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9cf4dfd8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUserDistributeWindowStart() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetUserDistributeWindowStart() []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getUserDistributeWindowStart")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUserDistributeWindowStart is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9cf4dfd8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUserDistributeWindowStart() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetUserDistributeWindowStart() ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getUserDistributeWindowStart")
}

// UnpackGetUserDistributeWindowStart is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9cf4dfd8.
//
// Solidity: function getUserDistributeWindowStart() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetUserDistributeWindowStart(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getUserDistributeWindowStart", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVariableDepositAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3469f7b4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVariableDepositAmount() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackGetVariableDepositAmount() []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("getVariableDepositAmount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVariableDepositAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3469f7b4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVariableDepositAmount() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackGetVariableDepositAmount() ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("getVariableDepositAmount")
}

// UnpackGetVariableDepositAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3469f7b4.
//
// Solidity: function getVariableDepositAmount() pure returns(uint256)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackGetVariableDepositAmount(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("getVariableDepositAmount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackHasUserDistributeWindowPassed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7cb45bf7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function hasUserDistributeWindowPassed(uint256 _time) view returns(bool)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackHasUserDistributeWindowPassed(time *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("hasUserDistributeWindowPassed", time)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackHasUserDistributeWindowPassed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7cb45bf7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function hasUserDistributeWindowPassed(uint256 _time) view returns(bool)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackHasUserDistributeWindowPassed(time *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("hasUserDistributeWindowPassed", time)
}

// UnpackHasUserDistributeWindowPassed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7cb45bf7.
//
// Solidity: function hasUserDistributeWindowPassed(uint256 _time) view returns(bool)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackHasUserDistributeWindowPassed(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("hasUserDistributeWindowPassed", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackIsWithinUserDistributeWindow is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54c01f72.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isWithinUserDistributeWindow(uint256 _time) view returns(bool)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackIsWithinUserDistributeWindow(time *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("isWithinUserDistributeWindow", time)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsWithinUserDistributeWindow is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54c01f72.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isWithinUserDistributeWindow(uint256 _time) view returns(bool)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackIsWithinUserDistributeWindow(time *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("isWithinUserDistributeWindow", time)
}

// UnpackIsWithinUserDistributeWindow is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54c01f72.
//
// Solidity: function isWithinUserDistributeWindow(uint256 _time) view returns(bool)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackIsWithinUserDistributeWindow(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("isWithinUserDistributeWindow", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackSetSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd6cd921e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingAddress(string _settingPath, address _value) returns()
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackSetSettingAddress(settingPath string, value common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("setSettingAddress", settingPath, value)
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
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackSetSettingAddress(settingPath string, value common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("setSettingAddress", settingPath, value)
}

// PackSetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1826005.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingAddressList(string _settingPath, address[] _value) returns()
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackSetSettingAddressList(settingPath string, value []common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("setSettingAddressList", settingPath, value)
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
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackSetSettingAddressList(settingPath string, value []common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("setSettingAddressList", settingPath, value)
}

// PackSetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a57d018.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingBool(string _settingPath, bool _value) returns()
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackSetSettingBool(settingPath string, value bool) []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("setSettingBool", settingPath, value)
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
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackSetSettingBool(settingPath string, value bool) ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("setSettingBool", settingPath, value)
}

// PackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackSetSettingUint(settingPath string, value *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("setSettingUint", settingPath, value)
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
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackSetSettingUint(settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("setSettingUint", settingPath, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) PackVersion() []byte {
	enc, err := rocketDAOProtocolSettingsMinipool.abi.Pack("version")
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
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) TryPackVersion() ([]byte, error) {
	return rocketDAOProtocolSettingsMinipool.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsMinipool *RocketDAOProtocolSettingsMinipool) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolSettingsMinipool.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
