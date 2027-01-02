// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package examplevalues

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

// ExampleValuesPoint is an auto generated low-level Go binding around an user-defined struct.
type ExampleValuesPoint struct {
	X uint32
	Y uint64
}

// ExampleValuesMetaData contains all meta data concerning the ExampleValues contract.
var ExampleValuesMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_left\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_right\",\"type\":\"uint256\"}],\"name\":\"add\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"addItem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"echoAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"echoFlag\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_value\",\"type\":\"bytes32\"}],\"name\":\"echoHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"echoNumber\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"_value\",\"type\":\"int256\"}],\"name\":\"echoSigned\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_value\",\"type\":\"uint32\"}],\"name\":\"echoSmall\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_value\",\"type\":\"string\"}],\"name\":\"echoText\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getData\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFlag\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getItemAt\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getItemCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNoData\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNumber\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPoint\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"x\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"y\",\"type\":\"uint64\"}],\"internalType\":\"structExampleValues.Point\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSender\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSigned\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSmall\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getStatus\",\"outputs\":[{\"internalType\":\"enumExampleValues.Status\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getText\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"typeArg\",\"type\":\"string\"}],\"name\":\"getType\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"pick\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"pick\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setNumber\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "ExampleValues",
}

// ExampleValues is an auto generated Go binding around an Ethereum contract.
type ExampleValues struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *ExampleValues) GetABI() abi.ABI {
	return c.abi
}

