// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaoprotocolsettingsauction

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

// RocketDAOProtocolSettingsAuctionMetaData contains all meta data concerning the RocketDAOProtocolSettingsAuction contract.
var RocketDAOProtocolSettingsAuctionMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getBidOnLotEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCreateLotEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLotDuration\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLotMaximumEthValue\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLotMinimumEthValue\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReservePriceRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddressList\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getStartingPriceRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"setSettingAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address[]\",\"name\":\"_value\",\"type\":\"address[]\"}],\"name\":\"setSettingAddressList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"setSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAOProtocolSettingsAuction",
}

// RocketDAOProtocolSettingsAuction is an auto generated Go binding around an Ethereum contract.
type RocketDAOProtocolSettingsAuction struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOProtocolSettingsAuction) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOProtocolSettingsAuction creates a new instance of RocketDAOProtocolSettingsAuction.
func NewRocketDAOProtocolSettingsAuction() *RocketDAOProtocolSettingsAuction {
	parsed, err := RocketDAOProtocolSettingsAuctionMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOProtocolSettingsAuction{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOProtocolSettingsAuction) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetBidOnLotEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8aa995b9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getBidOnLotEnabled() view returns(bool)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackGetBidOnLotEnabled() []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("getBidOnLotEnabled")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetBidOnLotEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8aa995b9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getBidOnLotEnabled() view returns(bool)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackGetBidOnLotEnabled() ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("getBidOnLotEnabled")
}

// UnpackGetBidOnLotEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8aa995b9.
//
// Solidity: function getBidOnLotEnabled() view returns(bool)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) UnpackGetBidOnLotEnabled(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsAuction.abi.Unpack("getBidOnLotEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetCreateLotEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdf88e280.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCreateLotEnabled() view returns(bool)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackGetCreateLotEnabled() []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("getCreateLotEnabled")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetCreateLotEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdf88e280.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getCreateLotEnabled() view returns(bool)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackGetCreateLotEnabled() ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("getCreateLotEnabled")
}

// UnpackGetCreateLotEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdf88e280.
//
// Solidity: function getCreateLotEnabled() view returns(bool)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) UnpackGetCreateLotEnabled(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsAuction.abi.Unpack("getCreateLotEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetLotDuration is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4a668e2e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotDuration() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackGetLotDuration() []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("getLotDuration")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotDuration is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4a668e2e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotDuration() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackGetLotDuration() ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("getLotDuration")
}

// UnpackGetLotDuration is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4a668e2e.
//
// Solidity: function getLotDuration() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) UnpackGetLotDuration(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsAuction.abi.Unpack("getLotDuration", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotMaximumEthValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x005de6e0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotMaximumEthValue() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackGetLotMaximumEthValue() []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("getLotMaximumEthValue")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotMaximumEthValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x005de6e0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotMaximumEthValue() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackGetLotMaximumEthValue() ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("getLotMaximumEthValue")
}

// UnpackGetLotMaximumEthValue is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x005de6e0.
//
// Solidity: function getLotMaximumEthValue() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) UnpackGetLotMaximumEthValue(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsAuction.abi.Unpack("getLotMaximumEthValue", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotMinimumEthValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7a80be24.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotMinimumEthValue() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackGetLotMinimumEthValue() []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("getLotMinimumEthValue")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotMinimumEthValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7a80be24.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotMinimumEthValue() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackGetLotMinimumEthValue() ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("getLotMinimumEthValue")
}

// UnpackGetLotMinimumEthValue is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7a80be24.
//
// Solidity: function getLotMinimumEthValue() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) UnpackGetLotMinimumEthValue(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsAuction.abi.Unpack("getLotMinimumEthValue", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetReservePriceRatio is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xab889f01.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getReservePriceRatio() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackGetReservePriceRatio() []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("getReservePriceRatio")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetReservePriceRatio is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xab889f01.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getReservePriceRatio() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackGetReservePriceRatio() ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("getReservePriceRatio")
}

// UnpackGetReservePriceRatio is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xab889f01.
//
// Solidity: function getReservePriceRatio() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) UnpackGetReservePriceRatio(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsAuction.abi.Unpack("getReservePriceRatio", data)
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
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackGetSettingAddress(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("getSettingAddress", settingPath)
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
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackGetSettingAddress(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("getSettingAddress", settingPath)
}

// UnpackGetSettingAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1386a244.
//
// Solidity: function getSettingAddress(string _settingPath) view returns(address)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) UnpackGetSettingAddress(data []byte) (common.Address, error) {
	out, err := rocketDAOProtocolSettingsAuction.abi.Unpack("getSettingAddress", data)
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
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackGetSettingAddressList(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("getSettingAddressList", settingPath)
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
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackGetSettingAddressList(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("getSettingAddressList", settingPath)
}

// UnpackGetSettingAddressList is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x232c187a.
//
// Solidity: function getSettingAddressList(string _settingPath) view returns(address[])
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) UnpackGetSettingAddressList(data []byte) ([]common.Address, error) {
	out, err := rocketDAOProtocolSettingsAuction.abi.Unpack("getSettingAddressList", data)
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
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackGetSettingBool(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("getSettingBool", settingPath)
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
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackGetSettingBool(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("getSettingBool", settingPath)
}

// UnpackGetSettingBool is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1bfcc24e.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) UnpackGetSettingBool(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsAuction.abi.Unpack("getSettingBool", data)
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
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackGetSettingUint(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("getSettingUint", settingPath)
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
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackGetSettingUint(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("getSettingUint", settingPath)
}

// UnpackGetSettingUint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc56710ff.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) UnpackGetSettingUint(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsAuction.abi.Unpack("getSettingUint", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetStartingPriceRatio is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb92438b9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getStartingPriceRatio() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackGetStartingPriceRatio() []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("getStartingPriceRatio")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetStartingPriceRatio is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb92438b9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getStartingPriceRatio() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackGetStartingPriceRatio() ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("getStartingPriceRatio")
}

// UnpackGetStartingPriceRatio is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb92438b9.
//
// Solidity: function getStartingPriceRatio() view returns(uint256)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) UnpackGetStartingPriceRatio(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsAuction.abi.Unpack("getStartingPriceRatio", data)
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
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackSetSettingAddress(settingPath string, value common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("setSettingAddress", settingPath, value)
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
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackSetSettingAddress(settingPath string, value common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("setSettingAddress", settingPath, value)
}

// PackSetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1826005.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingAddressList(string _settingPath, address[] _value) returns()
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackSetSettingAddressList(settingPath string, value []common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("setSettingAddressList", settingPath, value)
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
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackSetSettingAddressList(settingPath string, value []common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("setSettingAddressList", settingPath, value)
}

// PackSetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a57d018.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingBool(string _settingPath, bool _value) returns()
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackSetSettingBool(settingPath string, value bool) []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("setSettingBool", settingPath, value)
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
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackSetSettingBool(settingPath string, value bool) ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("setSettingBool", settingPath, value)
}

// PackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackSetSettingUint(settingPath string, value *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("setSettingUint", settingPath, value)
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
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackSetSettingUint(settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("setSettingUint", settingPath, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) PackVersion() []byte {
	enc, err := rocketDAOProtocolSettingsAuction.abi.Pack("version")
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
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) TryPackVersion() ([]byte, error) {
	return rocketDAOProtocolSettingsAuction.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsAuction *RocketDAOProtocolSettingsAuction) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolSettingsAuction.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
