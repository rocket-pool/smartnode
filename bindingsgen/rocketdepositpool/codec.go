// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdepositpool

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

// RocketDepositPoolMetaData contains all meta data concerning the RocketDepositPool contract.
var RocketDepositPoolMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"CreditWithdrawn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"minipool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"DepositAssigned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"DepositReceived\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"DepositRecycled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ExcessWithdrawn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"FundsAssigned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"validatorId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"expressQueue\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"FundsRequested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"QueueExited\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"applyCredit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_max\",\"type\":\"uint256\"}],\"name\":\"assignDeposits\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"_expressQueue\",\"type\":\"bool\"}],\"name\":\"exitQueue\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_nodeAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_userAmount\",\"type\":\"uint256\"}],\"name\":\"fundsReturned\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getExcessBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getExpressQueueLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMaximumDepositAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMinipoolQueueLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeCreditBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getQueueIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getQueueTop\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"assignmentPossible\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"headMovedBlock\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getStandardQueueLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalQueueLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUserBalance\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_max\",\"type\":\"uint256\"}],\"name\":\"maybeAssignDeposits\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_bondAmount\",\"type\":\"uint256\"}],\"name\":\"nodeDeposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"receiveVaultWithdrawalETH\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"recycleDissolvedDeposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"recycleExcessCollateral\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"recycleLiquidatedStake\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"reduceBond\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_bondAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"_expressQueue\",\"type\":\"bool\"}],\"name\":\"requestFunds\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"withdrawCredit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"withdrawCreditFor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"withdrawExcessBalance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "RocketDepositPool",
}

// RocketDepositPool is an auto generated Go binding around an Ethereum contract.
type RocketDepositPool struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDepositPool) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDepositPool creates a new instance of RocketDepositPool.
func NewRocketDepositPool() *RocketDepositPool {
	parsed, err := RocketDepositPoolMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDepositPool{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDepositPool) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDepositPool *RocketDepositPool) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDepositPool.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackApplyCredit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x60be2e1c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function applyCredit(address _nodeAddress, uint256 _amount) returns()
