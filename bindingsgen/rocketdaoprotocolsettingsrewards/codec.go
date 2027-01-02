// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaoprotocolsettingsrewards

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

// RocketDAOProtocolSettingsRewardsMetaData contains all meta data concerning the RocketDAOProtocolSettingsRewards contract.
var RocketDAOProtocolSettingsRewardsMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getRewardsClaimIntervalPeriods\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRewardsClaimIntervalTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_contractName\",\"type\":\"string\"}],\"name\":\"getRewardsClaimerPerc\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRewardsClaimersNodePerc\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRewardsClaimersPerc\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"trustedNodePerc\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolPerc\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nodePerc\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRewardsClaimersProtocolPerc\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRewardsClaimersTimeUpdated\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRewardsClaimersTrustedNodePerc\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddressList\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"setSettingAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address[]\",\"name\":\"_value\",\"type\":\"address[]\"}],\"name\":\"setSettingAddressList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"setSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_trustedNodePercent\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_protocolPercent\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_nodePercent\",\"type\":\"uint256\"}],\"name\":\"setSettingRewardsClaimers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAOProtocolSettingsRewards",
}

// RocketDAOProtocolSettingsRewards is an auto generated Go binding around an Ethereum contract.
type RocketDAOProtocolSettingsRewards struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOProtocolSettingsRewards) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOProtocolSettingsRewards creates a new instance of RocketDAOProtocolSettingsRewards.
func NewRocketDAOProtocolSettingsRewards() *RocketDAOProtocolSettingsRewards {
	parsed, err := RocketDAOProtocolSettingsRewardsMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOProtocolSettingsRewards{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOProtocolSettingsRewards) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetRewardsClaimIntervalPeriods is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe9cbfa02.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRewardsClaimIntervalPeriods() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackGetRewardsClaimIntervalPeriods() []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimIntervalPeriods")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRewardsClaimIntervalPeriods is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe9cbfa02.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRewardsClaimIntervalPeriods() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackGetRewardsClaimIntervalPeriods() ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimIntervalPeriods")
}

// UnpackGetRewardsClaimIntervalPeriods is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe9cbfa02.
//
// Solidity: function getRewardsClaimIntervalPeriods() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) UnpackGetRewardsClaimIntervalPeriods(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsRewards.abi.Unpack("getRewardsClaimIntervalPeriods", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRewardsClaimIntervalTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x94e5d512.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRewardsClaimIntervalTime() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackGetRewardsClaimIntervalTime() []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimIntervalTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRewardsClaimIntervalTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x94e5d512.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRewardsClaimIntervalTime() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackGetRewardsClaimIntervalTime() ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimIntervalTime")
}

// UnpackGetRewardsClaimIntervalTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x94e5d512.
//
// Solidity: function getRewardsClaimIntervalTime() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) UnpackGetRewardsClaimIntervalTime(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsRewards.abi.Unpack("getRewardsClaimIntervalTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRewardsClaimerPerc is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd4f4697e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRewardsClaimerPerc(string _contractName) view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackGetRewardsClaimerPerc(contractName string) []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimerPerc", contractName)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRewardsClaimerPerc is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd4f4697e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRewardsClaimerPerc(string _contractName) view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackGetRewardsClaimerPerc(contractName string) ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimerPerc", contractName)
}

// UnpackGetRewardsClaimerPerc is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd4f4697e.
//
// Solidity: function getRewardsClaimerPerc(string _contractName) view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) UnpackGetRewardsClaimerPerc(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsRewards.abi.Unpack("getRewardsClaimerPerc", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRewardsClaimersNodePerc is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x22462542.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRewardsClaimersNodePerc() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackGetRewardsClaimersNodePerc() []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimersNodePerc")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRewardsClaimersNodePerc is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x22462542.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRewardsClaimersNodePerc() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackGetRewardsClaimersNodePerc() ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimersNodePerc")
}

// UnpackGetRewardsClaimersNodePerc is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x22462542.
//
// Solidity: function getRewardsClaimersNodePerc() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) UnpackGetRewardsClaimersNodePerc(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsRewards.abi.Unpack("getRewardsClaimersNodePerc", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRewardsClaimersPerc is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1854c4b4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRewardsClaimersPerc() view returns(uint256 trustedNodePerc, uint256 protocolPerc, uint256 nodePerc)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackGetRewardsClaimersPerc() []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimersPerc")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRewardsClaimersPerc is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1854c4b4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRewardsClaimersPerc() view returns(uint256 trustedNodePerc, uint256 protocolPerc, uint256 nodePerc)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackGetRewardsClaimersPerc() ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimersPerc")
}

// GetRewardsClaimersPercOutput serves as a container for the return parameters of contract
// method GetRewardsClaimersPerc.
type GetRewardsClaimersPercOutput struct {
	TrustedNodePerc *big.Int
	ProtocolPerc    *big.Int
	NodePerc        *big.Int
}

// UnpackGetRewardsClaimersPerc is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1854c4b4.
//
// Solidity: function getRewardsClaimersPerc() view returns(uint256 trustedNodePerc, uint256 protocolPerc, uint256 nodePerc)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) UnpackGetRewardsClaimersPerc(data []byte) (GetRewardsClaimersPercOutput, error) {
	out, err := rocketDAOProtocolSettingsRewards.abi.Unpack("getRewardsClaimersPerc", data)
	outstruct := new(GetRewardsClaimersPercOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.TrustedNodePerc = abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	outstruct.ProtocolPerc = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	outstruct.NodePerc = abi.ConvertType(out[2], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackGetRewardsClaimersProtocolPerc is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc9304b37.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRewardsClaimersProtocolPerc() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackGetRewardsClaimersProtocolPerc() []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimersProtocolPerc")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRewardsClaimersProtocolPerc is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc9304b37.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRewardsClaimersProtocolPerc() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackGetRewardsClaimersProtocolPerc() ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimersProtocolPerc")
}

