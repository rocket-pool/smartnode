// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaoprotocolsettingsproposals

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

// RocketDAOProtocolSettingsProposalsMetaData contains all meta data concerning the RocketDAOProtocolSettingsProposals contract.
var RocketDAOProtocolSettingsProposalsMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getChallengeBond\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getChallengePeriod\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getExecuteTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getProposalBond\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getProposalMaxBlockAge\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getProposalQuorum\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getProposalVetoQuorum\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddressList\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVoteDelayTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVotePhase1Time\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVotePhase2Time\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"setSettingAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address[]\",\"name\":\"_value\",\"type\":\"address[]\"}],\"name\":\"setSettingAddressList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"setSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAOProtocolSettingsProposals",
}

// RocketDAOProtocolSettingsProposals is an auto generated Go binding around an Ethereum contract.
type RocketDAOProtocolSettingsProposals struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOProtocolSettingsProposals) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOProtocolSettingsProposals creates a new instance of RocketDAOProtocolSettingsProposals.
func NewRocketDAOProtocolSettingsProposals() *RocketDAOProtocolSettingsProposals {
	parsed, err := RocketDAOProtocolSettingsProposalsMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOProtocolSettingsProposals{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOProtocolSettingsProposals) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetChallengeBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1112996.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getChallengeBond() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackGetChallengeBond() []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("getChallengeBond")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetChallengeBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1112996.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getChallengeBond() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackGetChallengeBond() ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("getChallengeBond")
}

// UnpackGetChallengeBond is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc1112996.
//
// Solidity: function getChallengeBond() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackGetChallengeBond(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("getChallengeBond", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetChallengePeriod is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7864b77d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getChallengePeriod() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackGetChallengePeriod() []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("getChallengePeriod")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetChallengePeriod is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7864b77d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getChallengePeriod() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackGetChallengePeriod() ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("getChallengePeriod")
}

// UnpackGetChallengePeriod is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7864b77d.
//
// Solidity: function getChallengePeriod() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackGetChallengePeriod(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("getChallengePeriod", data)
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackGetExecuteTime() []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("getExecuteTime")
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackGetExecuteTime() ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("getExecuteTime")
}

// UnpackGetExecuteTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0a092a4e.
//
// Solidity: function getExecuteTime() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackGetExecuteTime(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("getExecuteTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetProposalBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1b61cd22.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getProposalBond() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackGetProposalBond() []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("getProposalBond")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetProposalBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1b61cd22.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getProposalBond() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackGetProposalBond() ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("getProposalBond")
}

// UnpackGetProposalBond is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1b61cd22.
//
// Solidity: function getProposalBond() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackGetProposalBond(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("getProposalBond", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetProposalMaxBlockAge is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf9ef0252.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getProposalMaxBlockAge() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackGetProposalMaxBlockAge() []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("getProposalMaxBlockAge")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetProposalMaxBlockAge is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf9ef0252.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getProposalMaxBlockAge() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackGetProposalMaxBlockAge() ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("getProposalMaxBlockAge")
}

// UnpackGetProposalMaxBlockAge is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf9ef0252.
//
// Solidity: function getProposalMaxBlockAge() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackGetProposalMaxBlockAge(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("getProposalMaxBlockAge", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetProposalQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8e0add62.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getProposalQuorum() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackGetProposalQuorum() []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("getProposalQuorum")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetProposalQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8e0add62.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getProposalQuorum() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackGetProposalQuorum() ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("getProposalQuorum")
}

// UnpackGetProposalQuorum is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8e0add62.
//
// Solidity: function getProposalQuorum() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackGetProposalQuorum(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("getProposalQuorum", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetProposalVetoQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xde249462.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getProposalVetoQuorum() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackGetProposalVetoQuorum() []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("getProposalVetoQuorum")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetProposalVetoQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xde249462.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getProposalVetoQuorum() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackGetProposalVetoQuorum() ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("getProposalVetoQuorum")
}

