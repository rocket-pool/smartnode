// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package linkedliststorage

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

// LinkedListStorageInterfaceDepositQueueKey is an auto generated low-level Go binding around an user-defined struct.
type LinkedListStorageInterfaceDepositQueueKey struct {
	Receiver    common.Address
	ValidatorId uint32
}

// LinkedListStorageInterfaceDepositQueueValue is an auto generated low-level Go binding around an user-defined struct.
type LinkedListStorageInterfaceDepositQueueValue struct {
	Receiver       common.Address
	ValidatorId    uint32
	SuppliedValue  uint32
	RequestedValue uint32
}

// LinkedListStorageMetaData contains all meta data concerning the LinkedListStorage contract.
var LinkedListStorageMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_namespace\",\"type\":\"bytes32\"}],\"name\":\"dequeueItem\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"suppliedValue\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"requestedValue\",\"type\":\"uint32\"}],\"internalType\":\"structLinkedListStorageInterface.DepositQueueValue\",\"name\":\"item\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_namespace\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"suppliedValue\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"requestedValue\",\"type\":\"uint32\"}],\"internalType\":\"structLinkedListStorageInterface.DepositQueueValue\",\"name\":\"_item\",\"type\":\"tuple\"}],\"name\":\"enqueueItem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_namespace\",\"type\":\"bytes32\"}],\"name\":\"getHeadIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_namespace\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"validatorId\",\"type\":\"uint32\"}],\"internalType\":\"structLinkedListStorageInterface.DepositQueueKey\",\"name\":\"_key\",\"type\":\"tuple\"}],\"name\":\"getIndexOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_namespace\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getItem\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"suppliedValue\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"requestedValue\",\"type\":\"uint32\"}],\"internalType\":\"structLinkedListStorageInterface.DepositQueueValue\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_namespace\",\"type\":\"bytes32\"}],\"name\":\"getLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_namespace\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"suppliedValue\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"requestedValue\",\"type\":\"uint32\"}],\"internalType\":\"structLinkedListStorageInterface.DepositQueueValue\",\"name\":\"_value\",\"type\":\"tuple\"}],\"name\":\"getNextItem\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"suppliedValue\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"requestedValue\",\"type\":\"uint32\"}],\"internalType\":\"structLinkedListStorageInterface.DepositQueueValue\",\"name\":\"nextItem\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_namespace\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"suppliedValue\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"requestedValue\",\"type\":\"uint32\"}],\"internalType\":\"structLinkedListStorageInterface.DepositQueueValue\",\"name\":\"_value\",\"type\":\"tuple\"}],\"name\":\"getPreviousItem\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"suppliedValue\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"requestedValue\",\"type\":\"uint32\"}],\"internalType\":\"structLinkedListStorageInterface.DepositQueueValue\",\"name\":\"previousItem\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_namespace\",\"type\":\"bytes32\"}],\"name\":\"peekItem\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"suppliedValue\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"requestedValue\",\"type\":\"uint32\"}],\"internalType\":\"structLinkedListStorageInterface.DepositQueueValue\",\"name\":\"item\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_namespace\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"validatorId\",\"type\":\"uint32\"}],\"internalType\":\"structLinkedListStorageInterface.DepositQueueKey\",\"name\":\"_key\",\"type\":\"tuple\"}],\"name\":\"removeItem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_namespace\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"_start\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_count\",\"type\":\"uint256\"}],\"name\":\"scan\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"suppliedValue\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"requestedValue\",\"type\":\"uint32\"}],\"internalType\":\"structLinkedListStorageInterface.DepositQueueValue[]\",\"name\":\"entries\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"nextIndex\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "LinkedListStorage",
}

// LinkedListStorage is an auto generated Go binding around an Ethereum contract.
type LinkedListStorage struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *LinkedListStorage) GetABI() abi.ABI {
	return c.abi
}

