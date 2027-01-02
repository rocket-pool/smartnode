// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaoprotocolsettingsmegapool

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

// RocketDAOProtocolSettingsMegapoolMetaData contains all meta data concerning the RocketDAOProtocolSettingsMegapool contract.
var RocketDAOProtocolSettingsMegapoolMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getDissolvePenalty\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLateNotifyFine\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMaximumEthPenalty\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNotifyThreshold\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPenaltyThreshold\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddressList\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTimeBeforeDissolve\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUserDistributeDelay\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUserDistributeDelayWithShortfall\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initialise\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"setSettingAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address[]\",\"name\":\"_value\",\"type\":\"address[]\"}],\"name\":\"setSettingAddressList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"setSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAOProtocolSettingsMegapool",
}

// RocketDAOProtocolSettingsMegapool is an auto generated Go binding around an Ethereum contract.
type RocketDAOProtocolSettingsMegapool struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOProtocolSettingsMegapool) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOProtocolSettingsMegapool creates a new instance of RocketDAOProtocolSettingsMegapool.
func NewRocketDAOProtocolSettingsMegapool() *RocketDAOProtocolSettingsMegapool {
	parsed, err := RocketDAOProtocolSettingsMegapoolMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOProtocolSettingsMegapool{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOProtocolSettingsMegapool) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetDissolvePenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x85fbb611.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDissolvePenalty() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackGetDissolvePenalty() []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("getDissolvePenalty")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetDissolvePenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x85fbb611.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getDissolvePenalty() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackGetDissolvePenalty() ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("getDissolvePenalty")
}

// UnpackGetDissolvePenalty is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x85fbb611.
//
// Solidity: function getDissolvePenalty() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) UnpackGetDissolvePenalty(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMegapool.abi.Unpack("getDissolvePenalty", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLateNotifyFine is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdb3f7d8e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLateNotifyFine() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackGetLateNotifyFine() []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("getLateNotifyFine")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLateNotifyFine is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdb3f7d8e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLateNotifyFine() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackGetLateNotifyFine() ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("getLateNotifyFine")
}

// UnpackGetLateNotifyFine is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdb3f7d8e.
//
// Solidity: function getLateNotifyFine() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) UnpackGetLateNotifyFine(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMegapool.abi.Unpack("getLateNotifyFine", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMaximumEthPenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe8a0a4ee.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMaximumEthPenalty() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackGetMaximumEthPenalty() []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("getMaximumEthPenalty")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMaximumEthPenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe8a0a4ee.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMaximumEthPenalty() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackGetMaximumEthPenalty() ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("getMaximumEthPenalty")
}

// UnpackGetMaximumEthPenalty is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe8a0a4ee.
//
// Solidity: function getMaximumEthPenalty() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) UnpackGetMaximumEthPenalty(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMegapool.abi.Unpack("getMaximumEthPenalty", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNotifyThreshold is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7dd227e6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNotifyThreshold() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackGetNotifyThreshold() []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("getNotifyThreshold")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNotifyThreshold is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7dd227e6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNotifyThreshold() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackGetNotifyThreshold() ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("getNotifyThreshold")
}

// UnpackGetNotifyThreshold is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7dd227e6.
//
// Solidity: function getNotifyThreshold() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) UnpackGetNotifyThreshold(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMegapool.abi.Unpack("getNotifyThreshold", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPenaltyThreshold is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9043195a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPenaltyThreshold() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackGetPenaltyThreshold() []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("getPenaltyThreshold")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPenaltyThreshold is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9043195a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPenaltyThreshold() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackGetPenaltyThreshold() ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("getPenaltyThreshold")
}

