// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rockettokenrplfixedsupply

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

// RocketTokenRPLFixedSupplyMetaData contains all meta data concerning the RocketTokenRPLFixedSupply contract.
var RocketTokenRPLFixedSupplyMetaData = bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "RocketTokenRPLFixedSupply",
}

// RocketTokenRPLFixedSupply is an auto generated Go binding around an Ethereum contract.
type RocketTokenRPLFixedSupply struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketTokenRPLFixedSupply) GetABI() abi.ABI {
	return c.abi
}

// NewRocketTokenRPLFixedSupply creates a new instance of RocketTokenRPLFixedSupply.
func NewRocketTokenRPLFixedSupply() *RocketTokenRPLFixedSupply {
	parsed, err := RocketTokenRPLFixedSupplyMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketTokenRPLFixedSupply{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketTokenRPLFixedSupply) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackAllowance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdd62ed3e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) PackAllowance(owner common.Address, spender common.Address) []byte {
	enc, err := rocketTokenRPLFixedSupply.abi.Pack("allowance", owner, spender)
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
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) TryPackAllowance(owner common.Address, spender common.Address) ([]byte, error) {
	return rocketTokenRPLFixedSupply.abi.Pack("allowance", owner, spender)
}

// UnpackAllowance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) UnpackAllowance(data []byte) (*big.Int, error) {
	out, err := rocketTokenRPLFixedSupply.abi.Unpack("allowance", data)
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
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) PackApprove(spender common.Address, amount *big.Int) []byte {
	enc, err := rocketTokenRPLFixedSupply.abi.Pack("approve", spender, amount)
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
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) TryPackApprove(spender common.Address, amount *big.Int) ([]byte, error) {
	return rocketTokenRPLFixedSupply.abi.Pack("approve", spender, amount)
}

// UnpackApprove is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) UnpackApprove(data []byte) (bool, error) {
	out, err := rocketTokenRPLFixedSupply.abi.Unpack("approve", data)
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
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) PackBalanceOf(account common.Address) []byte {
	enc, err := rocketTokenRPLFixedSupply.abi.Pack("balanceOf", account)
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
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) TryPackBalanceOf(account common.Address) ([]byte, error) {
	return rocketTokenRPLFixedSupply.abi.Pack("balanceOf", account)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := rocketTokenRPLFixedSupply.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackTotalSupply is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x18160ddd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function totalSupply() view returns(uint256)
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) PackTotalSupply() []byte {
	enc, err := rocketTokenRPLFixedSupply.abi.Pack("totalSupply")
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
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) TryPackTotalSupply() ([]byte, error) {
	return rocketTokenRPLFixedSupply.abi.Pack("totalSupply")
}

// UnpackTotalSupply is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) UnpackTotalSupply(data []byte) (*big.Int, error) {
	out, err := rocketTokenRPLFixedSupply.abi.Unpack("totalSupply", data)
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
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) PackTransfer(recipient common.Address, amount *big.Int) []byte {
	enc, err := rocketTokenRPLFixedSupply.abi.Pack("transfer", recipient, amount)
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
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) TryPackTransfer(recipient common.Address, amount *big.Int) ([]byte, error) {
	return rocketTokenRPLFixedSupply.abi.Pack("transfer", recipient, amount)
}

// UnpackTransfer is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) UnpackTransfer(data []byte) (bool, error) {
	out, err := rocketTokenRPLFixedSupply.abi.Unpack("transfer", data)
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
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) PackTransferFrom(sender common.Address, recipient common.Address, amount *big.Int) []byte {
	enc, err := rocketTokenRPLFixedSupply.abi.Pack("transferFrom", sender, recipient, amount)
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
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) TryPackTransferFrom(sender common.Address, recipient common.Address, amount *big.Int) ([]byte, error) {
	return rocketTokenRPLFixedSupply.abi.Pack("transferFrom", sender, recipient, amount)
}

// UnpackTransferFrom is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) UnpackTransferFrom(data []byte) (bool, error) {
	out, err := rocketTokenRPLFixedSupply.abi.Unpack("transferFrom", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// RocketTokenRPLFixedSupplyApproval represents a Approval event raised by the RocketTokenRPLFixedSupply contract.
type RocketTokenRPLFixedSupplyApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     *types.Log // Blockchain specific contextual infos
}

const RocketTokenRPLFixedSupplyApprovalEventName = "Approval"

// ContractEventName returns the user-defined event name.
func (RocketTokenRPLFixedSupplyApproval) ContractEventName() string {
	return RocketTokenRPLFixedSupplyApprovalEventName
}

// UnpackApprovalEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) UnpackApprovalEvent(log *types.Log) (*RocketTokenRPLFixedSupplyApproval, error) {
	event := "Approval"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenRPLFixedSupply.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenRPLFixedSupplyApproval)
	if len(log.Data) > 0 {
		if err := rocketTokenRPLFixedSupply.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenRPLFixedSupply.abi.Events[event].Inputs {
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

// RocketTokenRPLFixedSupplyTransfer represents a Transfer event raised by the RocketTokenRPLFixedSupply contract.
type RocketTokenRPLFixedSupplyTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   *types.Log // Blockchain specific contextual infos
}

const RocketTokenRPLFixedSupplyTransferEventName = "Transfer"

// ContractEventName returns the user-defined event name.
func (RocketTokenRPLFixedSupplyTransfer) ContractEventName() string {
	return RocketTokenRPLFixedSupplyTransferEventName
}

// UnpackTransferEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (rocketTokenRPLFixedSupply *RocketTokenRPLFixedSupply) UnpackTransferEvent(log *types.Log) (*RocketTokenRPLFixedSupplyTransfer, error) {
	event := "Transfer"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketTokenRPLFixedSupply.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketTokenRPLFixedSupplyTransfer)
	if len(log.Data) > 0 {
		if err := rocketTokenRPLFixedSupply.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketTokenRPLFixedSupply.abi.Events[event].Inputs {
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