// NewLinkedListStorage creates a new instance of LinkedListStorage.
func NewLinkedListStorage() *LinkedListStorage {
	parsed, err := LinkedListStorageMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &LinkedListStorage{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *LinkedListStorage) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (linkedListStorage *LinkedListStorage) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := linkedListStorage.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackDequeueItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdc5be997.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function dequeueItem(bytes32 _namespace) returns((address,uint32,uint32,uint32) item)
func (linkedListStorage *LinkedListStorage) PackDequeueItem(namespace [32]byte) []byte {
	enc, err := linkedListStorage.abi.Pack("dequeueItem", namespace)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDequeueItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdc5be997.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function dequeueItem(bytes32 _namespace) returns((address,uint32,uint32,uint32) item)
func (linkedListStorage *LinkedListStorage) TryPackDequeueItem(namespace [32]byte) ([]byte, error) {
	return linkedListStorage.abi.Pack("dequeueItem", namespace)
}

// UnpackDequeueItem is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdc5be997.
//
// Solidity: function dequeueItem(bytes32 _namespace) returns((address,uint32,uint32,uint32) item)
func (linkedListStorage *LinkedListStorage) UnpackDequeueItem(data []byte) (LinkedListStorageInterfaceDepositQueueValue, error) {
	out, err := linkedListStorage.abi.Unpack("dequeueItem", data)
	if err != nil {
		return *new(LinkedListStorageInterfaceDepositQueueValue), err
	}
	out0 := *abi.ConvertType(out[0], new(LinkedListStorageInterfaceDepositQueueValue)).(*LinkedListStorageInterfaceDepositQueueValue)
	return out0, nil
}

// PackEnqueueItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xea58ecf5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function enqueueItem(bytes32 _namespace, (address,uint32,uint32,uint32) _item) returns()
func (linkedListStorage *LinkedListStorage) PackEnqueueItem(namespace [32]byte, item LinkedListStorageInterfaceDepositQueueValue) []byte {
	enc, err := linkedListStorage.abi.Pack("enqueueItem", namespace, item)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEnqueueItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xea58ecf5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function enqueueItem(bytes32 _namespace, (address,uint32,uint32,uint32) _item) returns()
func (linkedListStorage *LinkedListStorage) TryPackEnqueueItem(namespace [32]byte, item LinkedListStorageInterfaceDepositQueueValue) ([]byte, error) {
	return linkedListStorage.abi.Pack("enqueueItem", namespace, item)
}

// PackGetHeadIndex is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x45134808.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getHeadIndex(bytes32 _namespace) view returns(uint256)
func (linkedListStorage *LinkedListStorage) PackGetHeadIndex(namespace [32]byte) []byte {
	enc, err := linkedListStorage.abi.Pack("getHeadIndex", namespace)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetHeadIndex is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x45134808.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getHeadIndex(bytes32 _namespace) view returns(uint256)
func (linkedListStorage *LinkedListStorage) TryPackGetHeadIndex(namespace [32]byte) ([]byte, error) {
	return linkedListStorage.abi.Pack("getHeadIndex", namespace)
}

// UnpackGetHeadIndex is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x45134808.
//
// Solidity: function getHeadIndex(bytes32 _namespace) view returns(uint256)
func (linkedListStorage *LinkedListStorage) UnpackGetHeadIndex(data []byte) (*big.Int, error) {
	out, err := linkedListStorage.abi.Unpack("getHeadIndex", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetIndexOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xed8ef8fb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getIndexOf(bytes32 _namespace, (address,uint32) _key) view returns(uint256)
func (linkedListStorage *LinkedListStorage) PackGetIndexOf(namespace [32]byte, key LinkedListStorageInterfaceDepositQueueKey) []byte {
	enc, err := linkedListStorage.abi.Pack("getIndexOf", namespace, key)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetIndexOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xed8ef8fb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getIndexOf(bytes32 _namespace, (address,uint32) _key) view returns(uint256)
func (linkedListStorage *LinkedListStorage) TryPackGetIndexOf(namespace [32]byte, key LinkedListStorageInterfaceDepositQueueKey) ([]byte, error) {
	return linkedListStorage.abi.Pack("getIndexOf", namespace, key)
}

// UnpackGetIndexOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xed8ef8fb.
//
// Solidity: function getIndexOf(bytes32 _namespace, (address,uint32) _key) view returns(uint256)
func (linkedListStorage *LinkedListStorage) UnpackGetIndexOf(data []byte) (*big.Int, error) {
	out, err := linkedListStorage.abi.Unpack("getIndexOf", data)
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
// Solidity: function getItem(bytes32 _namespace, uint256 _index) view returns((address,uint32,uint32,uint32))
func (linkedListStorage *LinkedListStorage) PackGetItem(namespace [32]byte, index *big.Int) []byte {
	enc, err := linkedListStorage.abi.Pack("getItem", namespace, index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf3358a3a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getItem(bytes32 _namespace, uint256 _index) view returns((address,uint32,uint32,uint32))
func (linkedListStorage *LinkedListStorage) TryPackGetItem(namespace [32]byte, index *big.Int) ([]byte, error) {
	return linkedListStorage.abi.Pack("getItem", namespace, index)
}

// UnpackGetItem is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf3358a3a.
//
// Solidity: function getItem(bytes32 _namespace, uint256 _index) view returns((address,uint32,uint32,uint32))
func (linkedListStorage *LinkedListStorage) UnpackGetItem(data []byte) (LinkedListStorageInterfaceDepositQueueValue, error) {
	out, err := linkedListStorage.abi.Unpack("getItem", data)
	if err != nil {
		return *new(LinkedListStorageInterfaceDepositQueueValue), err
	}
	out0 := *abi.ConvertType(out[0], new(LinkedListStorageInterfaceDepositQueueValue)).(*LinkedListStorageInterfaceDepositQueueValue)
	return out0, nil
}

// PackGetLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfd82e9dd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLength(bytes32 _namespace) view returns(uint256)
func (linkedListStorage *LinkedListStorage) PackGetLength(namespace [32]byte) []byte {
	enc, err := linkedListStorage.abi.Pack("getLength", namespace)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfd82e9dd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLength(bytes32 _namespace) view returns(uint256)
func (linkedListStorage *LinkedListStorage) TryPackGetLength(namespace [32]byte) ([]byte, error) {
	return linkedListStorage.abi.Pack("getLength", namespace)
}

// UnpackGetLength is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfd82e9dd.
//
// Solidity: function getLength(bytes32 _namespace) view returns(uint256)
func (linkedListStorage *LinkedListStorage) UnpackGetLength(data []byte) (*big.Int, error) {
	out, err := linkedListStorage.abi.Unpack("getLength", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNextItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x46acb2f7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNextItem(bytes32 _namespace, (address,uint32,uint32,uint32) _value) view returns((address,uint32,uint32,uint32) nextItem)
func (linkedListStorage *LinkedListStorage) PackGetNextItem(namespace [32]byte, value LinkedListStorageInterfaceDepositQueueValue) []byte {
	enc, err := linkedListStorage.abi.Pack("getNextItem", namespace, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNextItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x46acb2f7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNextItem(bytes32 _namespace, (address,uint32,uint32,uint32) _value) view returns((address,uint32,uint32,uint32) nextItem)
func (linkedListStorage *LinkedListStorage) TryPackGetNextItem(namespace [32]byte, value LinkedListStorageInterfaceDepositQueueValue) ([]byte, error) {
	return linkedListStorage.abi.Pack("getNextItem", namespace, value)
}

// UnpackGetNextItem is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x46acb2f7.
//
// Solidity: function getNextItem(bytes32 _namespace, (address,uint32,uint32,uint32) _value) view returns((address,uint32,uint32,uint32) nextItem)
func (linkedListStorage *LinkedListStorage) UnpackGetNextItem(data []byte) (LinkedListStorageInterfaceDepositQueueValue, error) {
	out, err := linkedListStorage.abi.Unpack("getNextItem", data)
	if err != nil {
		return *new(LinkedListStorageInterfaceDepositQueueValue), err
	}
	out0 := *abi.ConvertType(out[0], new(LinkedListStorageInterfaceDepositQueueValue)).(*LinkedListStorageInterfaceDepositQueueValue)
	return out0, nil
}

// PackGetPreviousItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd0dccadd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPreviousItem(bytes32 _namespace, (address,uint32,uint32,uint32) _value) view returns((address,uint32,uint32,uint32) previousItem)
func (linkedListStorage *LinkedListStorage) PackGetPreviousItem(namespace [32]byte, value LinkedListStorageInterfaceDepositQueueValue) []byte {
	enc, err := linkedListStorage.abi.Pack("getPreviousItem", namespace, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPreviousItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd0dccadd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPreviousItem(bytes32 _namespace, (address,uint32,uint32,uint32) _value) view returns((address,uint32,uint32,uint32) previousItem)
func (linkedListStorage *LinkedListStorage) TryPackGetPreviousItem(namespace [32]byte, value LinkedListStorageInterfaceDepositQueueValue) ([]byte, error) {
	return linkedListStorage.abi.Pack("getPreviousItem", namespace, value)
}

// UnpackGetPreviousItem is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd0dccadd.
//
// Solidity: function getPreviousItem(bytes32 _namespace, (address,uint32,uint32,uint32) _value) view returns((address,uint32,uint32,uint32) previousItem)
func (linkedListStorage *LinkedListStorage) UnpackGetPreviousItem(data []byte) (LinkedListStorageInterfaceDepositQueueValue, error) {
	out, err := linkedListStorage.abi.Unpack("getPreviousItem", data)
	if err != nil {
		return *new(LinkedListStorageInterfaceDepositQueueValue), err
	}
	out0 := *abi.ConvertType(out[0], new(LinkedListStorageInterfaceDepositQueueValue)).(*LinkedListStorageInterfaceDepositQueueValue)
	return out0, nil
}

// PackPeekItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4fd8f054.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function peekItem(bytes32 _namespace) view returns((address,uint32,uint32,uint32) item)
func (linkedListStorage *LinkedListStorage) PackPeekItem(namespace [32]byte) []byte {
	enc, err := linkedListStorage.abi.Pack("peekItem", namespace)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPeekItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4fd8f054.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function peekItem(bytes32 _namespace) view returns((address,uint32,uint32,uint32) item)
func (linkedListStorage *LinkedListStorage) TryPackPeekItem(namespace [32]byte) ([]byte, error) {
	return linkedListStorage.abi.Pack("peekItem", namespace)
}

// UnpackPeekItem is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4fd8f054.
//
// Solidity: function peekItem(bytes32 _namespace) view returns((address,uint32,uint32,uint32) item)
func (linkedListStorage *LinkedListStorage) UnpackPeekItem(data []byte) (LinkedListStorageInterfaceDepositQueueValue, error) {
	out, err := linkedListStorage.abi.Unpack("peekItem", data)
	if err != nil {
		return *new(LinkedListStorageInterfaceDepositQueueValue), err
	}
	out0 := *abi.ConvertType(out[0], new(LinkedListStorageInterfaceDepositQueueValue)).(*LinkedListStorageInterfaceDepositQueueValue)
	return out0, nil
}

// PackRemoveItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x41b93d1b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function removeItem(bytes32 _namespace, (address,uint32) _key) returns()
func (linkedListStorage *LinkedListStorage) PackRemoveItem(namespace [32]byte, key LinkedListStorageInterfaceDepositQueueKey) []byte {
	enc, err := linkedListStorage.abi.Pack("removeItem", namespace, key)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRemoveItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x41b93d1b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function removeItem(bytes32 _namespace, (address,uint32) _key) returns()
func (linkedListStorage *LinkedListStorage) TryPackRemoveItem(namespace [32]byte, key LinkedListStorageInterfaceDepositQueueKey) ([]byte, error) {
	return linkedListStorage.abi.Pack("removeItem", namespace, key)
}

// PackScan is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x73670706.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function scan(bytes32 _namespace, uint256 _start, uint256 _count) view returns((address,uint32,uint32,uint32)[] entries, uint256 nextIndex)
func (linkedListStorage *LinkedListStorage) PackScan(namespace [32]byte, start *big.Int, count *big.Int) []byte {
	enc, err := linkedListStorage.abi.Pack("scan", namespace, start, count)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackScan is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x73670706.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function scan(bytes32 _namespace, uint256 _start, uint256 _count) view returns((address,uint32,uint32,uint32)[] entries, uint256 nextIndex)
func (linkedListStorage *LinkedListStorage) TryPackScan(namespace [32]byte, start *big.Int, count *big.Int) ([]byte, error) {
	return linkedListStorage.abi.Pack("scan", namespace, start, count)
}

// ScanOutput serves as a container for the return parameters of contract
// method Scan.
type ScanOutput struct {
	Entries   []LinkedListStorageInterfaceDepositQueueValue
	NextIndex *big.Int
}

// UnpackScan is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x73670706.
//
// Solidity: function scan(bytes32 _namespace, uint256 _start, uint256 _count) view returns((address,uint32,uint32,uint32)[] entries, uint256 nextIndex)
func (linkedListStorage *LinkedListStorage) UnpackScan(data []byte) (ScanOutput, error) {
	out, err := linkedListStorage.abi.Unpack("scan", data)
	outstruct := new(ScanOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Entries = *abi.ConvertType(out[0], new([]LinkedListStorageInterfaceDepositQueueValue)).(*[]LinkedListStorageInterfaceDepositQueueValue)
	outstruct.NextIndex = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (linkedListStorage *LinkedListStorage) PackVersion() []byte {
	enc, err := linkedListStorage.abi.Pack("version")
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
func (linkedListStorage *LinkedListStorage) TryPackVersion() ([]byte, error) {
	return linkedListStorage.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (linkedListStorage *LinkedListStorage) UnpackVersion(data []byte) (uint8, error) {
	out, err := linkedListStorage.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