// UnpackGetPenaltyThreshold is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9043195a.
//
// Solidity: function getPenaltyThreshold() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) UnpackGetPenaltyThreshold(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMegapool.abi.Unpack("getPenaltyThreshold", data)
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
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackGetSettingAddress(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("getSettingAddress", settingPath)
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
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackGetSettingAddress(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("getSettingAddress", settingPath)
}

// UnpackGetSettingAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1386a244.
//
// Solidity: function getSettingAddress(string _settingPath) view returns(address)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) UnpackGetSettingAddress(data []byte) (common.Address, error) {
	out, err := rocketDAOProtocolSettingsMegapool.abi.Unpack("getSettingAddress", data)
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
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackGetSettingAddressList(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("getSettingAddressList", settingPath)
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
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackGetSettingAddressList(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("getSettingAddressList", settingPath)
}

// UnpackGetSettingAddressList is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x232c187a.
//
// Solidity: function getSettingAddressList(string _settingPath) view returns(address[])
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) UnpackGetSettingAddressList(data []byte) ([]common.Address, error) {
	out, err := rocketDAOProtocolSettingsMegapool.abi.Unpack("getSettingAddressList", data)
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
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackGetSettingBool(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("getSettingBool", settingPath)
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
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackGetSettingBool(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("getSettingBool", settingPath)
}

// UnpackGetSettingBool is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1bfcc24e.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) UnpackGetSettingBool(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsMegapool.abi.Unpack("getSettingBool", data)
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
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackGetSettingUint(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("getSettingUint", settingPath)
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
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackGetSettingUint(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("getSettingUint", settingPath)
}

// UnpackGetSettingUint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc56710ff.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) UnpackGetSettingUint(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMegapool.abi.Unpack("getSettingUint", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetTimeBeforeDissolve is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x68e50b24.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTimeBeforeDissolve() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackGetTimeBeforeDissolve() []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("getTimeBeforeDissolve")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTimeBeforeDissolve is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x68e50b24.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTimeBeforeDissolve() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackGetTimeBeforeDissolve() ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("getTimeBeforeDissolve")
}

// UnpackGetTimeBeforeDissolve is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x68e50b24.
//
// Solidity: function getTimeBeforeDissolve() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) UnpackGetTimeBeforeDissolve(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMegapool.abi.Unpack("getTimeBeforeDissolve", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetUserDistributeDelay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3a9b6375.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUserDistributeDelay() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackGetUserDistributeDelay() []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("getUserDistributeDelay")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUserDistributeDelay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3a9b6375.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUserDistributeDelay() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackGetUserDistributeDelay() ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("getUserDistributeDelay")
}

// UnpackGetUserDistributeDelay is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3a9b6375.
//
// Solidity: function getUserDistributeDelay() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) UnpackGetUserDistributeDelay(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMegapool.abi.Unpack("getUserDistributeDelay", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetUserDistributeDelayWithShortfall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd2e93e20.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUserDistributeDelayWithShortfall() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackGetUserDistributeDelayWithShortfall() []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("getUserDistributeDelayWithShortfall")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUserDistributeDelayWithShortfall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd2e93e20.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUserDistributeDelayWithShortfall() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackGetUserDistributeDelayWithShortfall() ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("getUserDistributeDelayWithShortfall")
}

// UnpackGetUserDistributeDelayWithShortfall is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd2e93e20.
//
// Solidity: function getUserDistributeDelayWithShortfall() view returns(uint256)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) UnpackGetUserDistributeDelayWithShortfall(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsMegapool.abi.Unpack("getUserDistributeDelayWithShortfall", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackInitialise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x592e6f59.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function initialise() returns()
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackInitialise() []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("initialise")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackInitialise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x592e6f59.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function initialise() returns()
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackInitialise() ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("initialise")
}

// PackSetSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd6cd921e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingAddress(string _settingPath, address _value) returns()
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackSetSettingAddress(settingPath string, value common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("setSettingAddress", settingPath, value)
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
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackSetSettingAddress(settingPath string, value common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("setSettingAddress", settingPath, value)
}

// PackSetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1826005.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingAddressList(string _settingPath, address[] _value) returns()
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackSetSettingAddressList(settingPath string, value []common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("setSettingAddressList", settingPath, value)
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
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackSetSettingAddressList(settingPath string, value []common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("setSettingAddressList", settingPath, value)
}

// PackSetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a57d018.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingBool(string _settingPath, bool _value) returns()
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackSetSettingBool(settingPath string, value bool) []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("setSettingBool", settingPath, value)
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
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackSetSettingBool(settingPath string, value bool) ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("setSettingBool", settingPath, value)
}

// PackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackSetSettingUint(settingPath string, value *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("setSettingUint", settingPath, value)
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
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackSetSettingUint(settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("setSettingUint", settingPath, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) PackVersion() []byte {
	enc, err := rocketDAOProtocolSettingsMegapool.abi.Pack("version")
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
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) TryPackVersion() ([]byte, error) {
	return rocketDAOProtocolSettingsMegapool.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsMegapool *RocketDAOProtocolSettingsMegapool) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolSettingsMegapool.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
