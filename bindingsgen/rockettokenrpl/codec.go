// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rockettokenrpl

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

// RocketTokenRPLMetaData contains all meta data concerning the RocketTokenRPL contract.
var RocketTokenRPLMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_rocketTokenRPLFixedSupplyAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLFixedSupplyBurn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"inflationCalcTime\",\"type\":\"uint256\"}],\"name\":\"RPLInflationLog\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burnFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getInflationCalcTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getInflationIntervalRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getInflationIntervalStartTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getInflationIntervalTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getInflationIntervalsPassed\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getInflationRewardsContractAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"inflationCalculate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"inflationMintTokens\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"swapTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSwappedRPL\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketTokenRPL",
}

// RocketTokenRPL is an auto generated Go binding around an Ethereum contract.
type RocketTokenRPL struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketTokenRPL) GetABI() abi.ABI {
	return c.abi
}

// NewRocketTokenRPL creates a new instance of RocketTokenRPL.
func NewRocketTokenRPL() *RocketTokenRPL {
	parsed, err := RocketTokenRPLMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketTokenRPL{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketTokenRPL) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress, address _rocketTokenRPLFixedSupplyAddress) returns()
func (rocketTokenRPL *RocketTokenRPL) PackConstructor(_rocketStorageAddress common.Address, _rocketTokenRPLFixedSupplyAddress common.Address) []byte {
	enc, err := rocketTokenRPL.abi.Pack("", _rocketStorageAddress, _rocketTokenRPLFixedSupplyAddress)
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
func (rocketTokenRPL *RocketTokenRPL) PackAllowance(owner common.Address, spender common.Address) []byte {
	enc, err := rocketTokenRPL.abi.Pack("allowance", owner, spender)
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
func (rocketTokenRPL *RocketTokenRPL) TryPackAllowance(owner common.Address, spender common.Address) ([]byte, error) {
	return rocketTokenRPL.abi.Pack("allowance", owner, spender)
}

// UnpackAllowance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) UnpackAllowance(data []byte) (*big.Int, error) {
	out, err := rocketTokenRPL.abi.Unpack("allowance", data)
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
func (rocketTokenRPL *RocketTokenRPL) PackApprove(spender common.Address, amount *big.Int) []byte {
	enc, err := rocketTokenRPL.abi.Pack("approve", spender, amount)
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
func (rocketTokenRPL *RocketTokenRPL) TryPackApprove(spender common.Address, amount *big.Int) ([]byte, error) {
	return rocketTokenRPL.abi.Pack("approve", spender, amount)
}

// UnpackApprove is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (rocketTokenRPL *RocketTokenRPL) UnpackApprove(data []byte) (bool, error) {
	out, err := rocketTokenRPL.abi.Unpack("approve", data)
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
func (rocketTokenRPL *RocketTokenRPL) PackBalanceOf(account common.Address) []byte {
	enc, err := rocketTokenRPL.abi.Pack("balanceOf", account)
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
func (rocketTokenRPL *RocketTokenRPL) TryPackBalanceOf(account common.Address) ([]byte, error) {
	return rocketTokenRPL.abi.Pack("balanceOf", account)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := rocketTokenRPL.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackBurn is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x42966c68.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function burn(uint256 amount) returns()
func (rocketTokenRPL *RocketTokenRPL) PackBurn(amount *big.Int) []byte {
	enc, err := rocketTokenRPL.abi.Pack("burn", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBurn is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x42966c68.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function burn(uint256 amount) returns()
func (rocketTokenRPL *RocketTokenRPL) TryPackBurn(amount *big.Int) ([]byte, error) {
	return rocketTokenRPL.abi.Pack("burn", amount)
}

// PackBurnFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x79cc6790.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function burnFrom(address account, uint256 amount) returns()
func (rocketTokenRPL *RocketTokenRPL) PackBurnFrom(account common.Address, amount *big.Int) []byte {
	enc, err := rocketTokenRPL.abi.Pack("burnFrom", account, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBurnFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x79cc6790.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function burnFrom(address account, uint256 amount) returns()
func (rocketTokenRPL *RocketTokenRPL) TryPackBurnFrom(account common.Address, amount *big.Int) ([]byte, error) {
	return rocketTokenRPL.abi.Pack("burnFrom", account, amount)
}

// PackDecimals is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x313ce567.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function decimals() view returns(uint8)
func (rocketTokenRPL *RocketTokenRPL) PackDecimals() []byte {
	enc, err := rocketTokenRPL.abi.Pack("decimals")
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
func (rocketTokenRPL *RocketTokenRPL) TryPackDecimals() ([]byte, error) {
	return rocketTokenRPL.abi.Pack("decimals")
}

// UnpackDecimals is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (rocketTokenRPL *RocketTokenRPL) UnpackDecimals(data []byte) (uint8, error) {
	out, err := rocketTokenRPL.abi.Unpack("decimals", data)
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
func (rocketTokenRPL *RocketTokenRPL) PackDecreaseAllowance(spender common.Address, subtractedValue *big.Int) []byte {
	enc, err := rocketTokenRPL.abi.Pack("decreaseAllowance", spender, subtractedValue)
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
func (rocketTokenRPL *RocketTokenRPL) TryPackDecreaseAllowance(spender common.Address, subtractedValue *big.Int) ([]byte, error) {
	return rocketTokenRPL.abi.Pack("decreaseAllowance", spender, subtractedValue)
}

// UnpackDecreaseAllowance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (rocketTokenRPL *RocketTokenRPL) UnpackDecreaseAllowance(data []byte) (bool, error) {
	out, err := rocketTokenRPL.abi.Unpack("decreaseAllowance", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetInflationCalcTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7f79e64a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getInflationCalcTime() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) PackGetInflationCalcTime() []byte {
	enc, err := rocketTokenRPL.abi.Pack("getInflationCalcTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetInflationCalcTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7f79e64a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getInflationCalcTime() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) TryPackGetInflationCalcTime() ([]byte, error) {
	return rocketTokenRPL.abi.Pack("getInflationCalcTime")
}

// UnpackGetInflationCalcTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7f79e64a.
//
// Solidity: function getInflationCalcTime() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) UnpackGetInflationCalcTime(data []byte) (*big.Int, error) {
	out, err := rocketTokenRPL.abi.Unpack("getInflationCalcTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetInflationIntervalRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xee96d774.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getInflationIntervalRate() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) PackGetInflationIntervalRate() []byte {
	enc, err := rocketTokenRPL.abi.Pack("getInflationIntervalRate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetInflationIntervalRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xee96d774.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getInflationIntervalRate() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) TryPackGetInflationIntervalRate() ([]byte, error) {
	return rocketTokenRPL.abi.Pack("getInflationIntervalRate")
}

// UnpackGetInflationIntervalRate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xee96d774.
//
// Solidity: function getInflationIntervalRate() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) UnpackGetInflationIntervalRate(data []byte) (*big.Int, error) {
	out, err := rocketTokenRPL.abi.Unpack("getInflationIntervalRate", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetInflationIntervalStartTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0534f6db.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getInflationIntervalStartTime() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) PackGetInflationIntervalStartTime() []byte {
	enc, err := rocketTokenRPL.abi.Pack("getInflationIntervalStartTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetInflationIntervalStartTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0534f6db.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getInflationIntervalStartTime() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) TryPackGetInflationIntervalStartTime() ([]byte, error) {
	return rocketTokenRPL.abi.Pack("getInflationIntervalStartTime")
}

// UnpackGetInflationIntervalStartTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0534f6db.
//
// Solidity: function getInflationIntervalStartTime() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) UnpackGetInflationIntervalStartTime(data []byte) (*big.Int, error) {
	out, err := rocketTokenRPL.abi.Unpack("getInflationIntervalStartTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetInflationIntervalTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x63657510.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getInflationIntervalTime() pure returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) PackGetInflationIntervalTime() []byte {
	enc, err := rocketTokenRPL.abi.Pack("getInflationIntervalTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetInflationIntervalTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x63657510.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getInflationIntervalTime() pure returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) TryPackGetInflationIntervalTime() ([]byte, error) {
	return rocketTokenRPL.abi.Pack("getInflationIntervalTime")
}

// UnpackGetInflationIntervalTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x63657510.
//
// Solidity: function getInflationIntervalTime() pure returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) UnpackGetInflationIntervalTime(data []byte) (*big.Int, error) {
	out, err := rocketTokenRPL.abi.Unpack("getInflationIntervalTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetInflationIntervalsPassed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb933c49e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getInflationIntervalsPassed() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) PackGetInflationIntervalsPassed() []byte {
	enc, err := rocketTokenRPL.abi.Pack("getInflationIntervalsPassed")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetInflationIntervalsPassed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb933c49e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getInflationIntervalsPassed() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) TryPackGetInflationIntervalsPassed() ([]byte, error) {
	return rocketTokenRPL.abi.Pack("getInflationIntervalsPassed")
}

// UnpackGetInflationIntervalsPassed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb933c49e.
//
// Solidity: function getInflationIntervalsPassed() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) UnpackGetInflationIntervalsPassed(data []byte) (*big.Int, error) {
	out, err := rocketTokenRPL.abi.Unpack("getInflationIntervalsPassed", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetInflationRewardsContractAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc32c367a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getInflationRewardsContractAddress() view returns(address)
func (rocketTokenRPL *RocketTokenRPL) PackGetInflationRewardsContractAddress() []byte {
	enc, err := rocketTokenRPL.abi.Pack("getInflationRewardsContractAddress")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetInflationRewardsContractAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc32c367a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getInflationRewardsContractAddress() view returns(address)
func (rocketTokenRPL *RocketTokenRPL) TryPackGetInflationRewardsContractAddress() ([]byte, error) {
	return rocketTokenRPL.abi.Pack("getInflationRewardsContractAddress")
}

// UnpackGetInflationRewardsContractAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc32c367a.
//
// Solidity: function getInflationRewardsContractAddress() view returns(address)
func (rocketTokenRPL *RocketTokenRPL) UnpackGetInflationRewardsContractAddress(data []byte) (common.Address, error) {
	out, err := rocketTokenRPL.abi.Unpack("getInflationRewardsContractAddress", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackIncreaseAllowance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x39509351.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (rocketTokenRPL *RocketTokenRPL) PackIncreaseAllowance(spender common.Address, addedValue *big.Int) []byte {
	enc, err := rocketTokenRPL.abi.Pack("increaseAllowance", spender, addedValue)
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
func (rocketTokenRPL *RocketTokenRPL) TryPackIncreaseAllowance(spender common.Address, addedValue *big.Int) ([]byte, error) {
	return rocketTokenRPL.abi.Pack("increaseAllowance", spender, addedValue)
}

// UnpackIncreaseAllowance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (rocketTokenRPL *RocketTokenRPL) UnpackIncreaseAllowance(data []byte) (bool, error) {
	out, err := rocketTokenRPL.abi.Unpack("increaseAllowance", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackInflationCalculate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1a26006.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function inflationCalculate() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) PackInflationCalculate() []byte {
	enc, err := rocketTokenRPL.abi.Pack("inflationCalculate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackInflationCalculate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1a26006.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function inflationCalculate() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) TryPackInflationCalculate() ([]byte, error) {
	return rocketTokenRPL.abi.Pack("inflationCalculate")
}

// UnpackInflationCalculate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc1a26006.
//
// Solidity: function inflationCalculate() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) UnpackInflationCalculate(data []byte) (*big.Int, error) {
	out, err := rocketTokenRPL.abi.Unpack("inflationCalculate", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackInflationMintTokens is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x08824003.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function inflationMintTokens() returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) PackInflationMintTokens() []byte {
	enc, err := rocketTokenRPL.abi.Pack("inflationMintTokens")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackInflationMintTokens is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x08824003.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function inflationMintTokens() returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) TryPackInflationMintTokens() ([]byte, error) {
	return rocketTokenRPL.abi.Pack("inflationMintTokens")
}

// UnpackInflationMintTokens is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x08824003.
//
// Solidity: function inflationMintTokens() returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) UnpackInflationMintTokens(data []byte) (*big.Int, error) {
	out, err := rocketTokenRPL.abi.Unpack("inflationMintTokens", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x06fdde03.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function name() view returns(string)
func (rocketTokenRPL *RocketTokenRPL) PackName() []byte {
	enc, err := rocketTokenRPL.abi.Pack("name")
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
func (rocketTokenRPL *RocketTokenRPL) TryPackName() ([]byte, error) {
	return rocketTokenRPL.abi.Pack("name")
}

// UnpackName is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (rocketTokenRPL *RocketTokenRPL) UnpackName(data []byte) (string, error) {
	out, err := rocketTokenRPL.abi.Unpack("name", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackSwapTokens is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe784eaa.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function swapTokens(uint256 _amount) returns()
func (rocketTokenRPL *RocketTokenRPL) PackSwapTokens(amount *big.Int) []byte {
	enc, err := rocketTokenRPL.abi.Pack("swapTokens", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSwapTokens is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe784eaa.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function swapTokens(uint256 _amount) returns()
func (rocketTokenRPL *RocketTokenRPL) TryPackSwapTokens(amount *big.Int) ([]byte, error) {
	return rocketTokenRPL.abi.Pack("swapTokens", amount)
}

// PackSymbol is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x95d89b41.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function symbol() view returns(string)
func (rocketTokenRPL *RocketTokenRPL) PackSymbol() []byte {
	enc, err := rocketTokenRPL.abi.Pack("symbol")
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
func (rocketTokenRPL *RocketTokenRPL) TryPackSymbol() ([]byte, error) {
	return rocketTokenRPL.abi.Pack("symbol")
}

// UnpackSymbol is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (rocketTokenRPL *RocketTokenRPL) UnpackSymbol(data []byte) (string, error) {
	out, err := rocketTokenRPL.abi.Unpack("symbol", data)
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
func (rocketTokenRPL *RocketTokenRPL) PackTotalSupply() []byte {
	enc, err := rocketTokenRPL.abi.Pack("totalSupply")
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
func (rocketTokenRPL *RocketTokenRPL) TryPackTotalSupply() ([]byte, error) {
	return rocketTokenRPL.abi.Pack("totalSupply")
}

// UnpackTotalSupply is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) UnpackTotalSupply(data []byte) (*big.Int, error) {
	out, err := rocketTokenRPL.abi.Unpack("totalSupply", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackTotalSwappedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe1501499.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function totalSwappedRPL() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) PackTotalSwappedRPL() []byte {
	enc, err := rocketTokenRPL.abi.Pack("totalSwappedRPL")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTotalSwappedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe1501499.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function totalSwappedRPL() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) TryPackTotalSwappedRPL() ([]byte, error) {
	return rocketTokenRPL.abi.Pack("totalSwappedRPL")
}

// UnpackTotalSwappedRPL is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe1501499.
//
// Solidity: function totalSwappedRPL() view returns(uint256)
func (rocketTokenRPL *RocketTokenRPL) UnpackTotalSwappedRPL(data []byte) (*big.Int, error) {
	out, err := rocketTokenRPL.abi.Unpack("totalSwappedRPL", data)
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
func (rocketTokenRPL *RocketTokenRPL) PackTransfer(recipient common.Address, amount *big.Int) []byte {
	enc, err := rocketTokenRPL.abi.Pack("transfer", recipient, amount)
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
func (rocketTokenRPL *RocketTokenRPL) TryPackTransfer(recipient common.Address, amount *big.Int) ([]byte, error) {
	return rocketTokenRPL.abi.Pack("transfer", recipient, amount)
}

// UnpackTransfer is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (rocketTokenRPL *RocketTokenRPL) UnpackTransfer(data []byte) (bool, error) {
	out, err := rocketTokenRPL.abi.Unpack("transfer", data)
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
func (rocketTokenRPL *RocketTokenRPL) PackTransferFrom(sender common.Address, recipient common.Address, amount *big.Int) []byte {
	enc, err := rocketTokenRPL.abi.Pack("transferFrom", sender, recipient, amount)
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
func (rocketTokenRPL *RocketTokenRPL) TryPackTransferFrom(sender common.Address, recipient common.Address, amount *big.Int) ([]byte, error) {
	return rocketTokenRPL.abi.Pack("transferFrom", sender, recipient, amount)
}

// UnpackTransferFrom is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (rocketTokenRPL *RocketTokenRPL) UnpackTransferFrom(data []byte) (bool, error) {
	out, err := rocketTokenRPL.abi.Unpack("transferFrom", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketTokenRPL *RocketTokenRPL) PackVersion() []byte {
	enc, err := rocketTokenRPL.abi.Pack("version")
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
func (rocketTokenRPL *RocketTokenRPL) TryPackVersion() ([]byte, error) {
	return rocketTokenRPL.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketTokenRPL *RocketTokenRPL) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketTokenRPL.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketTokenRPLApproval represents a Approval event raised by the RocketTokenRPL contract.
type RocketTokenRPLApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     *types.Log // Blockchain specific contextual infos
}

const RocketTokenRPLApprovalEventName = "Approval"

// ContractEventName returns the user-defined event name.
func (RocketTokenRPLApproval) ContractEventName() string {
	return RocketTokenRPLApprovalEventName
}

// UnpackApprovalEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (rocketTokenRPL *RocketTokenRPL) UnpackApprovalEvent(log *types.Log) (*RocketTokenRPLApproval, error) {
	event := "Approval"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenRPL.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenRPLApproval)
	if len(log.Data) > 0 {
		if err := rocketTokenRPL.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenRPL.abi.Events[event].Inputs {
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

// RocketTokenRPLRPLFixedSupplyBurn represents a RPLFixedSupplyBurn event raised by the RocketTokenRPL contract.
type RocketTokenRPLRPLFixedSupplyBurn struct {
	From   common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketTokenRPLRPLFixedSupplyBurnEventName = "RPLFixedSupplyBurn"

// ContractEventName returns the user-defined event name.
func (RocketTokenRPLRPLFixedSupplyBurn) ContractEventName() string {
	return RocketTokenRPLRPLFixedSupplyBurnEventName
}

// UnpackRPLFixedSupplyBurnEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLFixedSupplyBurn(address indexed from, uint256 amount, uint256 time)
func (rocketTokenRPL *RocketTokenRPL) UnpackRPLFixedSupplyBurnEvent(log *types.Log) (*RocketTokenRPLRPLFixedSupplyBurn, error) {
	event := "RPLFixedSupplyBurn"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenRPL.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenRPLRPLFixedSupplyBurn)
	if len(log.Data) > 0 {
		if err := rocketTokenRPL.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenRPL.abi.Events[event].Inputs {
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

// RocketTokenRPLRPLInflationLog represents a RPLInflationLog event raised by the RocketTokenRPL contract.
type RocketTokenRPLRPLInflationLog struct {
	Sender            common.Address
	Value             *big.Int
	InflationCalcTime *big.Int
	Raw               *types.Log // Blockchain specific contextual infos
}

const RocketTokenRPLRPLInflationLogEventName = "RPLInflationLog"

// ContractEventName returns the user-defined event name.
func (RocketTokenRPLRPLInflationLog) ContractEventName() string {
	return RocketTokenRPLRPLInflationLogEventName
}

// UnpackRPLInflationLogEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLInflationLog(address sender, uint256 value, uint256 inflationCalcTime)
func (rocketTokenRPL *RocketTokenRPL) UnpackRPLInflationLogEvent(log *types.Log) (*RocketTokenRPLRPLInflationLog, error) {
	event := "RPLInflationLog"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenRPL.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenRPLRPLInflationLog)
	if len(log.Data) > 0 {
		if err := rocketTokenRPL.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenRPL.abi.Events[event].Inputs {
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

// RocketTokenRPLTransfer represents a Transfer event raised by the RocketTokenRPL contract.
type RocketTokenRPLTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   *types.Log // Blockchain specific contextual infos
}

const RocketTokenRPLTransferEventName = "Transfer"

// ContractEventName returns the user-defined event name.
func (RocketTokenRPLTransfer) ContractEventName() string {
	return RocketTokenRPLTransferEventName
}

// UnpackTransferEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (rocketTokenRPL *RocketTokenRPL) UnpackTransferEvent(log *types.Log) (*RocketTokenRPLTransfer, error) {
	event := "Transfer"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenRPL.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenRPLTransfer)
	if len(log.Data) > 0 {
		if err := rocketTokenRPL.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenRPL.abi.Events[event].Inputs {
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
