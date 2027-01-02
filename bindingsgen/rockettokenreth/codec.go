// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rockettokenreth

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

// RocketTokenRETHMetaData contains all meta data concerning the RocketTokenRETH contract.
var RocketTokenRETHMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"EtherDeposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"ethAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"TokensBurned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"ethAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"TokensMinted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_rethAmount\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"depositExcess\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"depositExcessCollateral\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCollateralRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_rethAmount\",\"type\":\"uint256\"}],\"name\":\"getEthValue\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getExchangeRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_ethAmount\",\"type\":\"uint256\"}],\"name\":\"getRethValue\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalCollateral\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_ethAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "RocketTokenRETH",
}

// RocketTokenRETH is an auto generated Go binding around an Ethereum contract.
type RocketTokenRETH struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketTokenRETH) GetABI() abi.ABI {
	return c.abi
}

// NewRocketTokenRETH creates a new instance of RocketTokenRETH.
func NewRocketTokenRETH() *RocketTokenRETH {
	parsed, err := RocketTokenRETHMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketTokenRETH{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketTokenRETH) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketTokenRETH *RocketTokenRETH) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketTokenRETH.abi.Pack("", _rocketStorageAddress)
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
func (rocketTokenRETH *RocketTokenRETH) PackAllowance(owner common.Address, spender common.Address) []byte {
	enc, err := rocketTokenRETH.abi.Pack("allowance", owner, spender)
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
func (rocketTokenRETH *RocketTokenRETH) TryPackAllowance(owner common.Address, spender common.Address) ([]byte, error) {
	return rocketTokenRETH.abi.Pack("allowance", owner, spender)
}

// UnpackAllowance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) UnpackAllowance(data []byte) (*big.Int, error) {
	out, err := rocketTokenRETH.abi.Unpack("allowance", data)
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
func (rocketTokenRETH *RocketTokenRETH) PackApprove(spender common.Address, amount *big.Int) []byte {
	enc, err := rocketTokenRETH.abi.Pack("approve", spender, amount)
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
func (rocketTokenRETH *RocketTokenRETH) TryPackApprove(spender common.Address, amount *big.Int) ([]byte, error) {
	return rocketTokenRETH.abi.Pack("approve", spender, amount)
}

// UnpackApprove is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (rocketTokenRETH *RocketTokenRETH) UnpackApprove(data []byte) (bool, error) {
	out, err := rocketTokenRETH.abi.Unpack("approve", data)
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
func (rocketTokenRETH *RocketTokenRETH) PackBalanceOf(account common.Address) []byte {
	enc, err := rocketTokenRETH.abi.Pack("balanceOf", account)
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
func (rocketTokenRETH *RocketTokenRETH) TryPackBalanceOf(account common.Address) ([]byte, error) {
	return rocketTokenRETH.abi.Pack("balanceOf", account)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := rocketTokenRETH.abi.Unpack("balanceOf", data)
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
// Solidity: function burn(uint256 _rethAmount) returns()
func (rocketTokenRETH *RocketTokenRETH) PackBurn(rethAmount *big.Int) []byte {
	enc, err := rocketTokenRETH.abi.Pack("burn", rethAmount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBurn is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x42966c68.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function burn(uint256 _rethAmount) returns()
func (rocketTokenRETH *RocketTokenRETH) TryPackBurn(rethAmount *big.Int) ([]byte, error) {
	return rocketTokenRETH.abi.Pack("burn", rethAmount)
}

// PackDecimals is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x313ce567.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function decimals() view returns(uint8)
func (rocketTokenRETH *RocketTokenRETH) PackDecimals() []byte {
	enc, err := rocketTokenRETH.abi.Pack("decimals")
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
func (rocketTokenRETH *RocketTokenRETH) TryPackDecimals() ([]byte, error) {
	return rocketTokenRETH.abi.Pack("decimals")
}

// UnpackDecimals is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (rocketTokenRETH *RocketTokenRETH) UnpackDecimals(data []byte) (uint8, error) {
	out, err := rocketTokenRETH.abi.Unpack("decimals", data)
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
func (rocketTokenRETH *RocketTokenRETH) PackDecreaseAllowance(spender common.Address, subtractedValue *big.Int) []byte {
	enc, err := rocketTokenRETH.abi.Pack("decreaseAllowance", spender, subtractedValue)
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
func (rocketTokenRETH *RocketTokenRETH) TryPackDecreaseAllowance(spender common.Address, subtractedValue *big.Int) ([]byte, error) {
	return rocketTokenRETH.abi.Pack("decreaseAllowance", spender, subtractedValue)
}

// UnpackDecreaseAllowance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (rocketTokenRETH *RocketTokenRETH) UnpackDecreaseAllowance(data []byte) (bool, error) {
	out, err := rocketTokenRETH.abi.Unpack("decreaseAllowance", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackDepositExcess is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6c985a88.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function depositExcess() payable returns()
func (rocketTokenRETH *RocketTokenRETH) PackDepositExcess() []byte {
	enc, err := rocketTokenRETH.abi.Pack("depositExcess")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDepositExcess is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6c985a88.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function depositExcess() payable returns()
func (rocketTokenRETH *RocketTokenRETH) TryPackDepositExcess() ([]byte, error) {
	return rocketTokenRETH.abi.Pack("depositExcess")
}

// PackDepositExcessCollateral is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x188e0dc6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function depositExcessCollateral() returns()
func (rocketTokenRETH *RocketTokenRETH) PackDepositExcessCollateral() []byte {
	enc, err := rocketTokenRETH.abi.Pack("depositExcessCollateral")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDepositExcessCollateral is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x188e0dc6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function depositExcessCollateral() returns()
func (rocketTokenRETH *RocketTokenRETH) TryPackDepositExcessCollateral() ([]byte, error) {
	return rocketTokenRETH.abi.Pack("depositExcessCollateral")
}

// PackGetCollateralRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x852185fc.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCollateralRate() view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) PackGetCollateralRate() []byte {
	enc, err := rocketTokenRETH.abi.Pack("getCollateralRate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetCollateralRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x852185fc.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getCollateralRate() view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) TryPackGetCollateralRate() ([]byte, error) {
	return rocketTokenRETH.abi.Pack("getCollateralRate")
}

// UnpackGetCollateralRate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x852185fc.
//
// Solidity: function getCollateralRate() view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) UnpackGetCollateralRate(data []byte) (*big.Int, error) {
	out, err := rocketTokenRETH.abi.Unpack("getCollateralRate", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetEthValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8b32fa23.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getEthValue(uint256 _rethAmount) view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) PackGetEthValue(rethAmount *big.Int) []byte {
	enc, err := rocketTokenRETH.abi.Pack("getEthValue", rethAmount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetEthValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8b32fa23.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getEthValue(uint256 _rethAmount) view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) TryPackGetEthValue(rethAmount *big.Int) ([]byte, error) {
	return rocketTokenRETH.abi.Pack("getEthValue", rethAmount)
}

// UnpackGetEthValue is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8b32fa23.
//
// Solidity: function getEthValue(uint256 _rethAmount) view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) UnpackGetEthValue(data []byte) (*big.Int, error) {
	out, err := rocketTokenRETH.abi.Unpack("getEthValue", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetExchangeRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe6aa216c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getExchangeRate() view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) PackGetExchangeRate() []byte {
	enc, err := rocketTokenRETH.abi.Pack("getExchangeRate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetExchangeRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe6aa216c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getExchangeRate() view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) TryPackGetExchangeRate() ([]byte, error) {
	return rocketTokenRETH.abi.Pack("getExchangeRate")
}

// UnpackGetExchangeRate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe6aa216c.
//
// Solidity: function getExchangeRate() view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) UnpackGetExchangeRate(data []byte) (*big.Int, error) {
	out, err := rocketTokenRETH.abi.Unpack("getExchangeRate", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRethValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4346f03e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRethValue(uint256 _ethAmount) view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) PackGetRethValue(ethAmount *big.Int) []byte {
	enc, err := rocketTokenRETH.abi.Pack("getRethValue", ethAmount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRethValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4346f03e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRethValue(uint256 _ethAmount) view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) TryPackGetRethValue(ethAmount *big.Int) ([]byte, error) {
	return rocketTokenRETH.abi.Pack("getRethValue", ethAmount)
}

// UnpackGetRethValue is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4346f03e.
//
// Solidity: function getRethValue(uint256 _ethAmount) view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) UnpackGetRethValue(data []byte) (*big.Int, error) {
	out, err := rocketTokenRETH.abi.Unpack("getRethValue", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetTotalCollateral is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd6eb5910.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTotalCollateral() view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) PackGetTotalCollateral() []byte {
	enc, err := rocketTokenRETH.abi.Pack("getTotalCollateral")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTotalCollateral is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd6eb5910.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTotalCollateral() view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) TryPackGetTotalCollateral() ([]byte, error) {
	return rocketTokenRETH.abi.Pack("getTotalCollateral")
}

// UnpackGetTotalCollateral is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd6eb5910.
//
// Solidity: function getTotalCollateral() view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) UnpackGetTotalCollateral(data []byte) (*big.Int, error) {
	out, err := rocketTokenRETH.abi.Unpack("getTotalCollateral", data)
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
func (rocketTokenRETH *RocketTokenRETH) PackIncreaseAllowance(spender common.Address, addedValue *big.Int) []byte {
	enc, err := rocketTokenRETH.abi.Pack("increaseAllowance", spender, addedValue)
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
func (rocketTokenRETH *RocketTokenRETH) TryPackIncreaseAllowance(spender common.Address, addedValue *big.Int) ([]byte, error) {
	return rocketTokenRETH.abi.Pack("increaseAllowance", spender, addedValue)
}

// UnpackIncreaseAllowance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (rocketTokenRETH *RocketTokenRETH) UnpackIncreaseAllowance(data []byte) (bool, error) {
	out, err := rocketTokenRETH.abi.Unpack("increaseAllowance", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackMint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x94bf804d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function mint(uint256 _ethAmount, address _to) returns()
func (rocketTokenRETH *RocketTokenRETH) PackMint(ethAmount *big.Int, to common.Address) []byte {
	enc, err := rocketTokenRETH.abi.Pack("mint", ethAmount, to)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackMint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x94bf804d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function mint(uint256 _ethAmount, address _to) returns()
func (rocketTokenRETH *RocketTokenRETH) TryPackMint(ethAmount *big.Int, to common.Address) ([]byte, error) {
	return rocketTokenRETH.abi.Pack("mint", ethAmount, to)
}

// PackName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x06fdde03.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function name() view returns(string)
func (rocketTokenRETH *RocketTokenRETH) PackName() []byte {
	enc, err := rocketTokenRETH.abi.Pack("name")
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
func (rocketTokenRETH *RocketTokenRETH) TryPackName() ([]byte, error) {
	return rocketTokenRETH.abi.Pack("name")
}

// UnpackName is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (rocketTokenRETH *RocketTokenRETH) UnpackName(data []byte) (string, error) {
	out, err := rocketTokenRETH.abi.Unpack("name", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackSymbol is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x95d89b41.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function symbol() view returns(string)
func (rocketTokenRETH *RocketTokenRETH) PackSymbol() []byte {
	enc, err := rocketTokenRETH.abi.Pack("symbol")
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
func (rocketTokenRETH *RocketTokenRETH) TryPackSymbol() ([]byte, error) {
	return rocketTokenRETH.abi.Pack("symbol")
}

// UnpackSymbol is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (rocketTokenRETH *RocketTokenRETH) UnpackSymbol(data []byte) (string, error) {
	out, err := rocketTokenRETH.abi.Unpack("symbol", data)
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
func (rocketTokenRETH *RocketTokenRETH) PackTotalSupply() []byte {
	enc, err := rocketTokenRETH.abi.Pack("totalSupply")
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
func (rocketTokenRETH *RocketTokenRETH) TryPackTotalSupply() ([]byte, error) {
	return rocketTokenRETH.abi.Pack("totalSupply")
}

// UnpackTotalSupply is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (rocketTokenRETH *RocketTokenRETH) UnpackTotalSupply(data []byte) (*big.Int, error) {
	out, err := rocketTokenRETH.abi.Unpack("totalSupply", data)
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
func (rocketTokenRETH *RocketTokenRETH) PackTransfer(recipient common.Address, amount *big.Int) []byte {
	enc, err := rocketTokenRETH.abi.Pack("transfer", recipient, amount)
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
func (rocketTokenRETH *RocketTokenRETH) TryPackTransfer(recipient common.Address, amount *big.Int) ([]byte, error) {
	return rocketTokenRETH.abi.Pack("transfer", recipient, amount)
}

// UnpackTransfer is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (rocketTokenRETH *RocketTokenRETH) UnpackTransfer(data []byte) (bool, error) {
	out, err := rocketTokenRETH.abi.Unpack("transfer", data)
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
func (rocketTokenRETH *RocketTokenRETH) PackTransferFrom(sender common.Address, recipient common.Address, amount *big.Int) []byte {
	enc, err := rocketTokenRETH.abi.Pack("transferFrom", sender, recipient, amount)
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
func (rocketTokenRETH *RocketTokenRETH) TryPackTransferFrom(sender common.Address, recipient common.Address, amount *big.Int) ([]byte, error) {
	return rocketTokenRETH.abi.Pack("transferFrom", sender, recipient, amount)
}

// UnpackTransferFrom is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (rocketTokenRETH *RocketTokenRETH) UnpackTransferFrom(data []byte) (bool, error) {
	out, err := rocketTokenRETH.abi.Unpack("transferFrom", data)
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
func (rocketTokenRETH *RocketTokenRETH) PackVersion() []byte {
	enc, err := rocketTokenRETH.abi.Pack("version")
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
func (rocketTokenRETH *RocketTokenRETH) TryPackVersion() ([]byte, error) {
	return rocketTokenRETH.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketTokenRETH *RocketTokenRETH) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketTokenRETH.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketTokenRETHApproval represents a Approval event raised by the RocketTokenRETH contract.
type RocketTokenRETHApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     *types.Log // Blockchain specific contextual infos
}

const RocketTokenRETHApprovalEventName = "Approval"

// ContractEventName returns the user-defined event name.
func (RocketTokenRETHApproval) ContractEventName() string {
	return RocketTokenRETHApprovalEventName
}

// UnpackApprovalEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (rocketTokenRETH *RocketTokenRETH) UnpackApprovalEvent(log *types.Log) (*RocketTokenRETHApproval, error) {
	event := "Approval"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenRETH.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenRETHApproval)
	if len(log.Data) > 0 {
		if err := rocketTokenRETH.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenRETH.abi.Events[event].Inputs {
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

// RocketTokenRETHEtherDeposited represents a EtherDeposited event raised by the RocketTokenRETH contract.
type RocketTokenRETHEtherDeposited struct {
	From   common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketTokenRETHEtherDepositedEventName = "EtherDeposited"

// ContractEventName returns the user-defined event name.
func (RocketTokenRETHEtherDeposited) ContractEventName() string {
	return RocketTokenRETHEtherDepositedEventName
}

// UnpackEtherDepositedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event EtherDeposited(address indexed from, uint256 amount, uint256 time)
func (rocketTokenRETH *RocketTokenRETH) UnpackEtherDepositedEvent(log *types.Log) (*RocketTokenRETHEtherDeposited, error) {
	event := "EtherDeposited"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenRETH.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenRETHEtherDeposited)
	if len(log.Data) > 0 {
		if err := rocketTokenRETH.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenRETH.abi.Events[event].Inputs {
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

// RocketTokenRETHTokensBurned represents a TokensBurned event raised by the RocketTokenRETH contract.
type RocketTokenRETHTokensBurned struct {
	From      common.Address
	Amount    *big.Int
	EthAmount *big.Int
	Time      *big.Int
	Raw       *types.Log // Blockchain specific contextual infos
}

const RocketTokenRETHTokensBurnedEventName = "TokensBurned"

// ContractEventName returns the user-defined event name.
func (RocketTokenRETHTokensBurned) ContractEventName() string {
	return RocketTokenRETHTokensBurnedEventName
}

// UnpackTokensBurnedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event TokensBurned(address indexed from, uint256 amount, uint256 ethAmount, uint256 time)
func (rocketTokenRETH *RocketTokenRETH) UnpackTokensBurnedEvent(log *types.Log) (*RocketTokenRETHTokensBurned, error) {
	event := "TokensBurned"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenRETH.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenRETHTokensBurned)
	if len(log.Data) > 0 {
		if err := rocketTokenRETH.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenRETH.abi.Events[event].Inputs {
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

// RocketTokenRETHTokensMinted represents a TokensMinted event raised by the RocketTokenRETH contract.
type RocketTokenRETHTokensMinted struct {
	To        common.Address
	Amount    *big.Int
	EthAmount *big.Int
	Time      *big.Int
	Raw       *types.Log // Blockchain specific contextual infos
}

const RocketTokenRETHTokensMintedEventName = "TokensMinted"

// ContractEventName returns the user-defined event name.
func (RocketTokenRETHTokensMinted) ContractEventName() string {
	return RocketTokenRETHTokensMintedEventName
}

// UnpackTokensMintedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event TokensMinted(address indexed to, uint256 amount, uint256 ethAmount, uint256 time)
func (rocketTokenRETH *RocketTokenRETH) UnpackTokensMintedEvent(log *types.Log) (*RocketTokenRETHTokensMinted, error) {
	event := "TokensMinted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenRETH.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenRETHTokensMinted)
	if len(log.Data) > 0 {
		if err := rocketTokenRETH.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenRETH.abi.Events[event].Inputs {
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

// RocketTokenRETHTransfer represents a Transfer event raised by the RocketTokenRETH contract.
type RocketTokenRETHTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   *types.Log // Blockchain specific contextual infos
}

const RocketTokenRETHTransferEventName = "Transfer"

// ContractEventName returns the user-defined event name.
func (RocketTokenRETHTransfer) ContractEventName() string {
	return RocketTokenRETHTransferEventName
}

// UnpackTransferEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (rocketTokenRETH *RocketTokenRETH) UnpackTransferEvent(log *types.Log) (*RocketTokenRETHTransfer, error) {
	event := "Transfer"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenRETH.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenRETHTransfer)
	if len(log.Data) > 0 {
		if err := rocketTokenRETH.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenRETH.abi.Events[event].Inputs {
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
