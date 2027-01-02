// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rockettokendummyrpl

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

// RocketTokenDummyRPLMetaData contains all meta data concerning the RocketTokenDummyRPL contract.
var RocketTokenDummyRPLMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_minter\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"MintToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"exponent\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRemainingTokens\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupplyCap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "RocketTokenDummyRPL",
}

// RocketTokenDummyRPL is an auto generated Go binding around an Ethereum contract.
type RocketTokenDummyRPL struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketTokenDummyRPL) GetABI() abi.ABI {
	return c.abi
}

// NewRocketTokenDummyRPL creates a new instance of RocketTokenDummyRPL.
func NewRocketTokenDummyRPL() *RocketTokenDummyRPL {
	parsed, err := RocketTokenDummyRPLMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketTokenDummyRPL{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketTokenDummyRPL) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackAllowance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdd62ed3e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackAllowance(owner common.Address, spender common.Address) []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("allowance", owner, spender)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAllowance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdd62ed3e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackAllowance(owner common.Address, spender common.Address) ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("allowance", owner, spender)
}

// UnpackAllowance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackAllowance(data []byte) (*big.Int, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("allowance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackApprove is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x095ea7b3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackApprove(spender common.Address, amount *big.Int) []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("approve", spender, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackApprove is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x095ea7b3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackApprove(spender common.Address, amount *big.Int) ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("approve", spender, amount)
}

// UnpackApprove is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackApprove(data []byte) (bool, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("approve", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackBalanceOf(account common.Address) []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("balanceOf", account)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackBalanceOf(account common.Address) ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("balanceOf", account)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackDecimals is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x313ce567.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function decimals() view returns(uint8)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackDecimals() []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("decimals")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDecimals is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x313ce567.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function decimals() view returns(uint8)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackDecimals() ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("decimals")
}

// UnpackDecimals is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackDecimals(data []byte) (uint8, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("decimals", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackDecreaseAllowance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa457c2d7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackDecreaseAllowance(spender common.Address, subtractedValue *big.Int) []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("decreaseAllowance", spender, subtractedValue)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDecreaseAllowance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa457c2d7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackDecreaseAllowance(spender common.Address, subtractedValue *big.Int) ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("decreaseAllowance", spender, subtractedValue)
}

// UnpackDecreaseAllowance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackDecreaseAllowance(data []byte) (bool, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("decreaseAllowance", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackExponent is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x52f6ee58.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function exponent() view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackExponent() []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("exponent")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExponent is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x52f6ee58.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function exponent() view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackExponent() ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("exponent")
}

// UnpackExponent is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x52f6ee58.
//
// Solidity: function exponent() view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackExponent(data []byte) (*big.Int, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("exponent", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRemainingTokens is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xaf35ae27.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRemainingTokens() view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackGetRemainingTokens() []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("getRemainingTokens")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRemainingTokens is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xaf35ae27.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRemainingTokens() view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackGetRemainingTokens() ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("getRemainingTokens")
}

// UnpackGetRemainingTokens is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xaf35ae27.
//
// Solidity: function getRemainingTokens() view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackGetRemainingTokens(data []byte) (*big.Int, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("getRemainingTokens", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackIncreaseAllowance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x39509351.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackIncreaseAllowance(spender common.Address, addedValue *big.Int) []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("increaseAllowance", spender, addedValue)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIncreaseAllowance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x39509351.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackIncreaseAllowance(spender common.Address, addedValue *big.Int) ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("increaseAllowance", spender, addedValue)
}

// UnpackIncreaseAllowance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackIncreaseAllowance(data []byte) (bool, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("increaseAllowance", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackMint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x40c10f19.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function mint(address _to, uint256 _amount) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackMint(to common.Address, amount *big.Int) []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("mint", to, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackMint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x40c10f19.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function mint(address _to, uint256 _amount) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackMint(to common.Address, amount *big.Int) ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("mint", to, amount)
}

// UnpackMint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x40c10f19.
//
// Solidity: function mint(address _to, uint256 _amount) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackMint(data []byte) (bool, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("mint", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x06fdde03.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function name() view returns(string)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackName() []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("name")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x06fdde03.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function name() view returns(string)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackName() ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("name")
}

// UnpackName is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackName(data []byte) (string, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("name", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function owner() view returns(address)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackOwner() []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("owner")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function owner() view returns(address)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackOwner() ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("owner")
}

// UnpackOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackOwner(data []byte) (common.Address, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("owner", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackRenounceOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x715018a6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function renounceOwnership() returns()
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackRenounceOwnership() []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("renounceOwnership")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRenounceOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x715018a6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function renounceOwnership() returns()
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackRenounceOwnership() ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("renounceOwnership")
}

// PackSymbol is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x95d89b41.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function symbol() view returns(string)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackSymbol() []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("symbol")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSymbol is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x95d89b41.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function symbol() view returns(string)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackSymbol() ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("symbol")
}

// UnpackSymbol is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackSymbol(data []byte) (string, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("symbol", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackTotalSupply is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x18160ddd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function totalSupply() view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackTotalSupply() []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("totalSupply")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTotalSupply is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x18160ddd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function totalSupply() view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackTotalSupply() ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("totalSupply")
}

