// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaonodetrustedupgrade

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

// RocketDAONodeTrustedUpgradeMetaData contains all meta data concerning the RocketDAONodeTrustedUpgrade contract.
var RocketDAONodeTrustedUpgradeMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"name\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ABIAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"name\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ABIUpgraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"name\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ContractAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"name\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ContractUpgraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"upgradeProposalID\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"upgradeType\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"name\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"UpgradePending\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"upgradeProposalID\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"UpgradeVetoed\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"typeArg\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_contractAbi\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_contractAddress\",\"type\":\"address\"}],\"name\":\"bootstrapUpgrade\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_upgradeProposalID\",\"type\":\"uint256\"}],\"name\":\"execute\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_upgradeProposalID\",\"type\":\"uint256\"}],\"name\":\"getEnd\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_upgradeProposalID\",\"type\":\"uint256\"}],\"name\":\"getExecuted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_upgradeProposalID\",\"type\":\"uint256\"}],\"name\":\"getName\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_upgradeProposalID\",\"type\":\"uint256\"}],\"name\":\"getState\",\"outputs\":[{\"internalType\":\"enumRocketDAONodeTrustedUpgradeInterface.UpgradeProposalState\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotal\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_upgradeProposalID\",\"type\":\"uint256\"}],\"name\":\"getType\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_upgradeProposalID\",\"type\":\"uint256\"}],\"name\":\"getUpgradeABI\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_upgradeProposalID\",\"type\":\"uint256\"}],\"name\":\"getUpgradeAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_upgradeProposalID\",\"type\":\"uint256\"}],\"name\":\"getVetoed\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"typeArg\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_contractAbi\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_contractAddress\",\"type\":\"address\"}],\"name\":\"upgrade\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_upgradeProposalID\",\"type\":\"uint256\"}],\"name\":\"veto\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "RocketDAONodeTrustedUpgrade",
}

// RocketDAONodeTrustedUpgrade is an auto generated Go binding around an Ethereum contract.
type RocketDAONodeTrustedUpgrade struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAONodeTrustedUpgrade) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAONodeTrustedUpgrade creates a new instance of RocketDAONodeTrustedUpgrade.
func NewRocketDAONodeTrustedUpgrade() *RocketDAONodeTrustedUpgrade {
	parsed, err := RocketDAONodeTrustedUpgradeMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAONodeTrustedUpgrade{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAONodeTrustedUpgrade) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackBootstrapUpgrade is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb0ad9a1e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bootstrapUpgrade(string typeArg, string _name, string _contractAbi, address _contractAddress) returns()
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackBootstrapUpgrade(typeArg string, name string, contractAbi string, contractAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("bootstrapUpgrade", typeArg, name, contractAbi, contractAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBootstrapUpgrade is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb0ad9a1e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bootstrapUpgrade(string typeArg, string _name, string _contractAbi, address _contractAddress) returns()
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) TryPackBootstrapUpgrade(typeArg string, name string, contractAbi string, contractAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrustedUpgrade.abi.Pack("bootstrapUpgrade", typeArg, name, contractAbi, contractAddress)
}

// PackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe0d94c1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function execute(uint256 _upgradeProposalID) returns()
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackExecute(upgradeProposalID *big.Int) []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("execute", upgradeProposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe0d94c1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function execute(uint256 _upgradeProposalID) returns()
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) TryPackExecute(upgradeProposalID *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedUpgrade.abi.Pack("execute", upgradeProposalID)
}

// PackGetEnd is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7ee96f6d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getEnd(uint256 _upgradeProposalID) view returns(uint256)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackGetEnd(upgradeProposalID *big.Int) []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("getEnd", upgradeProposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetEnd is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7ee96f6d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getEnd(uint256 _upgradeProposalID) view returns(uint256)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) TryPackGetEnd(upgradeProposalID *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedUpgrade.abi.Pack("getEnd", upgradeProposalID)
}

// UnpackGetEnd is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7ee96f6d.
//
// Solidity: function getEnd(uint256 _upgradeProposalID) view returns(uint256)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackGetEnd(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedUpgrade.abi.Unpack("getEnd", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetExecuted is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x21947507.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getExecuted(uint256 _upgradeProposalID) view returns(bool)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackGetExecuted(upgradeProposalID *big.Int) []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("getExecuted", upgradeProposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetExecuted is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x21947507.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getExecuted(uint256 _upgradeProposalID) view returns(bool)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) TryPackGetExecuted(upgradeProposalID *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedUpgrade.abi.Pack("getExecuted", upgradeProposalID)
}

