// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaonodetrustedsettingsmembers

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

// RocketDAONodeTrustedSettingsMembersMetaData contains all meta data concerning the RocketDAONodeTrustedSettingsMembers contract.
var RocketDAONodeTrustedSettingsMembersMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getChallengeCooldown\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getChallengeCost\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getChallengeWindow\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMinipoolUnbondedMax\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMinipoolUnbondedMinFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getQuorum\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRPLBond\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"setSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAONodeTrustedSettingsMembers",
}

// RocketDAONodeTrustedSettingsMembers is an auto generated Go binding around an Ethereum contract.
type RocketDAONodeTrustedSettingsMembers struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAONodeTrustedSettingsMembers) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAONodeTrustedSettingsMembers creates a new instance of RocketDAONodeTrustedSettingsMembers.
func NewRocketDAONodeTrustedSettingsMembers() *RocketDAONodeTrustedSettingsMembers {
	parsed, err := RocketDAONodeTrustedSettingsMembersMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAONodeTrustedSettingsMembers{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAONodeTrustedSettingsMembers) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedSettingsMembers.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetChallengeCooldown is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4a037400.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getChallengeCooldown() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) PackGetChallengeCooldown() []byte {
	enc, err := rocketDAONodeTrustedSettingsMembers.abi.Pack("getChallengeCooldown")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetChallengeCooldown is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4a037400.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getChallengeCooldown() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) TryPackGetChallengeCooldown() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMembers.abi.Pack("getChallengeCooldown")
}

// UnpackGetChallengeCooldown is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4a037400.
//
// Solidity: function getChallengeCooldown() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) UnpackGetChallengeCooldown(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMembers.abi.Unpack("getChallengeCooldown", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetChallengeCost is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xec5b4616.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getChallengeCost() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) PackGetChallengeCost() []byte {
	enc, err := rocketDAONodeTrustedSettingsMembers.abi.Pack("getChallengeCost")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetChallengeCost is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xec5b4616.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getChallengeCost() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) TryPackGetChallengeCost() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMembers.abi.Pack("getChallengeCost")
}

// UnpackGetChallengeCost is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xec5b4616.
//
// Solidity: function getChallengeCost() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) UnpackGetChallengeCost(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMembers.abi.Unpack("getChallengeCost", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetChallengeWindow is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6a50c71e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getChallengeWindow() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) PackGetChallengeWindow() []byte {
	enc, err := rocketDAONodeTrustedSettingsMembers.abi.Pack("getChallengeWindow")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetChallengeWindow is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6a50c71e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getChallengeWindow() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) TryPackGetChallengeWindow() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMembers.abi.Pack("getChallengeWindow")
}

// UnpackGetChallengeWindow is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6a50c71e.
//
// Solidity: function getChallengeWindow() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) UnpackGetChallengeWindow(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMembers.abi.Unpack("getChallengeWindow", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMinipoolUnbondedMax is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb4d42087.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMinipoolUnbondedMax() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) PackGetMinipoolUnbondedMax() []byte {
	enc, err := rocketDAONodeTrustedSettingsMembers.abi.Pack("getMinipoolUnbondedMax")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMinipoolUnbondedMax is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb4d42087.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMinipoolUnbondedMax() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) TryPackGetMinipoolUnbondedMax() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMembers.abi.Pack("getMinipoolUnbondedMax")
}

// UnpackGetMinipoolUnbondedMax is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb4d42087.
//
// Solidity: function getMinipoolUnbondedMax() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) UnpackGetMinipoolUnbondedMax(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMembers.abi.Unpack("getMinipoolUnbondedMax", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMinipoolUnbondedMinFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcbec77cd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMinipoolUnbondedMinFee() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) PackGetMinipoolUnbondedMinFee() []byte {
	enc, err := rocketDAONodeTrustedSettingsMembers.abi.Pack("getMinipoolUnbondedMinFee")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMinipoolUnbondedMinFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcbec77cd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMinipoolUnbondedMinFee() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) TryPackGetMinipoolUnbondedMinFee() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMembers.abi.Pack("getMinipoolUnbondedMinFee")
}

// UnpackGetMinipoolUnbondedMinFee is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xcbec77cd.
//
// Solidity: function getMinipoolUnbondedMinFee() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) UnpackGetMinipoolUnbondedMinFee(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMembers.abi.Unpack("getMinipoolUnbondedMinFee", data)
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
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) PackGetQuorum() []byte {
	enc, err := rocketDAONodeTrustedSettingsMembers.abi.Pack("getQuorum")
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
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) TryPackGetQuorum() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMembers.abi.Pack("getQuorum")
}

// UnpackGetQuorum is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc26c12eb.
//
// Solidity: function getQuorum() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) UnpackGetQuorum(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMembers.abi.Unpack("getQuorum", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRPLBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcea5e321.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRPLBond() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) PackGetRPLBond() []byte {
	enc, err := rocketDAONodeTrustedSettingsMembers.abi.Pack("getRPLBond")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRPLBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcea5e321.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRPLBond() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) TryPackGetRPLBond() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMembers.abi.Pack("getRPLBond")
}

// UnpackGetRPLBond is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xcea5e321.
//
// Solidity: function getRPLBond() view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) UnpackGetRPLBond(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMembers.abi.Unpack("getRPLBond", data)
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
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) PackGetSettingBool(settingPath string) []byte {
	enc, err := rocketDAONodeTrustedSettingsMembers.abi.Pack("getSettingBool", settingPath)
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
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) TryPackGetSettingBool(settingPath string) ([]byte, error) {
	return rocketDAONodeTrustedSettingsMembers.abi.Pack("getSettingBool", settingPath)
}

// UnpackGetSettingBool is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1bfcc24e.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) UnpackGetSettingBool(data []byte) (bool, error) {
	out, err := rocketDAONodeTrustedSettingsMembers.abi.Unpack("getSettingBool", data)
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
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) PackGetSettingUint(settingPath string) []byte {
	enc, err := rocketDAONodeTrustedSettingsMembers.abi.Pack("getSettingUint", settingPath)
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
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) TryPackGetSettingUint(settingPath string) ([]byte, error) {
	return rocketDAONodeTrustedSettingsMembers.abi.Pack("getSettingUint", settingPath)
}

// UnpackGetSettingUint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc56710ff.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) UnpackGetSettingUint(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedSettingsMembers.abi.Unpack("getSettingUint", data)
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
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) PackSetSettingBool(settingPath string, value bool) []byte {
	enc, err := rocketDAONodeTrustedSettingsMembers.abi.Pack("setSettingBool", settingPath, value)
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
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) TryPackSetSettingBool(settingPath string, value bool) ([]byte, error) {
	return rocketDAONodeTrustedSettingsMembers.abi.Pack("setSettingBool", settingPath, value)
}

// PackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) PackSetSettingUint(settingPath string, value *big.Int) []byte {
	enc, err := rocketDAONodeTrustedSettingsMembers.abi.Pack("setSettingUint", settingPath, value)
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
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) TryPackSetSettingUint(settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedSettingsMembers.abi.Pack("setSettingUint", settingPath, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) PackVersion() []byte {
	enc, err := rocketDAONodeTrustedSettingsMembers.abi.Pack("version")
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
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) TryPackVersion() ([]byte, error) {
	return rocketDAONodeTrustedSettingsMembers.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrustedSettingsMembers *RocketDAONodeTrustedSettingsMembers) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAONodeTrustedSettingsMembers.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