func (rocketDepositPool *RocketDepositPool) PackApplyCredit(nodeAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketDepositPool.abi.Pack("applyCredit", nodeAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackApplyCredit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x60be2e1c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function applyCredit(address _nodeAddress, uint256 _amount) returns()
func (rocketDepositPool *RocketDepositPool) TryPackApplyCredit(nodeAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketDepositPool.abi.Pack("applyCredit", nodeAddress, amount)
}

// PackAssignDeposits is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1666f5e2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function assignDeposits(uint256 _max) returns()
func (rocketDepositPool *RocketDepositPool) PackAssignDeposits(max *big.Int) []byte {
	enc, err := rocketDepositPool.abi.Pack("assignDeposits", max)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAssignDeposits is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1666f5e2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function assignDeposits(uint256 _max) returns()
func (rocketDepositPool *RocketDepositPool) TryPackAssignDeposits(max *big.Int) ([]byte, error) {
	return rocketDepositPool.abi.Pack("assignDeposits", max)
}

// PackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd0e30db0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function deposit() payable returns()
func (rocketDepositPool *RocketDepositPool) PackDeposit() []byte {
	enc, err := rocketDepositPool.abi.Pack("deposit")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd0e30db0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function deposit() payable returns()
func (rocketDepositPool *RocketDepositPool) TryPackDeposit() ([]byte, error) {
	return rocketDepositPool.abi.Pack("deposit")
}

// PackExitQueue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7d9d6074.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function exitQueue(address _nodeAddress, uint32 _validatorId, bool _expressQueue) returns()
func (rocketDepositPool *RocketDepositPool) PackExitQueue(nodeAddress common.Address, validatorId uint32, expressQueue bool) []byte {
	enc, err := rocketDepositPool.abi.Pack("exitQueue", nodeAddress, validatorId, expressQueue)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExitQueue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7d9d6074.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function exitQueue(address _nodeAddress, uint32 _validatorId, bool _expressQueue) returns()
func (rocketDepositPool *RocketDepositPool) TryPackExitQueue(nodeAddress common.Address, validatorId uint32, expressQueue bool) ([]byte, error) {
	return rocketDepositPool.abi.Pack("exitQueue", nodeAddress, validatorId, expressQueue)
}

// PackFundsReturned is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9a94822.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function fundsReturned(address _nodeAddress, uint256 _nodeAmount, uint256 _userAmount) returns()
func (rocketDepositPool *RocketDepositPool) PackFundsReturned(nodeAddress common.Address, nodeAmount *big.Int, userAmount *big.Int) []byte {
	enc, err := rocketDepositPool.abi.Pack("fundsReturned", nodeAddress, nodeAmount, userAmount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFundsReturned is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9a94822.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function fundsReturned(address _nodeAddress, uint256 _nodeAmount, uint256 _userAmount) returns()
func (rocketDepositPool *RocketDepositPool) TryPackFundsReturned(nodeAddress common.Address, nodeAmount *big.Int, userAmount *big.Int) ([]byte, error) {
	return rocketDepositPool.abi.Pack("fundsReturned", nodeAddress, nodeAmount, userAmount)
}

// PackGetBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x12065fe0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getBalance() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) PackGetBalance() []byte {
	enc, err := rocketDepositPool.abi.Pack("getBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x12065fe0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getBalance() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) TryPackGetBalance() ([]byte, error) {
	return rocketDepositPool.abi.Pack("getBalance")
}

// UnpackGetBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x12065fe0.
//
// Solidity: function getBalance() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) UnpackGetBalance(data []byte) (*big.Int, error) {
	out, err := rocketDepositPool.abi.Unpack("getBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetExcessBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x888b042f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getExcessBalance() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) PackGetExcessBalance() []byte {
	enc, err := rocketDepositPool.abi.Pack("getExcessBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetExcessBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x888b042f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getExcessBalance() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) TryPackGetExcessBalance() ([]byte, error) {
	return rocketDepositPool.abi.Pack("getExcessBalance")
}

// UnpackGetExcessBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x888b042f.
//
// Solidity: function getExcessBalance() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) UnpackGetExcessBalance(data []byte) (*big.Int, error) {
	out, err := rocketDepositPool.abi.Unpack("getExcessBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetExpressQueueLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3350677b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getExpressQueueLength() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) PackGetExpressQueueLength() []byte {
	enc, err := rocketDepositPool.abi.Pack("getExpressQueueLength")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetExpressQueueLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3350677b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getExpressQueueLength() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) TryPackGetExpressQueueLength() ([]byte, error) {
	return rocketDepositPool.abi.Pack("getExpressQueueLength")
}

// UnpackGetExpressQueueLength is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3350677b.
//
// Solidity: function getExpressQueueLength() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) UnpackGetExpressQueueLength(data []byte) (*big.Int, error) {
	out, err := rocketDepositPool.abi.Unpack("getExpressQueueLength", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMaximumDepositAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1eddb626.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMaximumDepositAmount() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) PackGetMaximumDepositAmount() []byte {
	enc, err := rocketDepositPool.abi.Pack("getMaximumDepositAmount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMaximumDepositAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1eddb626.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMaximumDepositAmount() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) TryPackGetMaximumDepositAmount() ([]byte, error) {
	return rocketDepositPool.abi.Pack("getMaximumDepositAmount")
}

// UnpackGetMaximumDepositAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1eddb626.
//
// Solidity: function getMaximumDepositAmount() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) UnpackGetMaximumDepositAmount(data []byte) (*big.Int, error) {
	out, err := rocketDepositPool.abi.Unpack("getMaximumDepositAmount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMinipoolQueueLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x27afc6f5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMinipoolQueueLength() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) PackGetMinipoolQueueLength() []byte {
	enc, err := rocketDepositPool.abi.Pack("getMinipoolQueueLength")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMinipoolQueueLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x27afc6f5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMinipoolQueueLength() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) TryPackGetMinipoolQueueLength() ([]byte, error) {
	return rocketDepositPool.abi.Pack("getMinipoolQueueLength")
}

// UnpackGetMinipoolQueueLength is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x27afc6f5.
//
// Solidity: function getMinipoolQueueLength() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) UnpackGetMinipoolQueueLength(data []byte) (*big.Int, error) {
	out, err := rocketDepositPool.abi.Unpack("getMinipoolQueueLength", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1e35fed8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeBalance() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) PackGetNodeBalance() []byte {
	enc, err := rocketDepositPool.abi.Pack("getNodeBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1e35fed8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeBalance() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) TryPackGetNodeBalance() ([]byte, error) {
	return rocketDepositPool.abi.Pack("getNodeBalance")
}

// UnpackGetNodeBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1e35fed8.
//
// Solidity: function getNodeBalance() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) UnpackGetNodeBalance(data []byte) (*big.Int, error) {
	out, err := rocketDepositPool.abi.Unpack("getNodeBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeCreditBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x25826095.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeCreditBalance(address _nodeAddress) view returns(uint256)
func (rocketDepositPool *RocketDepositPool) PackGetNodeCreditBalance(nodeAddress common.Address) []byte {
	enc, err := rocketDepositPool.abi.Pack("getNodeCreditBalance", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeCreditBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x25826095.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeCreditBalance(address _nodeAddress) view returns(uint256)
func (rocketDepositPool *RocketDepositPool) TryPackGetNodeCreditBalance(nodeAddress common.Address) ([]byte, error) {
	return rocketDepositPool.abi.Pack("getNodeCreditBalance", nodeAddress)
}

// UnpackGetNodeCreditBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x25826095.
//
// Solidity: function getNodeCreditBalance(address _nodeAddress) view returns(uint256)
func (rocketDepositPool *RocketDepositPool) UnpackGetNodeCreditBalance(data []byte) (*big.Int, error) {
	out, err := rocketDepositPool.abi.Unpack("getNodeCreditBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetQueueIndex is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x791d25b1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getQueueIndex() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) PackGetQueueIndex() []byte {
	enc, err := rocketDepositPool.abi.Pack("getQueueIndex")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetQueueIndex is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x791d25b1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getQueueIndex() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) TryPackGetQueueIndex() ([]byte, error) {
	return rocketDepositPool.abi.Pack("getQueueIndex")
}

// UnpackGetQueueIndex is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x791d25b1.
//
// Solidity: function getQueueIndex() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) UnpackGetQueueIndex(data []byte) (*big.Int, error) {
	out, err := rocketDepositPool.abi.Unpack("getQueueIndex", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetQueueTop is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc6f20e6d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getQueueTop() view returns(address receiver, bool assignmentPossible, uint256 headMovedBlock)
func (rocketDepositPool *RocketDepositPool) PackGetQueueTop() []byte {
	enc, err := rocketDepositPool.abi.Pack("getQueueTop")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetQueueTop is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc6f20e6d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getQueueTop() view returns(address receiver, bool assignmentPossible, uint256 headMovedBlock)
func (rocketDepositPool *RocketDepositPool) TryPackGetQueueTop() ([]byte, error) {
	return rocketDepositPool.abi.Pack("getQueueTop")
}

// GetQueueTopOutput serves as a container for the return parameters of contract
// method GetQueueTop.
type GetQueueTopOutput struct {
	Receiver           common.Address
	AssignmentPossible bool
	HeadMovedBlock     *big.Int
}

// UnpackGetQueueTop is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc6f20e6d.
//
// Solidity: function getQueueTop() view returns(address receiver, bool assignmentPossible, uint256 headMovedBlock)
func (rocketDepositPool *RocketDepositPool) UnpackGetQueueTop(data []byte) (GetQueueTopOutput, error) {
	out, err := rocketDepositPool.abi.Unpack("getQueueTop", data)
	outstruct := new(GetQueueTopOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Receiver = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.AssignmentPossible = *abi.ConvertType(out[1], new(bool)).(*bool)
	outstruct.HeadMovedBlock = abi.ConvertType(out[2], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackGetStandardQueueLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9e2c0c19.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getStandardQueueLength() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) PackGetStandardQueueLength() []byte {
	enc, err := rocketDepositPool.abi.Pack("getStandardQueueLength")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetStandardQueueLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9e2c0c19.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getStandardQueueLength() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) TryPackGetStandardQueueLength() ([]byte, error) {
	return rocketDepositPool.abi.Pack("getStandardQueueLength")
}

// UnpackGetStandardQueueLength is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9e2c0c19.
//
// Solidity: function getStandardQueueLength() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) UnpackGetStandardQueueLength(data []byte) (*big.Int, error) {
	out, err := rocketDepositPool.abi.Unpack("getStandardQueueLength", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetTotalQueueLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x42e6dfa2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTotalQueueLength() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) PackGetTotalQueueLength() []byte {
	enc, err := rocketDepositPool.abi.Pack("getTotalQueueLength")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTotalQueueLength is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x42e6dfa2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTotalQueueLength() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) TryPackGetTotalQueueLength() ([]byte, error) {
	return rocketDepositPool.abi.Pack("getTotalQueueLength")
}

// UnpackGetTotalQueueLength is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x42e6dfa2.
//
// Solidity: function getTotalQueueLength() view returns(uint256)
func (rocketDepositPool *RocketDepositPool) UnpackGetTotalQueueLength(data []byte) (*big.Int, error) {
	out, err := rocketDepositPool.abi.Unpack("getTotalQueueLength", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetUserBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb7013dc1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUserBalance() view returns(int256)
func (rocketDepositPool *RocketDepositPool) PackGetUserBalance() []byte {
	enc, err := rocketDepositPool.abi.Pack("getUserBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUserBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb7013dc1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUserBalance() view returns(int256)
func (rocketDepositPool *RocketDepositPool) TryPackGetUserBalance() ([]byte, error) {
	return rocketDepositPool.abi.Pack("getUserBalance")
}

// UnpackGetUserBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb7013dc1.
//
// Solidity: function getUserBalance() view returns(int256)
func (rocketDepositPool *RocketDepositPool) UnpackGetUserBalance(data []byte) (*big.Int, error) {
	out, err := rocketDepositPool.abi.Unpack("getUserBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackMaybeAssignDeposits is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa673c8e1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function maybeAssignDeposits(uint256 _max) returns()
func (rocketDepositPool *RocketDepositPool) PackMaybeAssignDeposits(max *big.Int) []byte {
	enc, err := rocketDepositPool.abi.Pack("maybeAssignDeposits", max)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackMaybeAssignDeposits is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa673c8e1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function maybeAssignDeposits(uint256 _max) returns()
func (rocketDepositPool *RocketDepositPool) TryPackMaybeAssignDeposits(max *big.Int) ([]byte, error) {
	return rocketDepositPool.abi.Pack("maybeAssignDeposits", max)
}

// PackNodeDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x22b1751d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function nodeDeposit(uint256 _bondAmount) payable returns()
func (rocketDepositPool *RocketDepositPool) PackNodeDeposit(bondAmount *big.Int) []byte {
	enc, err := rocketDepositPool.abi.Pack("nodeDeposit", bondAmount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackNodeDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x22b1751d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function nodeDeposit(uint256 _bondAmount) payable returns()
func (rocketDepositPool *RocketDepositPool) TryPackNodeDeposit(bondAmount *big.Int) ([]byte, error) {
	return rocketDepositPool.abi.Pack("nodeDeposit", bondAmount)
}

// PackReceiveVaultWithdrawalETH is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc095415d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function receiveVaultWithdrawalETH() payable returns()
func (rocketDepositPool *RocketDepositPool) PackReceiveVaultWithdrawalETH() []byte {
	enc, err := rocketDepositPool.abi.Pack("receiveVaultWithdrawalETH")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackReceiveVaultWithdrawalETH is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc095415d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function receiveVaultWithdrawalETH() payable returns()
func (rocketDepositPool *RocketDepositPool) TryPackReceiveVaultWithdrawalETH() ([]byte, error) {
	return rocketDepositPool.abi.Pack("receiveVaultWithdrawalETH")
}

// PackRecycleDissolvedDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x72f5158d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function recycleDissolvedDeposit() payable returns()
func (rocketDepositPool *RocketDepositPool) PackRecycleDissolvedDeposit() []byte {
	enc, err := rocketDepositPool.abi.Pack("recycleDissolvedDeposit")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRecycleDissolvedDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x72f5158d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function recycleDissolvedDeposit() payable returns()
func (rocketDepositPool *RocketDepositPool) TryPackRecycleDissolvedDeposit() ([]byte, error) {
	return rocketDepositPool.abi.Pack("recycleDissolvedDeposit")
}

// PackRecycleExcessCollateral is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdb82047b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function recycleExcessCollateral() payable returns()
func (rocketDepositPool *RocketDepositPool) PackRecycleExcessCollateral() []byte {
	enc, err := rocketDepositPool.abi.Pack("recycleExcessCollateral")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRecycleExcessCollateral is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdb82047b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function recycleExcessCollateral() payable returns()
func (rocketDepositPool *RocketDepositPool) TryPackRecycleExcessCollateral() ([]byte, error) {
	return rocketDepositPool.abi.Pack("recycleExcessCollateral")
}

// PackRecycleLiquidatedStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1b7dd4c0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function recycleLiquidatedStake() payable returns()
func (rocketDepositPool *RocketDepositPool) PackRecycleLiquidatedStake() []byte {
	enc, err := rocketDepositPool.abi.Pack("recycleLiquidatedStake")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRecycleLiquidatedStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1b7dd4c0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function recycleLiquidatedStake() payable returns()
func (rocketDepositPool *RocketDepositPool) TryPackRecycleLiquidatedStake() ([]byte, error) {
	return rocketDepositPool.abi.Pack("recycleLiquidatedStake")
}

// PackReduceBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7aab9e16.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function reduceBond(address _nodeAddress, uint256 _amount) returns()
func (rocketDepositPool *RocketDepositPool) PackReduceBond(nodeAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketDepositPool.abi.Pack("reduceBond", nodeAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackReduceBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7aab9e16.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function reduceBond(address _nodeAddress, uint256 _amount) returns()
func (rocketDepositPool *RocketDepositPool) TryPackReduceBond(nodeAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketDepositPool.abi.Pack("reduceBond", nodeAddress, amount)
}

// PackRequestFunds is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9a8dd16f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function requestFunds(uint256 _bondAmount, uint32 _validatorId, uint256 _amount, bool _expressQueue) returns()
func (rocketDepositPool *RocketDepositPool) PackRequestFunds(bondAmount *big.Int, validatorId uint32, amount *big.Int, expressQueue bool) []byte {
	enc, err := rocketDepositPool.abi.Pack("requestFunds", bondAmount, validatorId, amount, expressQueue)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRequestFunds is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9a8dd16f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function requestFunds(uint256 _bondAmount, uint32 _validatorId, uint256 _amount, bool _expressQueue) returns()
func (rocketDepositPool *RocketDepositPool) TryPackRequestFunds(bondAmount *big.Int, validatorId uint32, amount *big.Int, expressQueue bool) ([]byte, error) {
	return rocketDepositPool.abi.Pack("requestFunds", bondAmount, validatorId, amount, expressQueue)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDepositPool *RocketDepositPool) PackVersion() []byte {
	enc, err := rocketDepositPool.abi.Pack("version")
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
func (rocketDepositPool *RocketDepositPool) TryPackVersion() ([]byte, error) {
	return rocketDepositPool.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDepositPool *RocketDepositPool) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDepositPool.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackWithdrawCredit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xef6f886a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdrawCredit(uint256 _amount) returns()
func (rocketDepositPool *RocketDepositPool) PackWithdrawCredit(amount *big.Int) []byte {
	enc, err := rocketDepositPool.abi.Pack("withdrawCredit", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdrawCredit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xef6f886a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdrawCredit(uint256 _amount) returns()
func (rocketDepositPool *RocketDepositPool) TryPackWithdrawCredit(amount *big.Int) ([]byte, error) {
	return rocketDepositPool.abi.Pack("withdrawCredit", amount)
}

// PackWithdrawCreditFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa559a645.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdrawCreditFor(address _nodeAddress, uint256 _amount) returns()
func (rocketDepositPool *RocketDepositPool) PackWithdrawCreditFor(nodeAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketDepositPool.abi.Pack("withdrawCreditFor", nodeAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdrawCreditFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa559a645.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdrawCreditFor(address _nodeAddress, uint256 _amount) returns()
func (rocketDepositPool *RocketDepositPool) TryPackWithdrawCreditFor(nodeAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketDepositPool.abi.Pack("withdrawCreditFor", nodeAddress, amount)
}

// PackWithdrawExcessBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x63a5db9e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdrawExcessBalance(uint256 _amount) returns()
func (rocketDepositPool *RocketDepositPool) PackWithdrawExcessBalance(amount *big.Int) []byte {
	enc, err := rocketDepositPool.abi.Pack("withdrawExcessBalance", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdrawExcessBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x63a5db9e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdrawExcessBalance(uint256 _amount) returns()
func (rocketDepositPool *RocketDepositPool) TryPackWithdrawExcessBalance(amount *big.Int) ([]byte, error) {
	return rocketDepositPool.abi.Pack("withdrawExcessBalance", amount)
}

// RocketDepositPoolCreditWithdrawn represents a CreditWithdrawn event raised by the RocketDepositPool contract.
type RocketDepositPoolCreditWithdrawn struct {
	NodeAddress common.Address
	Amount      *big.Int
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketDepositPoolCreditWithdrawnEventName = "CreditWithdrawn"

// ContractEventName returns the user-defined event name.
func (RocketDepositPoolCreditWithdrawn) ContractEventName() string {
	return RocketDepositPoolCreditWithdrawnEventName
}

// UnpackCreditWithdrawnEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event CreditWithdrawn(address indexed nodeAddress, uint256 amount, uint256 time)
func (rocketDepositPool *RocketDepositPool) UnpackCreditWithdrawnEvent(log *types.Log) (*RocketDepositPoolCreditWithdrawn, error) {
	event := "CreditWithdrawn"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDepositPool.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDepositPoolCreditWithdrawn)
	if len(log.Data) > 0 {
		if err := rocketDepositPool.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDepositPool.abi.Events[event].Inputs {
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

// RocketDepositPoolDepositAssigned represents a DepositAssigned event raised by the RocketDepositPool contract.
type RocketDepositPoolDepositAssigned struct {
	Minipool common.Address
	Amount   *big.Int
	Time     *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const RocketDepositPoolDepositAssignedEventName = "DepositAssigned"

// ContractEventName returns the user-defined event name.
func (RocketDepositPoolDepositAssigned) ContractEventName() string {
	return RocketDepositPoolDepositAssignedEventName
}

// UnpackDepositAssignedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event DepositAssigned(address indexed minipool, uint256 amount, uint256 time)
func (rocketDepositPool *RocketDepositPool) UnpackDepositAssignedEvent(log *types.Log) (*RocketDepositPoolDepositAssigned, error) {
	event := "DepositAssigned"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDepositPool.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDepositPoolDepositAssigned)
	if len(log.Data) > 0 {
		if err := rocketDepositPool.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDepositPool.abi.Events[event].Inputs {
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

// RocketDepositPoolDepositReceived represents a DepositReceived event raised by the RocketDepositPool contract.
type RocketDepositPoolDepositReceived struct {
	From   common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketDepositPoolDepositReceivedEventName = "DepositReceived"

// ContractEventName returns the user-defined event name.
func (RocketDepositPoolDepositReceived) ContractEventName() string {
	return RocketDepositPoolDepositReceivedEventName
}

// UnpackDepositReceivedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event DepositReceived(address indexed from, uint256 amount, uint256 time)
func (rocketDepositPool *RocketDepositPool) UnpackDepositReceivedEvent(log *types.Log) (*RocketDepositPoolDepositReceived, error) {
	event := "DepositReceived"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDepositPool.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDepositPoolDepositReceived)
	if len(log.Data) > 0 {
		if err := rocketDepositPool.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDepositPool.abi.Events[event].Inputs {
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

// RocketDepositPoolDepositRecycled represents a DepositRecycled event raised by the RocketDepositPool contract.
type RocketDepositPoolDepositRecycled struct {
	From   common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketDepositPoolDepositRecycledEventName = "DepositRecycled"

// ContractEventName returns the user-defined event name.
func (RocketDepositPoolDepositRecycled) ContractEventName() string {
	return RocketDepositPoolDepositRecycledEventName
}

// UnpackDepositRecycledEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event DepositRecycled(address indexed from, uint256 amount, uint256 time)
func (rocketDepositPool *RocketDepositPool) UnpackDepositRecycledEvent(log *types.Log) (*RocketDepositPoolDepositRecycled, error) {
	event := "DepositRecycled"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDepositPool.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDepositPoolDepositRecycled)
	if len(log.Data) > 0 {
		if err := rocketDepositPool.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDepositPool.abi.Events[event].Inputs {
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

// RocketDepositPoolExcessWithdrawn represents a ExcessWithdrawn event raised by the RocketDepositPool contract.
type RocketDepositPoolExcessWithdrawn struct {
	To     common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketDepositPoolExcessWithdrawnEventName = "ExcessWithdrawn"

// ContractEventName returns the user-defined event name.
func (RocketDepositPoolExcessWithdrawn) ContractEventName() string {
	return RocketDepositPoolExcessWithdrawnEventName
}

// UnpackExcessWithdrawnEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ExcessWithdrawn(address indexed to, uint256 amount, uint256 time)
func (rocketDepositPool *RocketDepositPool) UnpackExcessWithdrawnEvent(log *types.Log) (*RocketDepositPoolExcessWithdrawn, error) {
	event := "ExcessWithdrawn"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDepositPool.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDepositPoolExcessWithdrawn)
	if len(log.Data) > 0 {
		if err := rocketDepositPool.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDepositPool.abi.Events[event].Inputs {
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

// RocketDepositPoolFundsAssigned represents a FundsAssigned event raised by the RocketDepositPool contract.
type RocketDepositPoolFundsAssigned struct {
	Receiver common.Address
	Amount   *big.Int
	Time     *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const RocketDepositPoolFundsAssignedEventName = "FundsAssigned"

// ContractEventName returns the user-defined event name.
func (RocketDepositPoolFundsAssigned) ContractEventName() string {
	return RocketDepositPoolFundsAssignedEventName
}

// UnpackFundsAssignedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event FundsAssigned(address indexed receiver, uint256 amount, uint256 time)
func (rocketDepositPool *RocketDepositPool) UnpackFundsAssignedEvent(log *types.Log) (*RocketDepositPoolFundsAssigned, error) {
	event := "FundsAssigned"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDepositPool.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDepositPoolFundsAssigned)
	if len(log.Data) > 0 {
		if err := rocketDepositPool.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDepositPool.abi.Events[event].Inputs {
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

// RocketDepositPoolFundsRequested represents a FundsRequested event raised by the RocketDepositPool contract.
type RocketDepositPoolFundsRequested struct {
	Receiver     common.Address
	ValidatorId  *big.Int
	Amount       *big.Int
	ExpressQueue bool
	Time         *big.Int
	Raw          *types.Log // Blockchain specific contextual infos
}

const RocketDepositPoolFundsRequestedEventName = "FundsRequested"

// ContractEventName returns the user-defined event name.
func (RocketDepositPoolFundsRequested) ContractEventName() string {
	return RocketDepositPoolFundsRequestedEventName
}

// UnpackFundsRequestedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event FundsRequested(address indexed receiver, uint256 validatorId, uint256 amount, bool expressQueue, uint256 time)
func (rocketDepositPool *RocketDepositPool) UnpackFundsRequestedEvent(log *types.Log) (*RocketDepositPoolFundsRequested, error) {
	event := "FundsRequested"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDepositPool.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDepositPoolFundsRequested)
	if len(log.Data) > 0 {
		if err := rocketDepositPool.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDepositPool.abi.Events[event].Inputs {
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

// RocketDepositPoolQueueExited represents a QueueExited event raised by the RocketDepositPool contract.
type RocketDepositPoolQueueExited struct {
	NodeAddress common.Address
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketDepositPoolQueueExitedEventName = "QueueExited"

// ContractEventName returns the user-defined event name.
func (RocketDepositPoolQueueExited) ContractEventName() string {
	return RocketDepositPoolQueueExitedEventName
}

// UnpackQueueExitedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event QueueExited(address indexed nodeAddress, uint256 time)
func (rocketDepositPool *RocketDepositPool) UnpackQueueExitedEvent(log *types.Log) (*RocketDepositPoolQueueExited, error) {
	event := "QueueExited"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDepositPool.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDepositPoolQueueExited)
	if len(log.Data) > 0 {
		if err := rocketDepositPool.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDepositPool.abi.Events[event].Inputs {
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