// UnpackGetExecuted is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x21947507.
//
// Solidity: function getExecuted(uint256 _upgradeProposalID) view returns(bool)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackGetExecuted(data []byte) (bool, error) {
	out, err := rocketDAONodeTrustedUpgrade.abi.Unpack("getExecuted", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6b8ff574.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getName(uint256 _upgradeProposalID) view returns(string)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackGetName(upgradeProposalID *big.Int) []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("getName", upgradeProposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6b8ff574.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getName(uint256 _upgradeProposalID) view returns(string)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) TryPackGetName(upgradeProposalID *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedUpgrade.abi.Pack("getName", upgradeProposalID)
}

// UnpackGetName is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6b8ff574.
//
// Solidity: function getName(uint256 _upgradeProposalID) view returns(string)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackGetName(data []byte) (string, error) {
	out, err := rocketDAONodeTrustedUpgrade.abi.Unpack("getName", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackGetState is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x44c9af28.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getState(uint256 _upgradeProposalID) view returns(uint8)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackGetState(upgradeProposalID *big.Int) []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("getState", upgradeProposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetState is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x44c9af28.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getState(uint256 _upgradeProposalID) view returns(uint8)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) TryPackGetState(upgradeProposalID *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedUpgrade.abi.Pack("getState", upgradeProposalID)
}

// UnpackGetState is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x44c9af28.
//
// Solidity: function getState(uint256 _upgradeProposalID) view returns(uint8)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackGetState(data []byte) (uint8, error) {
	out, err := rocketDAONodeTrustedUpgrade.abi.Unpack("getState", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackGetTotal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x775a25e3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTotal() view returns(uint256)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackGetTotal() []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("getTotal")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTotal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x775a25e3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTotal() view returns(uint256)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) TryPackGetTotal() ([]byte, error) {
	return rocketDAONodeTrustedUpgrade.abi.Pack("getTotal")
}

// UnpackGetTotal is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x775a25e3.
//
// Solidity: function getTotal() view returns(uint256)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackGetTotal(data []byte) (*big.Int, error) {
	out, err := rocketDAONodeTrustedUpgrade.abi.Unpack("getTotal", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetType is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4036ab78.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getType(uint256 _upgradeProposalID) view returns(bytes32)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackGetType(upgradeProposalID *big.Int) []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("getType", upgradeProposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetType is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4036ab78.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getType(uint256 _upgradeProposalID) view returns(bytes32)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) TryPackGetType(upgradeProposalID *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedUpgrade.abi.Pack("getType", upgradeProposalID)
}

// UnpackGetType is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4036ab78.
//
// Solidity: function getType(uint256 _upgradeProposalID) view returns(bytes32)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackGetType(data []byte) ([32]byte, error) {
	out, err := rocketDAONodeTrustedUpgrade.abi.Unpack("getType", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackGetUpgradeABI is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xef905a4e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUpgradeABI(uint256 _upgradeProposalID) view returns(string)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackGetUpgradeABI(upgradeProposalID *big.Int) []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("getUpgradeABI", upgradeProposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUpgradeABI is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xef905a4e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUpgradeABI(uint256 _upgradeProposalID) view returns(string)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) TryPackGetUpgradeABI(upgradeProposalID *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedUpgrade.abi.Pack("getUpgradeABI", upgradeProposalID)
}

// UnpackGetUpgradeABI is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xef905a4e.
//
// Solidity: function getUpgradeABI(uint256 _upgradeProposalID) view returns(string)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackGetUpgradeABI(data []byte) (string, error) {
	out, err := rocketDAONodeTrustedUpgrade.abi.Unpack("getUpgradeABI", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackGetUpgradeAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x97d2b0cd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUpgradeAddress(uint256 _upgradeProposalID) view returns(address)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackGetUpgradeAddress(upgradeProposalID *big.Int) []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("getUpgradeAddress", upgradeProposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUpgradeAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x97d2b0cd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUpgradeAddress(uint256 _upgradeProposalID) view returns(address)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) TryPackGetUpgradeAddress(upgradeProposalID *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedUpgrade.abi.Pack("getUpgradeAddress", upgradeProposalID)
}

// UnpackGetUpgradeAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x97d2b0cd.
//
// Solidity: function getUpgradeAddress(uint256 _upgradeProposalID) view returns(address)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackGetUpgradeAddress(data []byte) (common.Address, error) {
	out, err := rocketDAONodeTrustedUpgrade.abi.Unpack("getUpgradeAddress", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetVetoed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9de1c862.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVetoed(uint256 _upgradeProposalID) view returns(bool)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackGetVetoed(upgradeProposalID *big.Int) []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("getVetoed", upgradeProposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVetoed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9de1c862.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVetoed(uint256 _upgradeProposalID) view returns(bool)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) TryPackGetVetoed(upgradeProposalID *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedUpgrade.abi.Pack("getVetoed", upgradeProposalID)
}

// UnpackGetVetoed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9de1c862.
//
// Solidity: function getVetoed(uint256 _upgradeProposalID) view returns(bool)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackGetVetoed(data []byte) (bool, error) {
	out, err := rocketDAONodeTrustedUpgrade.abi.Unpack("getVetoed", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackUpgrade is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xaccd7d45.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function upgrade(string typeArg, string _name, string _contractAbi, address _contractAddress) returns()
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackUpgrade(typeArg string, name string, contractAbi string, contractAddress common.Address) []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("upgrade", typeArg, name, contractAbi, contractAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUpgrade is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xaccd7d45.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function upgrade(string typeArg, string _name, string _contractAbi, address _contractAddress) returns()
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) TryPackUpgrade(typeArg string, name string, contractAbi string, contractAddress common.Address) ([]byte, error) {
	return rocketDAONodeTrustedUpgrade.abi.Pack("upgrade", typeArg, name, contractAbi, contractAddress)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackVersion() []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("version")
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
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) TryPackVersion() ([]byte, error) {
	return rocketDAONodeTrustedUpgrade.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAONodeTrustedUpgrade.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackVeto is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1d28dec7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function veto(uint256 _upgradeProposalID) returns()
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) PackVeto(upgradeProposalID *big.Int) []byte {
	enc, err := rocketDAONodeTrustedUpgrade.abi.Pack("veto", upgradeProposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVeto is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1d28dec7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function veto(uint256 _upgradeProposalID) returns()
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) TryPackVeto(upgradeProposalID *big.Int) ([]byte, error) {
	return rocketDAONodeTrustedUpgrade.abi.Pack("veto", upgradeProposalID)
}

// RocketDAONodeTrustedUpgradeABIAdded represents a ABIAdded event raised by the RocketDAONodeTrustedUpgrade contract.
type RocketDAONodeTrustedUpgradeABIAdded struct {
	Name [32]byte
	Time *big.Int
	Raw  *types.Log // Blockchain specific contextual infos
}

const RocketDAONodeTrustedUpgradeABIAddedEventName = "ABIAdded"

// ContractEventName returns the user-defined event name.
func (RocketDAONodeTrustedUpgradeABIAdded) ContractEventName() string {
	return RocketDAONodeTrustedUpgradeABIAddedEventName
}

// UnpackABIAddedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ABIAdded(bytes32 indexed name, uint256 time)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackABIAddedEvent(log *types.Log) (*RocketDAONodeTrustedUpgradeABIAdded, error) {
	event := "ABIAdded"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAONodeTrustedUpgrade.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAONodeTrustedUpgradeABIAdded)
	if len(log.Data) > 0 {
		if err := rocketDAONodeTrustedUpgrade.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAONodeTrustedUpgrade.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// RocketDAONodeTrustedUpgradeABIUpgraded represents a ABIUpgraded event raised by the RocketDAONodeTrustedUpgrade contract.
type RocketDAONodeTrustedUpgradeABIUpgraded struct {
	Name [32]byte
	Time *big.Int
	Raw  *types.Log // Blockchain specific contextual infos
}

const RocketDAONodeTrustedUpgradeABIUpgradedEventName = "ABIUpgraded"

// ContractEventName returns the user-defined event name.
func (RocketDAONodeTrustedUpgradeABIUpgraded) ContractEventName() string {
	return RocketDAONodeTrustedUpgradeABIUpgradedEventName
}

// UnpackABIUpgradedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ABIUpgraded(bytes32 indexed name, uint256 time)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackABIUpgradedEvent(log *types.Log) (*RocketDAONodeTrustedUpgradeABIUpgraded, error) {
	event := "ABIUpgraded"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAONodeTrustedUpgrade.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAONodeTrustedUpgradeABIUpgraded)
	if len(log.Data) > 0 {
		if err := rocketDAONodeTrustedUpgrade.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAONodeTrustedUpgrade.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// RocketDAONodeTrustedUpgradeContractAdded represents a ContractAdded event raised by the RocketDAONodeTrustedUpgrade contract.
type RocketDAONodeTrustedUpgradeContractAdded struct {
	Name       [32]byte
	NewAddress common.Address
	Time       *big.Int
	Raw        *types.Log // Blockchain specific contextual infos
}

const RocketDAONodeTrustedUpgradeContractAddedEventName = "ContractAdded"

// ContractEventName returns the user-defined event name.
func (RocketDAONodeTrustedUpgradeContractAdded) ContractEventName() string {
	return RocketDAONodeTrustedUpgradeContractAddedEventName
}

// UnpackContractAddedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ContractAdded(bytes32 indexed name, address indexed newAddress, uint256 time)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackContractAddedEvent(log *types.Log) (*RocketDAONodeTrustedUpgradeContractAdded, error) {
	event := "ContractAdded"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAONodeTrustedUpgrade.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAONodeTrustedUpgradeContractAdded)
	if len(log.Data) > 0 {
		if err := rocketDAONodeTrustedUpgrade.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAONodeTrustedUpgrade.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// RocketDAONodeTrustedUpgradeContractUpgraded represents a ContractUpgraded event raised by the RocketDAONodeTrustedUpgrade contract.
type RocketDAONodeTrustedUpgradeContractUpgraded struct {
	Name       [32]byte
	OldAddress common.Address
	NewAddress common.Address
	Time       *big.Int
	Raw        *types.Log // Blockchain specific contextual infos
}

const RocketDAONodeTrustedUpgradeContractUpgradedEventName = "ContractUpgraded"

// ContractEventName returns the user-defined event name.
func (RocketDAONodeTrustedUpgradeContractUpgraded) ContractEventName() string {
	return RocketDAONodeTrustedUpgradeContractUpgradedEventName
}

// UnpackContractUpgradedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ContractUpgraded(bytes32 indexed name, address indexed oldAddress, address indexed newAddress, uint256 time)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackContractUpgradedEvent(log *types.Log) (*RocketDAONodeTrustedUpgradeContractUpgraded, error) {
	event := "ContractUpgraded"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAONodeTrustedUpgrade.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAONodeTrustedUpgradeContractUpgraded)
	if len(log.Data) > 0 {
		if err := rocketDAONodeTrustedUpgrade.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAONodeTrustedUpgrade.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// RocketDAONodeTrustedUpgradeUpgradePending represents a UpgradePending event raised by the RocketDAONodeTrustedUpgrade contract.
type RocketDAONodeTrustedUpgradeUpgradePending struct {
	UpgradeProposalID *big.Int
	UpgradeType       [32]byte
	Name              [32]byte
	Time              *big.Int
	Raw               *types.Log // Blockchain specific contextual infos
}

const RocketDAONodeTrustedUpgradeUpgradePendingEventName = "UpgradePending"

// ContractEventName returns the user-defined event name.
func (RocketDAONodeTrustedUpgradeUpgradePending) ContractEventName() string {
	return RocketDAONodeTrustedUpgradeUpgradePendingEventName
}

// UnpackUpgradePendingEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event UpgradePending(uint256 upgradeProposalID, bytes32 indexed upgradeType, bytes32 indexed name, uint256 time)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackUpgradePendingEvent(log *types.Log) (*RocketDAONodeTrustedUpgradeUpgradePending, error) {
	event := "UpgradePending"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAONodeTrustedUpgrade.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAONodeTrustedUpgradeUpgradePending)
	if len(log.Data) > 0 {
		if err := rocketDAONodeTrustedUpgrade.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAONodeTrustedUpgrade.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// RocketDAONodeTrustedUpgradeUpgradeVetoed represents a UpgradeVetoed event raised by the RocketDAONodeTrustedUpgrade contract.
type RocketDAONodeTrustedUpgradeUpgradeVetoed struct {
	UpgradeProposalID *big.Int
	Time              *big.Int
	Raw               *types.Log // Blockchain specific contextual infos
}

const RocketDAONodeTrustedUpgradeUpgradeVetoedEventName = "UpgradeVetoed"

// ContractEventName returns the user-defined event name.
func (RocketDAONodeTrustedUpgradeUpgradeVetoed) ContractEventName() string {
	return RocketDAONodeTrustedUpgradeUpgradeVetoedEventName
}

// UnpackUpgradeVetoedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event UpgradeVetoed(uint256 upgradeProposalID, uint256 time)
func (rocketDAONodeTrustedUpgrade *RocketDAONodeTrustedUpgrade) UnpackUpgradeVetoedEvent(log *types.Log) (*RocketDAONodeTrustedUpgradeUpgradeVetoed, error) {
	event := "UpgradeVetoed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAONodeTrustedUpgrade.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAONodeTrustedUpgradeUpgradeVetoed)
	if len(log.Data) > 0 {
		if err := rocketDAONodeTrustedUpgrade.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAONodeTrustedUpgrade.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}
