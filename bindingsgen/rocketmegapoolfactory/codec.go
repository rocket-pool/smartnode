// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketmegapoolfactory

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

// RocketMegapoolFactoryMetaData contains all meta data concerning the RocketMegapoolFactory contract.
var RocketMegapoolFactoryMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"deployContract\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_delegateAddress\",\"type\":\"address\"}],\"name\":\"getDelegateExpiry\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getExpectedAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getMegapoolDeployed\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getOrDeployContract\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initialise\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newDelegateAddress\",\"type\":\"address\"}],\"name\":\"upgradeDelegate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketMegapoolFactory",
}

// RocketMegapoolFactory is an auto generated Go binding around an Ethereum contract.
type RocketMegapoolFactory struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketMegapoolFactory) GetABI() abi.ABI {
	return c.abi
}

// NewRocketMegapoolFactory creates a new instance of RocketMegapoolFactory.
func NewRocketMegapoolFactory() *RocketMegapoolFactory {
	parsed, err := RocketMegapoolFactoryMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketMegapoolFactory{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketMegapoolFactory) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketMegapoolFactory *RocketMegapoolFactory) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketMegapoolFactory.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackDeployContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa4898fd5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function deployContract(address _nodeAddress) returns(address)
func (rocketMegapoolFactory *RocketMegapoolFactory) PackDeployContract(nodeAddress common.Address) []byte {
	enc, err := rocketMegapoolFactory.abi.Pack("deployContract", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDeployContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa4898fd5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function deployContract(address _nodeAddress) returns(address)
func (rocketMegapoolFactory *RocketMegapoolFactory) TryPackDeployContract(nodeAddress common.Address) ([]byte, error) {
	return rocketMegapoolFactory.abi.Pack("deployContract", nodeAddress)
}

// UnpackDeployContract is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa4898fd5.
//
// Solidity: function deployContract(address _nodeAddress) returns(address)
func (rocketMegapoolFactory *RocketMegapoolFactory) UnpackDeployContract(data []byte) (common.Address, error) {
	out, err := rocketMegapoolFactory.abi.Unpack("deployContract", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetDelegateExpiry is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdbff30e7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDelegateExpiry(address _delegateAddress) view returns(uint256)
func (rocketMegapoolFactory *RocketMegapoolFactory) PackGetDelegateExpiry(delegateAddress common.Address) []byte {
	enc, err := rocketMegapoolFactory.abi.Pack("getDelegateExpiry", delegateAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetDelegateExpiry is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdbff30e7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getDelegateExpiry(address _delegateAddress) view returns(uint256)
func (rocketMegapoolFactory *RocketMegapoolFactory) TryPackGetDelegateExpiry(delegateAddress common.Address) ([]byte, error) {
	return rocketMegapoolFactory.abi.Pack("getDelegateExpiry", delegateAddress)
}

// UnpackGetDelegateExpiry is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdbff30e7.
//
// Solidity: function getDelegateExpiry(address _delegateAddress) view returns(uint256)
func (rocketMegapoolFactory *RocketMegapoolFactory) UnpackGetDelegateExpiry(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolFactory.abi.Unpack("getDelegateExpiry", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetExpectedAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x74db6b88.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getExpectedAddress(address _nodeAddress) view returns(address)
func (rocketMegapoolFactory *RocketMegapoolFactory) PackGetExpectedAddress(nodeAddress common.Address) []byte {
	enc, err := rocketMegapoolFactory.abi.Pack("getExpectedAddress", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetExpectedAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x74db6b88.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getExpectedAddress(address _nodeAddress) view returns(address)
func (rocketMegapoolFactory *RocketMegapoolFactory) TryPackGetExpectedAddress(nodeAddress common.Address) ([]byte, error) {
	return rocketMegapoolFactory.abi.Pack("getExpectedAddress", nodeAddress)
}

// UnpackGetExpectedAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x74db6b88.
//
// Solidity: function getExpectedAddress(address _nodeAddress) view returns(address)
func (rocketMegapoolFactory *RocketMegapoolFactory) UnpackGetExpectedAddress(data []byte) (common.Address, error) {
	out, err := rocketMegapoolFactory.abi.Unpack("getExpectedAddress", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetMegapoolDeployed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e1ccaf1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMegapoolDeployed(address _nodeAddress) view returns(bool)
func (rocketMegapoolFactory *RocketMegapoolFactory) PackGetMegapoolDeployed(nodeAddress common.Address) []byte {
	enc, err := rocketMegapoolFactory.abi.Pack("getMegapoolDeployed", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMegapoolDeployed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e1ccaf1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMegapoolDeployed(address _nodeAddress) view returns(bool)
func (rocketMegapoolFactory *RocketMegapoolFactory) TryPackGetMegapoolDeployed(nodeAddress common.Address) ([]byte, error) {
	return rocketMegapoolFactory.abi.Pack("getMegapoolDeployed", nodeAddress)
}

// UnpackGetMegapoolDeployed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4e1ccaf1.
//
// Solidity: function getMegapoolDeployed(address _nodeAddress) view returns(bool)
func (rocketMegapoolFactory *RocketMegapoolFactory) UnpackGetMegapoolDeployed(data []byte) (bool, error) {
	out, err := rocketMegapoolFactory.abi.Unpack("getMegapoolDeployed", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetOrDeployContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x959a26f2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getOrDeployContract(address _nodeAddress) returns(address)
func (rocketMegapoolFactory *RocketMegapoolFactory) PackGetOrDeployContract(nodeAddress common.Address) []byte {
	enc, err := rocketMegapoolFactory.abi.Pack("getOrDeployContract", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetOrDeployContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x959a26f2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getOrDeployContract(address _nodeAddress) returns(address)
func (rocketMegapoolFactory *RocketMegapoolFactory) TryPackGetOrDeployContract(nodeAddress common.Address) ([]byte, error) {
	return rocketMegapoolFactory.abi.Pack("getOrDeployContract", nodeAddress)
}

// UnpackGetOrDeployContract is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x959a26f2.
//
// Solidity: function getOrDeployContract(address _nodeAddress) returns(address)
func (rocketMegapoolFactory *RocketMegapoolFactory) UnpackGetOrDeployContract(data []byte) (common.Address, error) {
	out, err := rocketMegapoolFactory.abi.Unpack("getOrDeployContract", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackInitialise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x592e6f59.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function initialise() returns()
func (rocketMegapoolFactory *RocketMegapoolFactory) PackInitialise() []byte {
	enc, err := rocketMegapoolFactory.abi.Pack("initialise")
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
func (rocketMegapoolFactory *RocketMegapoolFactory) TryPackInitialise() ([]byte, error) {
	return rocketMegapoolFactory.abi.Pack("initialise")
}

// PackUpgradeDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2da4e75c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function upgradeDelegate(address _newDelegateAddress) returns()
func (rocketMegapoolFactory *RocketMegapoolFactory) PackUpgradeDelegate(newDelegateAddress common.Address) []byte {
	enc, err := rocketMegapoolFactory.abi.Pack("upgradeDelegate", newDelegateAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUpgradeDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2da4e75c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function upgradeDelegate(address _newDelegateAddress) returns()
func (rocketMegapoolFactory *RocketMegapoolFactory) TryPackUpgradeDelegate(newDelegateAddress common.Address) ([]byte, error) {
	return rocketMegapoolFactory.abi.Pack("upgradeDelegate", newDelegateAddress)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketMegapoolFactory *RocketMegapoolFactory) PackVersion() []byte {
	enc, err := rocketMegapoolFactory.abi.Pack("version")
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
func (rocketMegapoolFactory *RocketMegapoolFactory) TryPackVersion() ([]byte, error) {
	return rocketMegapoolFactory.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketMegapoolFactory *RocketMegapoolFactory) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketMegapoolFactory.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
