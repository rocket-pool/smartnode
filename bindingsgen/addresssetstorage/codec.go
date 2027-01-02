// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package addresssetstorage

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

// AddressSetStorageMetaData contains all meta data concerning the AddressSetStorage contract.
var AddressSetStorageMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"addItem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"}],\"name\":\"getCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"getIndexOf\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getItem\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"removeItem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "AddressSetStorage",
}

// AddressSetStorage is an auto generated Go binding around an Ethereum contract.
type AddressSetStorage struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *AddressSetStorage) GetABI() abi.ABI {
	return c.abi
}

// NewAddressSetStorage creates a new instance of AddressSetStorage.
func NewAddressSetStorage() *AddressSetStorage {
	parsed, err := AddressSetStorageMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &AddressSetStorage{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *AddressSetStorage) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (addressSetStorage *AddressSetStorage) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := addressSetStorage.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackAddItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x88927166.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function addItem(bytes32 _key, address _value) returns()
func (addressSetStorage *AddressSetStorage) PackAddItem(key [32]byte, value common.Address) []byte {
	enc, err := addressSetStorage.abi.Pack("addItem", key, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAddItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x88927166.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function addItem(bytes32 _key, address _value) returns()
func (addressSetStorage *AddressSetStorage) TryPackAddItem(key [32]byte, value common.Address) ([]byte, error) {
	return addressSetStorage.abi.Pack("addItem", key, value)
}

// PackGetCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc9d6fee9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCount(bytes32 _key) view returns(uint256)
func (addressSetStorage *AddressSetStorage) PackGetCount(key [32]byte) []byte {
	enc, err := addressSetStorage.abi.Pack("getCount", key)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc9d6fee9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getCount(bytes32 _key) view returns(uint256)
func (addressSetStorage *AddressSetStorage) TryPackGetCount(key [32]byte) ([]byte, error) {
	return addressSetStorage.abi.Pack("getCount", key)
}

// UnpackGetCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc9d6fee9.
//
// Solidity: function getCount(bytes32 _key) view returns(uint256)
func (addressSetStorage *AddressSetStorage) UnpackGetCount(data []byte) (*big.Int, error) {
	out, err := addressSetStorage.abi.Unpack("getCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetIndexOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x68ee92c9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getIndexOf(bytes32 _key, address _value) view returns(int256)
func (addressSetStorage *AddressSetStorage) PackGetIndexOf(key [32]byte, value common.Address) []byte {
	enc, err := addressSetStorage.abi.Pack("getIndexOf", key, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetIndexOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x68ee92c9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getIndexOf(bytes32 _key, address _value) view returns(int256)
func (addressSetStorage *AddressSetStorage) TryPackGetIndexOf(key [32]byte, value common.Address) ([]byte, error) {
	return addressSetStorage.abi.Pack("getIndexOf", key, value)
}

// UnpackGetIndexOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x68ee92c9.
//
// Solidity: function getIndexOf(bytes32 _key, address _value) view returns(int256)
func (addressSetStorage *AddressSetStorage) UnpackGetIndexOf(data []byte) (*big.Int, error) {
	out, err := addressSetStorage.abi.Unpack("getIndexOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf3358a3a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getItem(bytes32 _key, uint256 _index) view returns(address)
func (addressSetStorage *AddressSetStorage) PackGetItem(key [32]byte, index *big.Int) []byte {
	enc, err := addressSetStorage.abi.Pack("getItem", key, index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf3358a3a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getItem(bytes32 _key, uint256 _index) view returns(address)
func (addressSetStorage *AddressSetStorage) TryPackGetItem(key [32]byte, index *big.Int) ([]byte, error) {
	return addressSetStorage.abi.Pack("getItem", key, index)
}

// UnpackGetItem is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf3358a3a.
//
// Solidity: function getItem(bytes32 _key, uint256 _index) view returns(address)
func (addressSetStorage *AddressSetStorage) UnpackGetItem(data []byte) (common.Address, error) {
	out, err := addressSetStorage.abi.Unpack("getItem", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackRemoveItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf79b36ad.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function removeItem(bytes32 _key, address _value) returns()
func (addressSetStorage *AddressSetStorage) PackRemoveItem(key [32]byte, value common.Address) []byte {
	enc, err := addressSetStorage.abi.Pack("removeItem", key, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRemoveItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf79b36ad.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function removeItem(bytes32 _key, address _value) returns()
func (addressSetStorage *AddressSetStorage) TryPackRemoveItem(key [32]byte, value common.Address) ([]byte, error) {
	return addressSetStorage.abi.Pack("removeItem", key, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (addressSetStorage *AddressSetStorage) PackVersion() []byte {
	enc, err := addressSetStorage.abi.Pack("version")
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
func (addressSetStorage *AddressSetStorage) TryPackVersion() ([]byte, error) {
	return addressSetStorage.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (addressSetStorage *AddressSetStorage) UnpackVersion(data []byte) (uint8, error) {
	out, err := addressSetStorage.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