// NewExampleValues creates a new instance of ExampleValues.
func NewExampleValues() *ExampleValues {
	parsed, err := ExampleValuesMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ExampleValues{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ExampleValues) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackAdd is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x771602f7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function add(uint256 _left, uint256 _right) pure returns(uint256)
func (exampleValues *ExampleValues) PackAdd(left *big.Int, right *big.Int) []byte {
	enc, err := exampleValues.abi.Pack("add", left, right)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAdd is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x771602f7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function add(uint256 _left, uint256 _right) pure returns(uint256)
func (exampleValues *ExampleValues) TryPackAdd(left *big.Int, right *big.Int) ([]byte, error) {
	return exampleValues.abi.Pack("add", left, right)
}

// UnpackAdd is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x771602f7.
//
// Solidity: function add(uint256 _left, uint256 _right) pure returns(uint256)
func (exampleValues *ExampleValues) UnpackAdd(data []byte) (*big.Int, error) {
	out, err := exampleValues.abi.Unpack("add", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackAddItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2b907700.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function addItem() returns()
func (exampleValues *ExampleValues) PackAddItem() []byte {
	enc, err := exampleValues.abi.Pack("addItem")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAddItem is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2b907700.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function addItem() returns()
func (exampleValues *ExampleValues) TryPackAddItem() ([]byte, error) {
	return exampleValues.abi.Pack("addItem")
}

// PackEchoAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x82ac4d4f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function echoAddress(address _value) pure returns(address)
func (exampleValues *ExampleValues) PackEchoAddress(value common.Address) []byte {
	enc, err := exampleValues.abi.Pack("echoAddress", value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEchoAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x82ac4d4f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function echoAddress(address _value) pure returns(address)
func (exampleValues *ExampleValues) TryPackEchoAddress(value common.Address) ([]byte, error) {
	return exampleValues.abi.Pack("echoAddress", value)
}

// UnpackEchoAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x82ac4d4f.
//
// Solidity: function echoAddress(address _value) pure returns(address)
func (exampleValues *ExampleValues) UnpackEchoAddress(data []byte) (common.Address, error) {
	out, err := exampleValues.abi.Unpack("echoAddress", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackEchoFlag is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x44a378c0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function echoFlag(bool _value) pure returns(bool)
func (exampleValues *ExampleValues) PackEchoFlag(value bool) []byte {
	enc, err := exampleValues.abi.Pack("echoFlag", value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEchoFlag is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x44a378c0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function echoFlag(bool _value) pure returns(bool)
func (exampleValues *ExampleValues) TryPackEchoFlag(value bool) ([]byte, error) {
	return exampleValues.abi.Pack("echoFlag", value)
}

// UnpackEchoFlag is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x44a378c0.
//
// Solidity: function echoFlag(bool _value) pure returns(bool)
func (exampleValues *ExampleValues) UnpackEchoFlag(data []byte) (bool, error) {
	out, err := exampleValues.abi.Unpack("echoFlag", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackEchoHash is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5cf27373.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function echoHash(bytes32 _value) pure returns(bytes32)
func (exampleValues *ExampleValues) PackEchoHash(value [32]byte) []byte {
	enc, err := exampleValues.abi.Pack("echoHash", value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEchoHash is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5cf27373.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function echoHash(bytes32 _value) pure returns(bytes32)
func (exampleValues *ExampleValues) TryPackEchoHash(value [32]byte) ([]byte, error) {
	return exampleValues.abi.Pack("echoHash", value)
}

// UnpackEchoHash is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5cf27373.
//
// Solidity: function echoHash(bytes32 _value) pure returns(bytes32)
func (exampleValues *ExampleValues) UnpackEchoHash(data []byte) ([32]byte, error) {
	out, err := exampleValues.abi.Unpack("echoHash", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackEchoNumber is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc37cbf86.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function echoNumber(uint256 _value) pure returns(uint256)
func (exampleValues *ExampleValues) PackEchoNumber(value *big.Int) []byte {
	enc, err := exampleValues.abi.Pack("echoNumber", value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEchoNumber is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc37cbf86.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function echoNumber(uint256 _value) pure returns(uint256)
func (exampleValues *ExampleValues) TryPackEchoNumber(value *big.Int) ([]byte, error) {
	return exampleValues.abi.Pack("echoNumber", value)
}

// UnpackEchoNumber is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc37cbf86.
//
// Solidity: function echoNumber(uint256 _value) pure returns(uint256)
func (exampleValues *ExampleValues) UnpackEchoNumber(data []byte) (*big.Int, error) {
	out, err := exampleValues.abi.Unpack("echoNumber", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackEchoSigned is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb392160d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function echoSigned(int256 _value) pure returns(int256)
func (exampleValues *ExampleValues) PackEchoSigned(value *big.Int) []byte {
	enc, err := exampleValues.abi.Pack("echoSigned", value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEchoSigned is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb392160d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function echoSigned(int256 _value) pure returns(int256)
func (exampleValues *ExampleValues) TryPackEchoSigned(value *big.Int) ([]byte, error) {
	return exampleValues.abi.Pack("echoSigned", value)
}

// UnpackEchoSigned is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb392160d.
//
// Solidity: function echoSigned(int256 _value) pure returns(int256)
func (exampleValues *ExampleValues) UnpackEchoSigned(data []byte) (*big.Int, error) {
	out, err := exampleValues.abi.Unpack("echoSigned", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackEchoSmall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x576ee4d4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function echoSmall(uint32 _value) pure returns(uint32)
func (exampleValues *ExampleValues) PackEchoSmall(value uint32) []byte {
	enc, err := exampleValues.abi.Pack("echoSmall", value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEchoSmall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x576ee4d4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function echoSmall(uint32 _value) pure returns(uint32)
func (exampleValues *ExampleValues) TryPackEchoSmall(value uint32) ([]byte, error) {
	return exampleValues.abi.Pack("echoSmall", value)
}

// UnpackEchoSmall is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x576ee4d4.
//
// Solidity: function echoSmall(uint32 _value) pure returns(uint32)
func (exampleValues *ExampleValues) UnpackEchoSmall(data []byte) (uint32, error) {
	out, err := exampleValues.abi.Unpack("echoSmall", data)
	if err != nil {
		return *new(uint32), err
	}
	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)
	return out0, nil
}

// PackEchoText is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x376712b5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function echoText(string _value) pure returns(string)
func (exampleValues *ExampleValues) PackEchoText(value string) []byte {
	enc, err := exampleValues.abi.Pack("echoText", value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEchoText is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x376712b5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function echoText(string _value) pure returns(string)
func (exampleValues *ExampleValues) TryPackEchoText(value string) ([]byte, error) {
	return exampleValues.abi.Pack("echoText", value)
}

// UnpackEchoText is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x376712b5.
//
// Solidity: function echoText(string _value) pure returns(string)
func (exampleValues *ExampleValues) UnpackEchoText(data []byte) (string, error) {
	out, err := exampleValues.abi.Unpack("echoText", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackGetAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd321fe29.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getAmount() pure returns(uint256)
func (exampleValues *ExampleValues) PackGetAmount() []byte {
	enc, err := exampleValues.abi.Pack("getAmount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd321fe29.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getAmount() pure returns(uint256)
func (exampleValues *ExampleValues) TryPackGetAmount() ([]byte, error) {
	return exampleValues.abi.Pack("getAmount")
}

// UnpackGetAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd321fe29.
//
// Solidity: function getAmount() pure returns(uint256)
func (exampleValues *ExampleValues) UnpackGetAmount(data []byte) (*big.Int, error) {
	out, err := exampleValues.abi.Unpack("getAmount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetData is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3bc5de30.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getData() pure returns(bytes)
func (exampleValues *ExampleValues) PackGetData() []byte {
	enc, err := exampleValues.abi.Pack("getData")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetData is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3bc5de30.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getData() pure returns(bytes)
func (exampleValues *ExampleValues) TryPackGetData() ([]byte, error) {
	return exampleValues.abi.Pack("getData")
}

// UnpackGetData is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3bc5de30.
//
// Solidity: function getData() pure returns(bytes)
func (exampleValues *ExampleValues) UnpackGetData(data []byte) ([]byte, error) {
	out, err := exampleValues.abi.Unpack("getData", data)
	if err != nil {
		return *new([]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)
	return out0, nil
}

// PackGetFlag is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf9633930.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getFlag() pure returns(bool)
func (exampleValues *ExampleValues) PackGetFlag() []byte {
	enc, err := exampleValues.abi.Pack("getFlag")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetFlag is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf9633930.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getFlag() pure returns(bool)
func (exampleValues *ExampleValues) TryPackGetFlag() ([]byte, error) {
	return exampleValues.abi.Pack("getFlag")
}

// UnpackGetFlag is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf9633930.
//
// Solidity: function getFlag() pure returns(bool)
func (exampleValues *ExampleValues) UnpackGetFlag(data []byte) (bool, error) {
	out, err := exampleValues.abi.Unpack("getFlag", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetHash is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd13319c4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getHash() pure returns(bytes32)
func (exampleValues *ExampleValues) PackGetHash() []byte {
	enc, err := exampleValues.abi.Pack("getHash")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetHash is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd13319c4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getHash() pure returns(bytes32)
func (exampleValues *ExampleValues) TryPackGetHash() ([]byte, error) {
	return exampleValues.abi.Pack("getHash")
}

// UnpackGetHash is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd13319c4.
//
// Solidity: function getHash() pure returns(bytes32)
func (exampleValues *ExampleValues) UnpackGetHash(data []byte) ([32]byte, error) {
	out, err := exampleValues.abi.Unpack("getHash", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackGetItemAt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3cacdb9c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getItemAt(uint256 _index) view returns(address)
func (exampleValues *ExampleValues) PackGetItemAt(index *big.Int) []byte {
	enc, err := exampleValues.abi.Pack("getItemAt", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetItemAt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3cacdb9c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getItemAt(uint256 _index) view returns(address)
func (exampleValues *ExampleValues) TryPackGetItemAt(index *big.Int) ([]byte, error) {
	return exampleValues.abi.Pack("getItemAt", index)
}

// UnpackGetItemAt is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3cacdb9c.
//
// Solidity: function getItemAt(uint256 _index) view returns(address)
func (exampleValues *ExampleValues) UnpackGetItemAt(data []byte) (common.Address, error) {
	out, err := exampleValues.abi.Unpack("getItemAt", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetItemCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7749cf23.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getItemCount() view returns(uint256)
func (exampleValues *ExampleValues) PackGetItemCount() []byte {
	enc, err := exampleValues.abi.Pack("getItemCount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetItemCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7749cf23.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getItemCount() view returns(uint256)
func (exampleValues *ExampleValues) TryPackGetItemCount() ([]byte, error) {
	return exampleValues.abi.Pack("getItemCount")
}

// UnpackGetItemCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7749cf23.
//
// Solidity: function getItemCount() view returns(uint256)
func (exampleValues *ExampleValues) UnpackGetItemCount(data []byte) (*big.Int, error) {
	out, err := exampleValues.abi.Unpack("getItemCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNoData is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xac0250d3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNoData() pure returns(bytes)
func (exampleValues *ExampleValues) PackGetNoData() []byte {
	enc, err := exampleValues.abi.Pack("getNoData")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNoData is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xac0250d3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNoData() pure returns(bytes)
func (exampleValues *ExampleValues) TryPackGetNoData() ([]byte, error) {
	return exampleValues.abi.Pack("getNoData")
}

// UnpackGetNoData is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xac0250d3.
//
// Solidity: function getNoData() pure returns(bytes)
func (exampleValues *ExampleValues) UnpackGetNoData(data []byte) ([]byte, error) {
	out, err := exampleValues.abi.Unpack("getNoData", data)
	if err != nil {
		return *new([]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)
	return out0, nil
}

// PackGetNumber is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf2c9ecd8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNumber() view returns(uint256)
func (exampleValues *ExampleValues) PackGetNumber() []byte {
	enc, err := exampleValues.abi.Pack("getNumber")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNumber is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf2c9ecd8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNumber() view returns(uint256)
func (exampleValues *ExampleValues) TryPackGetNumber() ([]byte, error) {
	return exampleValues.abi.Pack("getNumber")
}

// UnpackGetNumber is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf2c9ecd8.
//
// Solidity: function getNumber() view returns(uint256)
func (exampleValues *ExampleValues) UnpackGetNumber(data []byte) (*big.Int, error) {
	out, err := exampleValues.abi.Unpack("getNumber", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPoint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5bea9faa.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPoint() pure returns((uint32,uint64))
func (exampleValues *ExampleValues) PackGetPoint() []byte {
	enc, err := exampleValues.abi.Pack("getPoint")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPoint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5bea9faa.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPoint() pure returns((uint32,uint64))
func (exampleValues *ExampleValues) TryPackGetPoint() ([]byte, error) {
	return exampleValues.abi.Pack("getPoint")
}

// UnpackGetPoint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5bea9faa.
//
// Solidity: function getPoint() pure returns((uint32,uint64))
func (exampleValues *ExampleValues) UnpackGetPoint(data []byte) (ExampleValuesPoint, error) {
	out, err := exampleValues.abi.Unpack("getPoint", data)
	if err != nil {
		return *new(ExampleValuesPoint), err
	}
	out0 := *abi.ConvertType(out[0], new(ExampleValuesPoint)).(*ExampleValuesPoint)
	return out0, nil
}

// PackGetSender is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e01eb5a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSender() view returns(address)
func (exampleValues *ExampleValues) PackGetSender() []byte {
	enc, err := exampleValues.abi.Pack("getSender")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSender is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e01eb5a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSender() view returns(address)
func (exampleValues *ExampleValues) TryPackGetSender() ([]byte, error) {
	return exampleValues.abi.Pack("getSender")
}

// UnpackGetSender is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5e01eb5a.
//
// Solidity: function getSender() view returns(address)
func (exampleValues *ExampleValues) UnpackGetSender(data []byte) (common.Address, error) {
	out, err := exampleValues.abi.Unpack("getSender", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetSigned is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x56be3570.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSigned() pure returns(int256)
func (exampleValues *ExampleValues) PackGetSigned() []byte {
	enc, err := exampleValues.abi.Pack("getSigned")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSigned is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x56be3570.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSigned() pure returns(int256)
func (exampleValues *ExampleValues) TryPackGetSigned() ([]byte, error) {
	return exampleValues.abi.Pack("getSigned")
}

// UnpackGetSigned is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x56be3570.
//
// Solidity: function getSigned() pure returns(int256)
func (exampleValues *ExampleValues) UnpackGetSigned(data []byte) (*big.Int, error) {
	out, err := exampleValues.abi.Unpack("getSigned", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetSmall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbe4bb943.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSmall() pure returns(uint32)
func (exampleValues *ExampleValues) PackGetSmall() []byte {
	enc, err := exampleValues.abi.Pack("getSmall")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSmall is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbe4bb943.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSmall() pure returns(uint32)
func (exampleValues *ExampleValues) TryPackGetSmall() ([]byte, error) {
	return exampleValues.abi.Pack("getSmall")
}

// UnpackGetSmall is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xbe4bb943.
//
// Solidity: function getSmall() pure returns(uint32)
func (exampleValues *ExampleValues) UnpackGetSmall(data []byte) (uint32, error) {
	out, err := exampleValues.abi.Unpack("getSmall", data)
	if err != nil {
		return *new(uint32), err
	}
	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)
	return out0, nil
}

// PackGetStatus is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e69d560.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getStatus() pure returns(uint8)
func (exampleValues *ExampleValues) PackGetStatus() []byte {
	enc, err := exampleValues.abi.Pack("getStatus")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetStatus is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e69d560.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getStatus() pure returns(uint8)
func (exampleValues *ExampleValues) TryPackGetStatus() ([]byte, error) {
	return exampleValues.abi.Pack("getStatus")
}

// UnpackGetStatus is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4e69d560.
//
// Solidity: function getStatus() pure returns(uint8)
func (exampleValues *ExampleValues) UnpackGetStatus(data []byte) (uint8, error) {
	out, err := exampleValues.abi.Unpack("getStatus", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackGetText is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe00fe2eb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getText() pure returns(string)
func (exampleValues *ExampleValues) PackGetText() []byte {
	enc, err := exampleValues.abi.Pack("getText")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetText is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe00fe2eb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getText() pure returns(string)
func (exampleValues *ExampleValues) TryPackGetText() ([]byte, error) {
	return exampleValues.abi.Pack("getText")
}

// UnpackGetText is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe00fe2eb.
//
// Solidity: function getText() pure returns(string)
func (exampleValues *ExampleValues) UnpackGetText(data []byte) (string, error) {
	out, err := exampleValues.abi.Unpack("getText", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackGetType is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x985ba97f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getType(string typeArg) pure returns(uint256)
func (exampleValues *ExampleValues) PackGetType(typeArg string) []byte {
	enc, err := exampleValues.abi.Pack("getType", typeArg)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetType is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x985ba97f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getType(string typeArg) pure returns(uint256)
func (exampleValues *ExampleValues) TryPackGetType(typeArg string) ([]byte, error) {
	return exampleValues.abi.Pack("getType", typeArg)
}

// UnpackGetType is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x985ba97f.
//
// Solidity: function getType(string typeArg) pure returns(uint256)
func (exampleValues *ExampleValues) UnpackGetType(data []byte) (*big.Int, error) {
	out, err := exampleValues.abi.Unpack("getType", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackPickNumber is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7701ea4a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function pick(uint256 ) pure returns(uint256)
func (exampleValues *ExampleValues) PackPickNumber(arg0 *big.Int) []byte {
	enc, err := exampleValues.abi.Pack("pick", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPickNumber is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7701ea4a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function pick(uint256 ) pure returns(uint256)
func (exampleValues *ExampleValues) TryPackPickNumber(arg0 *big.Int) ([]byte, error) {
	return exampleValues.abi.Pack("pick", arg0)
}

// UnpackPickNumber is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7701ea4a.
//
// Solidity: function pick(uint256 ) pure returns(uint256)
func (exampleValues *ExampleValues) UnpackPickNumber(data []byte) (*big.Int, error) {
	out, err := exampleValues.abi.Unpack("pick", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackPickAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa0eba259.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function pick(address ) pure returns(uint256)
func (exampleValues *ExampleValues) PackPickAddress(arg0 common.Address) []byte {
	enc, err := exampleValues.abi.Pack("pick0", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPickAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa0eba259.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function pick(address ) pure returns(uint256)
func (exampleValues *ExampleValues) TryPackPickAddress(arg0 common.Address) ([]byte, error) {
	return exampleValues.abi.Pack("pick0", arg0)
}

// UnpackPickAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa0eba259.
//
// Solidity: function pick(address ) pure returns(uint256)
func (exampleValues *ExampleValues) UnpackPickAddress(data []byte) (*big.Int, error) {
	out, err := exampleValues.abi.Unpack("pick0", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackSetNumber is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3fb5c1cb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setNumber(uint256 _value) returns()
func (exampleValues *ExampleValues) PackSetNumber(value *big.Int) []byte {
	enc, err := exampleValues.abi.Pack("setNumber", value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetNumber is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3fb5c1cb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setNumber(uint256 _value) returns()
func (exampleValues *ExampleValues) TryPackSetNumber(value *big.Int) ([]byte, error) {
	return exampleValues.abi.Pack("setNumber", value)
}