// UnpackGetRewardsClaimersProtocolPerc is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc9304b37.
//
// Solidity: function getRewardsClaimersProtocolPerc() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) UnpackGetRewardsClaimersProtocolPerc(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsRewards.abi.Unpack("getRewardsClaimersProtocolPerc", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRewardsClaimersTimeUpdated is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x241ca5f6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRewardsClaimersTimeUpdated() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackGetRewardsClaimersTimeUpdated() []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimersTimeUpdated")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRewardsClaimersTimeUpdated is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x241ca5f6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRewardsClaimersTimeUpdated() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackGetRewardsClaimersTimeUpdated() ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimersTimeUpdated")
}

// UnpackGetRewardsClaimersTimeUpdated is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x241ca5f6.
//
// Solidity: function getRewardsClaimersTimeUpdated() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) UnpackGetRewardsClaimersTimeUpdated(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsRewards.abi.Unpack("getRewardsClaimersTimeUpdated", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRewardsClaimersTrustedNodePerc is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x92cdb9f0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRewardsClaimersTrustedNodePerc() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackGetRewardsClaimersTrustedNodePerc() []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimersTrustedNodePerc")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRewardsClaimersTrustedNodePerc is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x92cdb9f0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRewardsClaimersTrustedNodePerc() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackGetRewardsClaimersTrustedNodePerc() ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("getRewardsClaimersTrustedNodePerc")
}

// UnpackGetRewardsClaimersTrustedNodePerc is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x92cdb9f0.
//
// Solidity: function getRewardsClaimersTrustedNodePerc() view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) UnpackGetRewardsClaimersTrustedNodePerc(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsRewards.abi.Unpack("getRewardsClaimersTrustedNodePerc", data)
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
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackGetSettingAddress(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("getSettingAddress", settingPath)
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
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackGetSettingAddress(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("getSettingAddress", settingPath)
}

// UnpackGetSettingAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1386a244.
//
// Solidity: function getSettingAddress(string _settingPath) view returns(address)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) UnpackGetSettingAddress(data []byte) (common.Address, error) {
	out, err := rocketDAOProtocolSettingsRewards.abi.Unpack("getSettingAddress", data)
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
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackGetSettingAddressList(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("getSettingAddressList", settingPath)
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
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackGetSettingAddressList(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("getSettingAddressList", settingPath)
}

// UnpackGetSettingAddressList is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x232c187a.
//
// Solidity: function getSettingAddressList(string _settingPath) view returns(address[])
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) UnpackGetSettingAddressList(data []byte) ([]common.Address, error) {
	out, err := rocketDAOProtocolSettingsRewards.abi.Unpack("getSettingAddressList", data)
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
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackGetSettingBool(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("getSettingBool", settingPath)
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
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackGetSettingBool(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("getSettingBool", settingPath)
}

// UnpackGetSettingBool is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1bfcc24e.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) UnpackGetSettingBool(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsRewards.abi.Unpack("getSettingBool", data)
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
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackGetSettingUint(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("getSettingUint", settingPath)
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
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackGetSettingUint(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("getSettingUint", settingPath)
}

// UnpackGetSettingUint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc56710ff.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) UnpackGetSettingUint(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsRewards.abi.Unpack("getSettingUint", data)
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
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackSetSettingAddress(settingPath string, value common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("setSettingAddress", settingPath, value)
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
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackSetSettingAddress(settingPath string, value common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("setSettingAddress", settingPath, value)
}

// PackSetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1826005.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingAddressList(string _settingPath, address[] _value) returns()
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackSetSettingAddressList(settingPath string, value []common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("setSettingAddressList", settingPath, value)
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
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackSetSettingAddressList(settingPath string, value []common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("setSettingAddressList", settingPath, value)
}

// PackSetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a57d018.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingBool(string _settingPath, bool _value) returns()
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackSetSettingBool(settingPath string, value bool) []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("setSettingBool", settingPath, value)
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
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackSetSettingBool(settingPath string, value bool) ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("setSettingBool", settingPath, value)
}

// PackSetSettingRewardsClaimers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xad758805.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingRewardsClaimers(uint256 _trustedNodePercent, uint256 _protocolPercent, uint256 _nodePercent) returns()
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackSetSettingRewardsClaimers(trustedNodePercent *big.Int, protocolPercent *big.Int, nodePercent *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("setSettingRewardsClaimers", trustedNodePercent, protocolPercent, nodePercent)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetSettingRewardsClaimers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xad758805.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setSettingRewardsClaimers(uint256 _trustedNodePercent, uint256 _protocolPercent, uint256 _nodePercent) returns()
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackSetSettingRewardsClaimers(trustedNodePercent *big.Int, protocolPercent *big.Int, nodePercent *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("setSettingRewardsClaimers", trustedNodePercent, protocolPercent, nodePercent)
}

// PackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackSetSettingUint(settingPath string, value *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("setSettingUint", settingPath, value)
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
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackSetSettingUint(settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("setSettingUint", settingPath, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) PackVersion() []byte {
	enc, err := rocketDAOProtocolSettingsRewards.abi.Pack("version")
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
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) TryPackVersion() ([]byte, error) {
	return rocketDAOProtocolSettingsRewards.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsRewards *RocketDAOProtocolSettingsRewards) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolSettingsRewards.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
