// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package addressqueuestorage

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

// AddressQueueStorageMetaData contains all meta data concerning the AddressQueueStorage contract.
var AddressQueueStorageMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"capacity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"}],\"name\":\"dequeueItem\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"enqueueItem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"getIndexOf\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getItem\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"}],\"name\":\"getLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_key\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"removeItem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "AddressQueueStorage",
}

// AddressQueueStorage is an auto generated Go binding around an Ethereum contract.
type AddressQueueStorage struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *AddressQueueStorage) GetABI() abi.ABI {
	return c.abi
}

// NewAddressQueueStorage creates a new instance of AddressQueueStorage.
func NewAddressQueueStorage() *AddressQueueStorage {
	parsed, err := AddressQueueStorageMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &AddressQueueStorage{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *AddressQueueStorage) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (addressQueueStorage *AddressQueueStorage) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := addressQueueStorage.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackCapacity is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5cfc1a51.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function capacity() view returns(uint256)
func (addressQueueStorage *AddressQueueStorage) PackCapacity() []byte {
	enc, err := addressQueueStorage.abi.Pack("capacity")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCapacity is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5cfc1a51.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function capacity() view returns(uint256)
func (addressQueueStorage *AddressQueueStorage) TryPackCapacity() ([]byte, error) {
	return addressQueueStorage.abi.Pack("capacity")
}

// UnpackCapacity is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5cfc1a51.
//
// Solidity: function capacity() view returns(uint256)
func (addressQueueStorage *AddressQueueStorage) UnpackCapacity(data []byte) (*big.Int, error) {
	out, err := addressQueueStorage.abi.Unpack("capacity", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackDequeueItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdc5be997.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function dequeueItem(bytes32 _key) returns(address)
func (addressQueueStorage *AddressQueueStorage) PackDequeueItem(key [32]byte) []byte {
	enc, err := addressQueueStorage.abi.Pack("dequeueItem", key)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDequeueItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdc5be997.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function dequeueItem(bytes32 _key) returns(address)
func (addressQueueStorage *AddressQueueStorage) TryPackDequeueItem(key [32]byte) ([]byte, error) {
	return addressQueueStorage.abi.Pack("dequeueItem", key)
}

// UnpackDequeueItem is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdc5be997.
//
// Solidity: function dequeueItem(bytes32 _key) returns(address)
func (addressQueueStorage *AddressQueueStorage) UnpackDequeueItem(data []byte) (common.Address, error) {
	out, err := addressQueueStorage.abi.Unpack("dequeueItem", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackEnqueueItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x80323a46.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function enqueueItem(bytes32 _key, address _value) returns()
func (addressQueueStorage *AddressQueueStorage) PackEnqueueItem(key [32]byte, value common.Address) []byte {
	enc, err := addressQueueStorage.abi.Pack("enqueueItem", key, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEnqueueItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x80323a46.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function enqueueItem(bytes32 _key, address _value) returns()
func (addressQueueStorage *AddressQueueStorage) TryPackEnqueueItem(key [32]byte, value common.Address) ([]byte, error) {
	return addressQueueStorage.abi.Pack("enqueueItem", key, value)
}

// PackGetIndexOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x68ee92c9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getIndexOf(bytes32 _key, address _value) view returns(int256)
func (addressQueueStorage *AddressQueueStorage) PackGetIndexOf(key [32]byte, value common.Address) []byte {
	enc, err := addressQueueStorage.abi.Pack("getIndexOf", key, value)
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
func (addressQueueStorage *AddressQueueStorage) TryPackGetIndexOf(key [32]byte, value common.Address) ([]byte, error) {
	return addressQueueStorage.abi.Pack("getIndexOf", key, value)
}

// UnpackGetIndexOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x68ee92c9.
//
// Solidity: function getIndexOf(bytes32 _key, address _value) view returns(int256)
func (addressQueueStorage *AddressQueueStorage) UnpackGetIndexOf(data []byte) (*big.Int, error) {
	out, err := addressQueueStorage.abi.Unpack("getIndexOf", data)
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
func (addressQueueStorage *AddressQueueStorage) PackGetItem(key [32]byte, index *big.Int) []byte {
	enc, err := addressQueueStorage.abi.Pack("getItem", key, index)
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
func (addressQueueStorage *AddressQueueStorage) TryPackGetItem(key [32]byte, index *big.Int) ([]byte, error) {
	return addressQueueStorage.abi.Pack("getItem", key, index)
}

// UnpackGetItem is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf3358a3a.
//
// Solidity: function getItem(bytes32 _key, uint256 _index) view returns(address)
func (addressQueueStorage *AddressQueueStorage) UnpackGetItem(data []byte) (common.Address, error) {
	out, err := addressQueueStorage.abi.Unpack("getItem", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfd82e9dd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLength(bytes32 _key) view returns(uint256)
func (addressQueueStorage *AddressQueueStorage) PackGetLength(key [32]byte) []byte {
	enc, err := addressQueueStorage.abi.Pack("getLength", key)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfd82e9dd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLength(bytes32 _key) view returns(uint256)
func (addressQueueStorage *AddressQueueStorage) TryPackGetLength(key [32]byte) ([]byte, error) {
	return addressQueueStorage.abi.Pack("getLength", key)
}

// UnpackGetLength is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfd82e9dd.
//
// Solidity: function getLength(bytes32 _key) view returns(uint256)
func (addressQueueStorage *AddressQueueStorage) UnpackGetLength(data []byte) (*big.Int, error) {
	out, err := addressQueueStorage.abi.Unpack("getLength", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackRemoveItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf79b36ad.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function removeItem(bytes32 _key, address _value) returns()
func (addressQueueStorage *AddressQueueStorage) PackRemoveItem(key [32]byte, value common.Address) []byte {
	enc, err := addressQueueStorage.abi.Pack("removeItem", key, value)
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
func (addressQueueStorage *AddressQueueStorage) TryPackRemoveItem(key [32]byte, value common.Address) ([]byte, error) {
	return addressQueueStorage.abi.Pack("removeItem", key, value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (addressQueueStorage *AddressQueueStorage) PackVersion() []byte {
	enc, err := addressQueueStorage.abi.Pack("version")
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
func (addressQueueStorage *AddressQueueStorage) TryPackVersion() ([]byte, error) {
	return addressQueueStorage.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (addressQueueStorage *AddressQueueStorage) UnpackVersion(data []byte) (uint8, error) {
	out, err := addressQueueStorage.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
