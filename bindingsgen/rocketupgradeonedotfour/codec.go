// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketupgradeonedotfour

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

// RocketUpgradeOneDotFourMetaData contains all meta data concerning the RocketUpgradeOneDotFour contract.
var RocketUpgradeOneDotFourMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"abisA\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"abisB\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"addressesA\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"addressesB\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"execute\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRocketStorageAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lockedA\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lockedB\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[17]\",\"name\":\"_addressesA\",\"type\":\"address[17]\"},{\"internalType\":\"string[17]\",\"name\":\"_abisA\",\"type\":\"string[17]\"}],\"name\":\"setA\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[18]\",\"name\":\"_addressesB\",\"type\":\"address[18]\"},{\"internalType\":\"string[18]\",\"name\":\"_abisB\",\"type\":\"string[18]\"}],\"name\":\"setB\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketUpgradeOneDotFour",
}

// RocketUpgradeOneDotFour is an auto generated Go binding around an Ethereum contract.
type RocketUpgradeOneDotFour struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketUpgradeOneDotFour) GetABI() abi.ABI {
	return c.abi
}

// NewRocketUpgradeOneDotFour creates a new instance of RocketUpgradeOneDotFour.
func NewRocketUpgradeOneDotFour() *RocketUpgradeOneDotFour {
	parsed, err := RocketUpgradeOneDotFourMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketUpgradeOneDotFour{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketUpgradeOneDotFour) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketUpgradeOneDotFour.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackAbisA is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3b5b2806.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function abisA(uint256 ) view returns(string)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) PackAbisA(arg0 *big.Int) []byte {
	enc, err := rocketUpgradeOneDotFour.abi.Pack("abisA", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAbisA is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3b5b2806.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function abisA(uint256 ) view returns(string)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) TryPackAbisA(arg0 *big.Int) ([]byte, error) {
	return rocketUpgradeOneDotFour.abi.Pack("abisA", arg0)
}

// UnpackAbisA is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3b5b2806.
//
// Solidity: function abisA(uint256 ) view returns(string)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) UnpackAbisA(data []byte) (string, error) {
	out, err := rocketUpgradeOneDotFour.abi.Unpack("abisA", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackAbisB is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9bf039b1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function abisB(uint256 ) view returns(string)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) PackAbisB(arg0 *big.Int) []byte {
	enc, err := rocketUpgradeOneDotFour.abi.Pack("abisB", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAbisB is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9bf039b1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function abisB(uint256 ) view returns(string)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) TryPackAbisB(arg0 *big.Int) ([]byte, error) {
	return rocketUpgradeOneDotFour.abi.Pack("abisB", arg0)
}

// UnpackAbisB is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9bf039b1.
//
// Solidity: function abisB(uint256 ) view returns(string)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) UnpackAbisB(data []byte) (string, error) {
	out, err := rocketUpgradeOneDotFour.abi.Unpack("abisB", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackAddressesA is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa839649c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function addressesA(uint256 ) view returns(address)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) PackAddressesA(arg0 *big.Int) []byte {
	enc, err := rocketUpgradeOneDotFour.abi.Pack("addressesA", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAddressesA is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa839649c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function addressesA(uint256 ) view returns(address)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) TryPackAddressesA(arg0 *big.Int) ([]byte, error) {
	return rocketUpgradeOneDotFour.abi.Pack("addressesA", arg0)
}

// UnpackAddressesA is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa839649c.
//
// Solidity: function addressesA(uint256 ) view returns(address)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) UnpackAddressesA(data []byte) (common.Address, error) {
	out, err := rocketUpgradeOneDotFour.abi.Unpack("addressesA", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackAddressesB is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x02486121.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function addressesB(uint256 ) view returns(address)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) PackAddressesB(arg0 *big.Int) []byte {
	enc, err := rocketUpgradeOneDotFour.abi.Pack("addressesB", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAddressesB is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x02486121.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function addressesB(uint256 ) view returns(address)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) TryPackAddressesB(arg0 *big.Int) ([]byte, error) {
	return rocketUpgradeOneDotFour.abi.Pack("addressesB", arg0)
}

// UnpackAddressesB is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x02486121.
//
// Solidity: function addressesB(uint256 ) view returns(address)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) UnpackAddressesB(data []byte) (common.Address, error) {
	out, err := rocketUpgradeOneDotFour.abi.Unpack("addressesB", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x61461954.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function execute() returns()
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) PackExecute() []byte {
	enc, err := rocketUpgradeOneDotFour.abi.Pack("execute")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x61461954.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function execute() returns()
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) TryPackExecute() ([]byte, error) {
	return rocketUpgradeOneDotFour.abi.Pack("execute")
}

// PackGetRocketStorageAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc8021724.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRocketStorageAddress() view returns(address)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) PackGetRocketStorageAddress() []byte {
	enc, err := rocketUpgradeOneDotFour.abi.Pack("getRocketStorageAddress")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRocketStorageAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc8021724.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRocketStorageAddress() view returns(address)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) TryPackGetRocketStorageAddress() ([]byte, error) {
	return rocketUpgradeOneDotFour.abi.Pack("getRocketStorageAddress")
}

// UnpackGetRocketStorageAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc8021724.
//
// Solidity: function getRocketStorageAddress() view returns(address)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) UnpackGetRocketStorageAddress(data []byte) (common.Address, error) {
	out, err := rocketUpgradeOneDotFour.abi.Unpack("getRocketStorageAddress", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackLockedA is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb42b6fdc.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function lockedA() view returns(bool)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) PackLockedA() []byte {
	enc, err := rocketUpgradeOneDotFour.abi.Pack("lockedA")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLockedA is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb42b6fdc.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function lockedA() view returns(bool)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) TryPackLockedA() ([]byte, error) {
	return rocketUpgradeOneDotFour.abi.Pack("lockedA")
}

// UnpackLockedA is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb42b6fdc.
//
// Solidity: function lockedA() view returns(bool)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) UnpackLockedA(data []byte) (bool, error) {
	out, err := rocketUpgradeOneDotFour.abi.Unpack("lockedA", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackLockedB is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1e3e2ecc.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function lockedB() view returns(bool)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) PackLockedB() []byte {
	enc, err := rocketUpgradeOneDotFour.abi.Pack("lockedB")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLockedB is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1e3e2ecc.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function lockedB() view returns(bool)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) TryPackLockedB() ([]byte, error) {
	return rocketUpgradeOneDotFour.abi.Pack("lockedB")
}

// UnpackLockedB is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1e3e2ecc.
//
// Solidity: function lockedB() view returns(bool)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) UnpackLockedB(data []byte) (bool, error) {
	out, err := rocketUpgradeOneDotFour.abi.Unpack("lockedB", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackSetA is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x51ab9f82.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setA(address[17] _addressesA, string[17] _abisA) returns()
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) PackSetA(addressesA [17]common.Address, abisA [17]string) []byte {
	enc, err := rocketUpgradeOneDotFour.abi.Pack("setA", addressesA, abisA)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetA is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x51ab9f82.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setA(address[17] _addressesA, string[17] _abisA) returns()
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) TryPackSetA(addressesA [17]common.Address, abisA [17]string) ([]byte, error) {
	return rocketUpgradeOneDotFour.abi.Pack("setA", addressesA, abisA)
}

// PackSetB is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3f8b3739.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setB(address[18] _addressesB, string[18] _abisB) returns()
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) PackSetB(addressesB [18]common.Address, abisB [18]string) []byte {
	enc, err := rocketUpgradeOneDotFour.abi.Pack("setB", addressesB, abisB)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetB is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3f8b3739.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setB(address[18] _addressesB, string[18] _abisB) returns()
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) TryPackSetB(addressesB [18]common.Address, abisB [18]string) ([]byte, error) {
	return rocketUpgradeOneDotFour.abi.Pack("setB", addressesB, abisB)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) PackVersion() []byte {
	enc, err := rocketUpgradeOneDotFour.abi.Pack("version")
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
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) TryPackVersion() ([]byte, error) {
	return rocketUpgradeOneDotFour.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketUpgradeOneDotFour *RocketUpgradeOneDotFour) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketUpgradeOneDotFour.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