// UnpackTotalSupply is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackTotalSupply(data []byte) (*big.Int, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("totalSupply", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackTotalSupplyCap is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbb102aea.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function totalSupplyCap() view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackTotalSupplyCap() []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("totalSupplyCap")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTotalSupplyCap is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbb102aea.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function totalSupplyCap() view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackTotalSupplyCap() ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("totalSupplyCap")
}

// UnpackTotalSupplyCap is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xbb102aea.
//
// Solidity: function totalSupplyCap() view returns(uint256)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackTotalSupplyCap(data []byte) (*big.Int, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("totalSupplyCap", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9059cbb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackTransfer(recipient common.Address, amount *big.Int) []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("transfer", recipient, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9059cbb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackTransfer(recipient common.Address, amount *big.Int) ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("transfer", recipient, amount)
}

// UnpackTransfer is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackTransfer(data []byte) (bool, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("transfer", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b872dd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackTransferFrom(sender common.Address, recipient common.Address, amount *big.Int) []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("transferFrom", sender, recipient, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b872dd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackTransferFrom(sender common.Address, recipient common.Address, amount *big.Int) ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("transferFrom", sender, recipient, amount)
}

// UnpackTransferFrom is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackTransferFrom(data []byte) (bool, error) {
	out, err := rocketTokenDummyRPL.abi.Unpack("transferFrom", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackTransferOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf2fde38b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (rocketTokenDummyRPL *RocketTokenDummyRPL) PackTransferOwnership(newOwner common.Address) []byte {
	enc, err := rocketTokenDummyRPL.abi.Pack("transferOwnership", newOwner)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransferOwnership is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf2fde38b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (rocketTokenDummyRPL *RocketTokenDummyRPL) TryPackTransferOwnership(newOwner common.Address) ([]byte, error) {
	return rocketTokenDummyRPL.abi.Pack("transferOwnership", newOwner)
}

// RocketTokenDummyRPLApproval represents a Approval event raised by the RocketTokenDummyRPL contract.
type RocketTokenDummyRPLApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     *types.Log // Blockchain specific contextual infos
}

const RocketTokenDummyRPLApprovalEventName = "Approval"

// ContractEventName returns the user-defined event name.
func (RocketTokenDummyRPLApproval) ContractEventName() string {
	return RocketTokenDummyRPLApprovalEventName
}

// UnpackApprovalEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackApprovalEvent(log *types.Log) (*RocketTokenDummyRPLApproval, error) {
	event := "Approval"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenDummyRPL.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenDummyRPLApproval)
	if len(log.Data) > 0 {
		if err := rocketTokenDummyRPL.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenDummyRPL.abi.Events[event].Inputs {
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

// RocketTokenDummyRPLMintToken represents a MintToken event raised by the RocketTokenDummyRPL contract.
type RocketTokenDummyRPLMintToken struct {
	Minter  common.Address
	Address common.Address
	Value   *big.Int
	Raw     *types.Log // Blockchain specific contextual infos
}

const RocketTokenDummyRPLMintTokenEventName = "MintToken"

// ContractEventName returns the user-defined event name.
func (RocketTokenDummyRPLMintToken) ContractEventName() string {
	return RocketTokenDummyRPLMintTokenEventName
}

// UnpackMintTokenEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MintToken(address _minter, address _address, uint256 _value)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackMintTokenEvent(log *types.Log) (*RocketTokenDummyRPLMintToken, error) {
	event := "MintToken"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenDummyRPL.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenDummyRPLMintToken)
	if len(log.Data) > 0 {
		if err := rocketTokenDummyRPL.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenDummyRPL.abi.Events[event].Inputs {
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

// RocketTokenDummyRPLOwnershipTransferred represents a OwnershipTransferred event raised by the RocketTokenDummyRPL contract.
type RocketTokenDummyRPLOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           *types.Log // Blockchain specific contextual infos
}

const RocketTokenDummyRPLOwnershipTransferredEventName = "OwnershipTransferred"

// ContractEventName returns the user-defined event name.
func (RocketTokenDummyRPLOwnershipTransferred) ContractEventName() string {
	return RocketTokenDummyRPLOwnershipTransferredEventName
}

// UnpackOwnershipTransferredEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackOwnershipTransferredEvent(log *types.Log) (*RocketTokenDummyRPLOwnershipTransferred, error) {
	event := "OwnershipTransferred"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenDummyRPL.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenDummyRPLOwnershipTransferred)
	if len(log.Data) > 0 {
		if err := rocketTokenDummyRPL.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenDummyRPL.abi.Events[event].Inputs {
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

// RocketTokenDummyRPLTransfer represents a Transfer event raised by the RocketTokenDummyRPL contract.
type RocketTokenDummyRPLTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   *types.Log // Blockchain specific contextual infos
}

const RocketTokenDummyRPLTransferEventName = "Transfer"

// ContractEventName returns the user-defined event name.
func (RocketTokenDummyRPLTransfer) ContractEventName() string {
	return RocketTokenDummyRPLTransferEventName
}

// UnpackTransferEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (rocketTokenDummyRPL *RocketTokenDummyRPL) UnpackTransferEvent(log *types.Log) (*RocketTokenDummyRPLTransfer, error) {
	event := "Transfer"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenDummyRPL.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenDummyRPLTransfer)
	if len(log.Data) > 0 {
		if err := rocketTokenDummyRPL.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenDummyRPL.abi.Events[event].Inputs {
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