// UnpackGetProposalVetoQuorum is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xde249462.
//
// Solidity: function getProposalVetoQuorum() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackGetProposalVetoQuorum(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("getProposalVetoQuorum", data)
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackGetSettingAddress(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("getSettingAddress", settingPath)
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackGetSettingAddress(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("getSettingAddress", settingPath)
}

// UnpackGetSettingAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1386a244.
//
// Solidity: function getSettingAddress(string _settingPath) view returns(address)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackGetSettingAddress(data []byte) (common.Address, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("getSettingAddress", data)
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackGetSettingAddressList(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("getSettingAddressList", settingPath)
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackGetSettingAddressList(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("getSettingAddressList", settingPath)
}

// UnpackGetSettingAddressList is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x232c187a.
//
// Solidity: function getSettingAddressList(string _settingPath) view returns(address[])
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackGetSettingAddressList(data []byte) ([]common.Address, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("getSettingAddressList", data)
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackGetSettingBool(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("getSettingBool", settingPath)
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackGetSettingBool(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("getSettingBool", settingPath)
}

// UnpackGetSettingBool is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1bfcc24e.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackGetSettingBool(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("getSettingBool", data)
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackGetSettingUint(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("getSettingUint", settingPath)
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackGetSettingUint(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("getSettingUint", settingPath)
}

// UnpackGetSettingUint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc56710ff.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackGetSettingUint(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("getSettingUint", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVoteDelayTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x10f66424.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVoteDelayTime() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackGetVoteDelayTime() []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("getVoteDelayTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVoteDelayTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x10f66424.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVoteDelayTime() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackGetVoteDelayTime() ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("getVoteDelayTime")
}

// UnpackGetVoteDelayTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x10f66424.
//
// Solidity: function getVoteDelayTime() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackGetVoteDelayTime(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("getVoteDelayTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVotePhase1Time is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfb587022.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVotePhase1Time() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackGetVotePhase1Time() []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("getVotePhase1Time")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVotePhase1Time is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfb587022.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVotePhase1Time() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackGetVotePhase1Time() ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("getVotePhase1Time")
}

// UnpackGetVotePhase1Time is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfb587022.
//
// Solidity: function getVotePhase1Time() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackGetVotePhase1Time(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("getVotePhase1Time", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVotePhase2Time is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1e0aa3f2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVotePhase2Time() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackGetVotePhase2Time() []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("getVotePhase2Time")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVotePhase2Time is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1e0aa3f2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVotePhase2Time() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackGetVotePhase2Time() ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("getVotePhase2Time")
}

// UnpackGetVotePhase2Time is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1e0aa3f2.
//
// Solidity: function getVotePhase2Time() view returns(uint256)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackGetVotePhase2Time(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("getVotePhase2Time", data)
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackSetSettingAddress(settingPath string, value common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("setSettingAddress", settingPath, value)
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackSetSettingAddress(settingPath string, value common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("setSettingAddress", settingPath, value)
}

// PackSetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1826005.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingAddressList(string _settingPath, address[] _value) returns()
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackSetSettingAddressList(settingPath string, value []common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("setSettingAddressList", settingPath, value)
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackSetSettingAddressList(settingPath string, value []common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("setSettingAddressList", settingPath, value)
}

// PackSetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a57d018.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingBool(string _settingPath, bool _value) returns()
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackSetSettingBool(settingPath string, value bool) []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("setSettingBool", settingPath, value)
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackSetSettingBool(settingPath string, value bool) ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("setSettingBool", settingPath, value)
}

// PackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackSetSettingUint(settingPath string, value *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("setSettingUint", settingPath, value)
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackSetSettingUint(settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("setSettingUint", settingPath, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) PackVersion() []byte {
	enc, err := rocketDAOProtocolSettingsProposals.abi.Pack("version")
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
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) TryPackVersion() ([]byte, error) {
	return rocketDAOProtocolSettingsProposals.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsProposals *RocketDAOProtocolSettingsProposals) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolSettingsProposals.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
