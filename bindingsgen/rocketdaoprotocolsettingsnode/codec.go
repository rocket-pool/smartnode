// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaoprotocolsettingsnode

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

// RocketDAOProtocolSettingsNodeMetaData contains all meta data concerning the RocketDAOProtocolSettingsNode contract.
var RocketDAOProtocolSettingsNodeMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getBaseBondArray\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDepositEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMaximumStakeForVotingPower\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMinimumLegacyRPLStake\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReducedBond\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRegistrationEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddressList\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSmoothingPoolRegistrationEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUnstakingPeriod\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVacantMinipoolsEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getWithdrawalCooldown\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"setSettingAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address[]\",\"name\":\"_value\",\"type\":\"address[]\"}],\"name\":\"setSettingAddressList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"setSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAOProtocolSettingsNode",
}

// RocketDAOProtocolSettingsNode is an auto generated Go binding around an Ethereum contract.
type RocketDAOProtocolSettingsNode struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOProtocolSettingsNode) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOProtocolSettingsNode creates a new instance of RocketDAOProtocolSettingsNode.
func NewRocketDAOProtocolSettingsNode() *RocketDAOProtocolSettingsNode {
	parsed, err := RocketDAOProtocolSettingsNodeMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOProtocolSettingsNode{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOProtocolSettingsNode) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetBaseBondArray is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1dd9a0c1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getBaseBondArray() pure returns(uint256[])
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackGetBaseBondArray() []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("getBaseBondArray")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetBaseBondArray is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1dd9a0c1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getBaseBondArray() pure returns(uint256[])
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackGetBaseBondArray() ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("getBaseBondArray")
}

// UnpackGetBaseBondArray is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1dd9a0c1.
//
// Solidity: function getBaseBondArray() pure returns(uint256[])
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackGetBaseBondArray(data []byte) ([]*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("getBaseBondArray", data)
	if err != nil {
		return *new([]*big.Int), err
	}
	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)
	return out0, nil
}

// PackGetDepositEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6ada7847.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDepositEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackGetDepositEnabled() []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("getDepositEnabled")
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
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackGetDepositEnabled() ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("getDepositEnabled")
}

// UnpackGetDepositEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6ada7847.
//
// Solidity: function getDepositEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackGetDepositEnabled(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("getDepositEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetMaximumStakeForVotingPower is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf8ccb33c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMaximumStakeForVotingPower() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackGetMaximumStakeForVotingPower() []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("getMaximumStakeForVotingPower")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMaximumStakeForVotingPower is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf8ccb33c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMaximumStakeForVotingPower() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackGetMaximumStakeForVotingPower() ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("getMaximumStakeForVotingPower")
}

// UnpackGetMaximumStakeForVotingPower is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf8ccb33c.
//
// Solidity: function getMaximumStakeForVotingPower() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackGetMaximumStakeForVotingPower(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("getMaximumStakeForVotingPower", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMinimumLegacyRPLStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xce20fee6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMinimumLegacyRPLStake() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackGetMinimumLegacyRPLStake() []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("getMinimumLegacyRPLStake")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMinimumLegacyRPLStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xce20fee6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMinimumLegacyRPLStake() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackGetMinimumLegacyRPLStake() ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("getMinimumLegacyRPLStake")
}

// UnpackGetMinimumLegacyRPLStake is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xce20fee6.
//
// Solidity: function getMinimumLegacyRPLStake() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackGetMinimumLegacyRPLStake(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("getMinimumLegacyRPLStake", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetReducedBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4c9b75d6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getReducedBond() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackGetReducedBond() []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("getReducedBond")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetReducedBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4c9b75d6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getReducedBond() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackGetReducedBond() ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("getReducedBond")
}

// UnpackGetReducedBond is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4c9b75d6.
//
// Solidity: function getReducedBond() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackGetReducedBond(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("getReducedBond", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRegistrationEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x87b1bb11.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRegistrationEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackGetRegistrationEnabled() []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("getRegistrationEnabled")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRegistrationEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x87b1bb11.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRegistrationEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackGetRegistrationEnabled() ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("getRegistrationEnabled")
}

// UnpackGetRegistrationEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x87b1bb11.
//
// Solidity: function getRegistrationEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackGetRegistrationEnabled(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("getRegistrationEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1386a244.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSettingAddress(string _settingPath) view returns(address)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackGetSettingAddress(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("getSettingAddress", settingPath)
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
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackGetSettingAddress(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("getSettingAddress", settingPath)
}

// UnpackGetSettingAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1386a244.
//
// Solidity: function getSettingAddress(string _settingPath) view returns(address)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackGetSettingAddress(data []byte) (common.Address, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("getSettingAddress", data)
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
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackGetSettingAddressList(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("getSettingAddressList", settingPath)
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
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackGetSettingAddressList(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("getSettingAddressList", settingPath)
}

// UnpackGetSettingAddressList is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x232c187a.
//
// Solidity: function getSettingAddressList(string _settingPath) view returns(address[])
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackGetSettingAddressList(data []byte) ([]common.Address, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("getSettingAddressList", data)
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
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackGetSettingBool(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("getSettingBool", settingPath)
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
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackGetSettingBool(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("getSettingBool", settingPath)
}

// UnpackGetSettingBool is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1bfcc24e.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackGetSettingBool(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("getSettingBool", data)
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
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackGetSettingUint(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("getSettingUint", settingPath)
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
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackGetSettingUint(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("getSettingUint", settingPath)
}

// UnpackGetSettingUint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc56710ff.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackGetSettingUint(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("getSettingUint", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetSmoothingPoolRegistrationEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x01dd1629.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSmoothingPoolRegistrationEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackGetSmoothingPoolRegistrationEnabled() []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("getSmoothingPoolRegistrationEnabled")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSmoothingPoolRegistrationEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x01dd1629.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSmoothingPoolRegistrationEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackGetSmoothingPoolRegistrationEnabled() ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("getSmoothingPoolRegistrationEnabled")
}

// UnpackGetSmoothingPoolRegistrationEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x01dd1629.
//
// Solidity: function getSmoothingPoolRegistrationEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackGetSmoothingPoolRegistrationEnabled(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("getSmoothingPoolRegistrationEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetUnstakingPeriod is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x36f837a8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUnstakingPeriod() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackGetUnstakingPeriod() []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("getUnstakingPeriod")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUnstakingPeriod is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x36f837a8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUnstakingPeriod() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackGetUnstakingPeriod() ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("getUnstakingPeriod")
}

// UnpackGetUnstakingPeriod is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x36f837a8.
//
// Solidity: function getUnstakingPeriod() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackGetUnstakingPeriod(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("getUnstakingPeriod", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVacantMinipoolsEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x46faa236.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVacantMinipoolsEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackGetVacantMinipoolsEnabled() []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("getVacantMinipoolsEnabled")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVacantMinipoolsEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x46faa236.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVacantMinipoolsEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackGetVacantMinipoolsEnabled() ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("getVacantMinipoolsEnabled")
}

// UnpackGetVacantMinipoolsEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x46faa236.
//
// Solidity: function getVacantMinipoolsEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackGetVacantMinipoolsEnabled(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("getVacantMinipoolsEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetWithdrawalCooldown is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd999c9b2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getWithdrawalCooldown() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackGetWithdrawalCooldown() []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("getWithdrawalCooldown")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetWithdrawalCooldown is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd999c9b2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getWithdrawalCooldown() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackGetWithdrawalCooldown() ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("getWithdrawalCooldown")
}

// UnpackGetWithdrawalCooldown is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd999c9b2.
//
// Solidity: function getWithdrawalCooldown() view returns(uint256)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackGetWithdrawalCooldown(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("getWithdrawalCooldown", data)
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
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackSetSettingAddress(settingPath string, value common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("setSettingAddress", settingPath, value)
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
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackSetSettingAddress(settingPath string, value common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("setSettingAddress", settingPath, value)
}

// PackSetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1826005.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingAddressList(string _settingPath, address[] _value) returns()
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackSetSettingAddressList(settingPath string, value []common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("setSettingAddressList", settingPath, value)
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
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackSetSettingAddressList(settingPath string, value []common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("setSettingAddressList", settingPath, value)
}

// PackSetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a57d018.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingBool(string _settingPath, bool _value) returns()
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackSetSettingBool(settingPath string, value bool) []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("setSettingBool", settingPath, value)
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
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackSetSettingBool(settingPath string, value bool) ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("setSettingBool", settingPath, value)
}

// PackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackSetSettingUint(settingPath string, value *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("setSettingUint", settingPath, value)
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
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackSetSettingUint(settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("setSettingUint", settingPath, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) PackVersion() []byte {
	enc, err := rocketDAOProtocolSettingsNode.abi.Pack("version")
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
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) TryPackVersion() ([]byte, error) {
	return rocketDAOProtocolSettingsNode.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsNode *RocketDAOProtocolSettingsNode) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolSettingsNode.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
