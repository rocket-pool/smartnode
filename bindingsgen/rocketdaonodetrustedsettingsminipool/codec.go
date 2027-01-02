// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaonodetrustedsettingsminipool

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

// RocketDAONodeTrustedSettingsMinipoolMetaData contains all meta data concerning the RocketDAONodeTrustedSettingsMinipool contract.
var RocketDAONodeTrustedSettingsMinipoolMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getBondReductionWindowLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBondReductionWindowStart\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCancelBondReductionQuorum\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPromotionScrubPeriod\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getScrubPenaltyEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getScrubPeriod\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getScrubQuorum\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_time\",\"type\":\"uint256\"}],\"name\":\"isWithinBondReductionWindow\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"setSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAONodeTrustedSettingsMinipool",
}

// RocketDAONodeTrustedSettingsMinipool is an auto generated Go binding around an Ethereum contract.
type RocketDAONodeTrustedSettingsMinipool struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAONodeTrustedSettingsMinipool) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAONodeTrustedSettingsMinipool creates a new instance of RocketDAONodeTrustedSettingsMinipool.
func NewRocketDAONodeTrustedSettingsMinipool() *RocketDAONodeTrustedSettingsMinipool {
	parsed, err := RocketDAONodeTrustedSettingsMinipoolMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAONodeTrustedSettingsMinipool{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAONodeTrustedSettingsMinipool) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedSettingsMinipool.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetBondReductionWindowLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x92bbae48.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getBondReductionWindowLength() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) PackGetBondReductionWindowLength() []byte {
	enc, err := rocketDAONodeTrustedSettingsMinipool.abi.Pack("getBondReductionWindowLength")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetBondReductionWindowLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x92bbae48.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getBondReductionWindowLength() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) TryPackGetBondReductionWindowLength() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMinipool.abi.Pack("getBondReductionWindowLength")
}

// UnpackGetBondReductionWindowLength is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x92bbae48.
//
// Solidity: function getBondReductionWindowLength() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) UnpackGetBondReductionWindowLength(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMinipool.abi.Unpack("getBondReductionWindowLength", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetBondReductionWindowStart is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7f22f46d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getBondReductionWindowStart() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) PackGetBondReductionWindowStart() []byte {
	enc, err := rocketDAONodeTrustedSettingsMinipool.abi.Pack("getBondReductionWindowStart")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetBondReductionWindowStart is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7f22f46d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getBondReductionWindowStart() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) TryPackGetBondReductionWindowStart() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMinipool.abi.Pack("getBondReductionWindowStart")
}

// UnpackGetBondReductionWindowStart is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7f22f46d.
//
// Solidity: function getBondReductionWindowStart() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) UnpackGetBondReductionWindowStart(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMinipool.abi.Unpack("getBondReductionWindowStart", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetCancelBondReductionQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x20282765.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCancelBondReductionQuorum() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) PackGetCancelBondReductionQuorum() []byte {
	enc, err := rocketDAONodeTrustedSettingsMinipool.abi.Pack("getCancelBondReductionQuorum")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetCancelBondReductionQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x20282765.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getCancelBondReductionQuorum() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) TryPackGetCancelBondReductionQuorum() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMinipool.abi.Pack("getCancelBondReductionQuorum")
}

// UnpackGetCancelBondReductionQuorum is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x20282765.
//
// Solidity: function getCancelBondReductionQuorum() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) UnpackGetCancelBondReductionQuorum(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMinipool.abi.Unpack("getCancelBondReductionQuorum", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPromotionScrubPeriod is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x754b6a73.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPromotionScrubPeriod() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) PackGetPromotionScrubPeriod() []byte {
	enc, err := rocketDAONodeTrustedSettingsMinipool.abi.Pack("getPromotionScrubPeriod")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPromotionScrubPeriod is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x754b6a73.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPromotionScrubPeriod() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) TryPackGetPromotionScrubPeriod() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMinipool.abi.Pack("getPromotionScrubPeriod")
}

// UnpackGetPromotionScrubPeriod is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x754b6a73.
//
// Solidity: function getPromotionScrubPeriod() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) UnpackGetPromotionScrubPeriod(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMinipool.abi.Unpack("getPromotionScrubPeriod", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetScrubPenaltyEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc4f50252.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getScrubPenaltyEnabled() view returns(bool)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) PackGetScrubPenaltyEnabled() []byte {
	enc, err := rocketDAONodeTrustedSettingsMinipool.abi.Pack("getScrubPenaltyEnabled")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetScrubPenaltyEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc4f50252.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getScrubPenaltyEnabled() view returns(bool)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) TryPackGetScrubPenaltyEnabled() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMinipool.abi.Pack("getScrubPenaltyEnabled")
}

// UnpackGetScrubPenaltyEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc4f50252.
//
// Solidity: function getScrubPenaltyEnabled() view returns(bool)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) UnpackGetScrubPenaltyEnabled(data []byte) (bool, error) {
	out, err := rocketDAONodeTrustedSettingsMinipool.abi.Unpack("getScrubPenaltyEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetScrubPeriod is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf0245dc8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getScrubPeriod() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) PackGetScrubPeriod() []byte {
	enc, err := rocketDAONodeTrustedSettingsMinipool.abi.Pack("getScrubPeriod")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetScrubPeriod is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf0245dc8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getScrubPeriod() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) TryPackGetScrubPeriod() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMinipool.abi.Pack("getScrubPeriod")
}

// UnpackGetScrubPeriod is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf0245dc8.
//
// Solidity: function getScrubPeriod() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) UnpackGetScrubPeriod(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMinipool.abi.Unpack("getScrubPeriod", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetScrubQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6e86e7fe.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getScrubQuorum() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) PackGetScrubQuorum() []byte {
	enc, err := rocketDAONodeTrustedSettingsMinipool.abi.Pack("getScrubQuorum")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetScrubQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6e86e7fe.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getScrubQuorum() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) TryPackGetScrubQuorum() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMinipool.abi.Pack("getScrubQuorum")
}

// UnpackGetScrubQuorum is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6e86e7fe.
//
// Solidity: function getScrubQuorum() view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) UnpackGetScrubQuorum(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMinipool.abi.Unpack("getScrubQuorum", data)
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
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) PackGetSettingBool(settingPath string) []byte {
	enc, err := rocketDAONodeTrustedSettingsMinipool.abi.Pack("getSettingBool", settingPath)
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
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) TryPackGetSettingBool(settingPath string) ([]byte, error) {
	return rocketDAONodeTrustedSettingsMinipool.abi.Pack("getSettingBool", settingPath)
}

// UnpackGetSettingBool is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1bfcc24e.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) UnpackGetSettingBool(data []byte) (bool, error) {
	out, err := rocketDAONodeTrustedSettingsMinipool.abi.Unpack("getSettingBool", data)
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
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) PackGetSettingUint(settingPath string) []byte {
	enc, err := rocketDAONodeTrustedSettingsMinipool.abi.Pack("getSettingUint", settingPath)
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
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) TryPackGetSettingUint(settingPath string) ([]byte, error) {
	return rocketDAONodeTrustedSettingsMinipool.abi.Pack("getSettingUint", settingPath)
}

// UnpackGetSettingUint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc56710ff.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) UnpackGetSettingUint(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMinipool.abi.Unpack("getSettingUint", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackIsWithinBondReductionWindow is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8b663dbc.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isWithinBondReductionWindow(uint256 _time) view returns(bool)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) PackIsWithinBondReductionWindow(time *big.Int) []byte {
	enc, err := rocketDAONodeTrustedSettingsMinipool.abi.Pack("isWithinBondReductionWindow", time)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsWithinBondReductionWindow is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8b663dbc.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isWithinBondReductionWindow(uint256 _time) view returns(bool)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) TryPackIsWithinBondReductionWindow(time *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedSettingsMinipool.abi.Pack("isWithinBondReductionWindow", time)
}

// UnpackIsWithinBondReductionWindow is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8b663dbc.
//
// Solidity: function isWithinBondReductionWindow(uint256 _time) view returns(bool)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) UnpackIsWithinBondReductionWindow(data []byte) (bool, error) {
	out, err := rocketDAONodeTrustedSettingsMinipool.abi.Unpack("isWithinBondReductionWindow", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackSetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a57d018.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingBool(string _settingPath, bool _value) returns()
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) PackSetSettingBool(settingPath string, value bool) []byte {
	enc, err := rocketDAONodeTrustedSettingsMinipool.abi.Pack("setSettingBool", settingPath, value)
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
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) TryPackSetSettingBool(settingPath string, value bool) ([]byte, error) {
	return rocketDAONodeTrustedSettingsMinipool.abi.Pack("setSettingBool", settingPath, value)
}

// PackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) PackSetSettingUint(settingPath string, value *big.Int) []byte {
	enc, err := rocketDAONodeTrustedSettingsMinipool.abi.Pack("setSettingUint", settingPath, value)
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
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) TryPackSetSettingUint(settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedSettingsMinipool.abi.Pack("setSettingUint", settingPath, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) PackVersion() []byte {
	enc, err := rocketDAONodeTrustedSettingsMinipool.abi.Pack("version")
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
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) TryPackVersion() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMinipool.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrustedSettingsMinipool *RocketDAONodeTrustedSettingsMinipool) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAONodeTrustedSettingsMinipool.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
