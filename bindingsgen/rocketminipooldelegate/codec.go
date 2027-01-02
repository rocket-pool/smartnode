// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketminipooldelegate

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

// RocketMinipoolDelegateMetaData contains all meta data concerning the RocketMinipoolDelegate contract.
var RocketMinipoolDelegateMetaData = bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"previousBondAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newBondAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BondReduced\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"EtherDeposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"executed\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nodeAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"userAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalBalance\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"EtherWithdrawalProcessed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"EtherWithdrawn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"validatorPubkey\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"validatorSignature\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"depositDataRoot\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"withdrawalCredentials\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MinipoolPrestaked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MinipoolPromoted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MinipoolScrubbed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"bondAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"currentBalance\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MinipoolVacancyPrepared\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"member\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ScrubVoted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint8\",\"name\":\"status\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"StatusUpdated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"beginUserDistribute\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_balance\",\"type\":\"uint256\"}],\"name\":\"calculateNodeShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_balance\",\"type\":\"uint256\"}],\"name\":\"calculateUserShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"canPromote\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"canStake\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"close\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"dissolve\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_rewardsOnly\",\"type\":\"bool\"}],\"name\":\"distributeBalance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"finalise\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDepositType\",\"outputs\":[{\"internalType\":\"enumMinipoolDeposit\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFinalised\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeDepositAssigned\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeDepositBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeRefundBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeTopUpValue\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPreLaunchValue\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPreMigrationBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_member\",\"type\":\"address\"}],\"name\":\"getScrubVoted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getStatus\",\"outputs\":[{\"internalType\":\"enumMinipoolStatus\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getStatusBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getStatusTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalScrubVotes\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUserDepositAssigned\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUserDepositAssignedTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUserDepositBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUserDistributed\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVacant\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"initialise\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_bondValue\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"_validatorPubkey\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"_validatorSignature\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"_depositDataRoot\",\"type\":\"bytes32\"}],\"name\":\"preDeposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_bondAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_currentBalance\",\"type\":\"uint256\"}],\"name\":\"prepareVacancy\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"promote\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reduceBondAmount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"refund\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"slash\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_validatorSignature\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"_depositDataRoot\",\"type\":\"bytes32\"}],\"name\":\"stake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"userDeposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"userDistributeAllowed\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"voteScrub\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "RocketMinipoolDelegate",
}

// RocketMinipoolDelegate is an auto generated Go binding around an Ethereum contract.
type RocketMinipoolDelegate struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketMinipoolDelegate) GetABI() abi.ABI {
	return c.abi
}

// NewRocketMinipoolDelegate creates a new instance of RocketMinipoolDelegate.
func NewRocketMinipoolDelegate() *RocketMinipoolDelegate {
	parsed, err := RocketMinipoolDelegateMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketMinipoolDelegate{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketMinipoolDelegate) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackBeginUserDistribute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf09fa332.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function beginUserDistribute() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackBeginUserDistribute() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("beginUserDistribute")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBeginUserDistribute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf09fa332.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function beginUserDistribute() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackBeginUserDistribute() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("beginUserDistribute")
}

// PackCalculateNodeShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1a69d18f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function calculateNodeShare(uint256 _balance) view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackCalculateNodeShare(balance *big.Int) []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("calculateNodeShare", balance)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCalculateNodeShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1a69d18f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function calculateNodeShare(uint256 _balance) view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackCalculateNodeShare(balance *big.Int) ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("calculateNodeShare", balance)
}

// UnpackCalculateNodeShare is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1a69d18f.
//
// Solidity: function calculateNodeShare(uint256 _balance) view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackCalculateNodeShare(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("calculateNodeShare", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackCalculateUserShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x19f18b1f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function calculateUserShare(uint256 _balance) view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackCalculateUserShare(balance *big.Int) []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("calculateUserShare", balance)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCalculateUserShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x19f18b1f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function calculateUserShare(uint256 _balance) view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackCalculateUserShare(balance *big.Int) ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("calculateUserShare", balance)
}

// UnpackCalculateUserShare is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x19f18b1f.
//
// Solidity: function calculateUserShare(uint256 _balance) view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackCalculateUserShare(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("calculateUserShare", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackCanPromote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc9c36b27.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function canPromote() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackCanPromote() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("canPromote")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCanPromote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc9c36b27.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function canPromote() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackCanPromote() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("canPromote")
}

// UnpackCanPromote is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc9c36b27.
//
// Solidity: function canPromote() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackCanPromote(data []byte) (bool, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("canPromote", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackCanStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9ed27809.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function canStake() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackCanStake() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("canStake")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCanStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9ed27809.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function canStake() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackCanStake() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("canStake")
}

// UnpackCanStake is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9ed27809.
//
// Solidity: function canStake() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackCanStake(data []byte) (bool, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("canStake", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackClose is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x43d726d6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function close() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackClose() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("close")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackClose is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x43d726d6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function close() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackClose() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("close")
}

// PackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd0e30db0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function deposit() payable returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackDeposit() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("deposit")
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
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackDeposit() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("deposit")
}

// PackDissolve is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3bef8a3a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function dissolve() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackDissolve() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("dissolve")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDissolve is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3bef8a3a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function dissolve() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackDissolve() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("dissolve")
}

// PackDistributeBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54efc6e5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function distributeBalance(bool _rewardsOnly) returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackDistributeBalance(rewardsOnly bool) []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("distributeBalance", rewardsOnly)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDistributeBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54efc6e5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function distributeBalance(bool _rewardsOnly) returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackDistributeBalance(rewardsOnly bool) ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("distributeBalance", rewardsOnly)
}

// PackFinalise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa4399263.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function finalise() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackFinalise() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("finalise")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFinalise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa4399263.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function finalise() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackFinalise() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("finalise")
}

// PackGetDepositType is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5abd37e4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDepositType() view returns(uint8)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetDepositType() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getDepositType")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetDepositType is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5abd37e4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getDepositType() view returns(uint8)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetDepositType() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getDepositType")
}

// UnpackGetDepositType is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5abd37e4.
//
// Solidity: function getDepositType() view returns(uint8)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetDepositType(data []byte) (uint8, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getDepositType", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackGetFinalised is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa129a5ee.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getFinalised() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetFinalised() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getFinalised")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetFinalised is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa129a5ee.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getFinalised() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetFinalised() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getFinalised")
}

// UnpackGetFinalised is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa129a5ee.
//
// Solidity: function getFinalised() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetFinalised(data []byte) (bool, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getFinalised", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetNodeAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70dabc9e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeAddress() view returns(address)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetNodeAddress() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getNodeAddress")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70dabc9e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeAddress() view returns(address)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetNodeAddress() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getNodeAddress")
}

// UnpackGetNodeAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70dabc9e.
//
// Solidity: function getNodeAddress() view returns(address)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetNodeAddress(data []byte) (common.Address, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getNodeAddress", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetNodeDepositAssigned is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x69c089ea.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeDepositAssigned() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetNodeDepositAssigned() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getNodeDepositAssigned")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeDepositAssigned is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x69c089ea.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeDepositAssigned() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetNodeDepositAssigned() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getNodeDepositAssigned")
}

// UnpackGetNodeDepositAssigned is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x69c089ea.
//
// Solidity: function getNodeDepositAssigned() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetNodeDepositAssigned(data []byte) (bool, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getNodeDepositAssigned", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetNodeDepositBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x74ca6bf2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeDepositBalance() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetNodeDepositBalance() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getNodeDepositBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeDepositBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x74ca6bf2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeDepositBalance() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetNodeDepositBalance() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getNodeDepositBalance")
}

// UnpackGetNodeDepositBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x74ca6bf2.
//
// Solidity: function getNodeDepositBalance() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetNodeDepositBalance(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getNodeDepositBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe7150134.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeFee() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetNodeFee() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getNodeFee")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe7150134.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeFee() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetNodeFee() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getNodeFee")
}

// UnpackGetNodeFee is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe7150134.
//
// Solidity: function getNodeFee() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetNodeFee(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getNodeFee", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeRefundBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfbc02c42.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeRefundBalance() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetNodeRefundBalance() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getNodeRefundBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeRefundBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfbc02c42.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeRefundBalance() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetNodeRefundBalance() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getNodeRefundBalance")
}

// UnpackGetNodeRefundBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfbc02c42.
//
// Solidity: function getNodeRefundBalance() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetNodeRefundBalance(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getNodeRefundBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeTopUpValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd2ceebd1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeTopUpValue() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetNodeTopUpValue() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getNodeTopUpValue")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeTopUpValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd2ceebd1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeTopUpValue() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetNodeTopUpValue() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getNodeTopUpValue")
}

// UnpackGetNodeTopUpValue is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd2ceebd1.
//
// Solidity: function getNodeTopUpValue() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetNodeTopUpValue(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getNodeTopUpValue", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPreLaunchValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd6047def.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPreLaunchValue() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetPreLaunchValue() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getPreLaunchValue")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPreLaunchValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd6047def.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPreLaunchValue() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetPreLaunchValue() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getPreLaunchValue")
}

// UnpackGetPreLaunchValue is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd6047def.
//
// Solidity: function getPreLaunchValue() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetPreLaunchValue(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getPreLaunchValue", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPreMigrationBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x49b42321.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPreMigrationBalance() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetPreMigrationBalance() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getPreMigrationBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPreMigrationBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x49b42321.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPreMigrationBalance() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetPreMigrationBalance() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getPreMigrationBalance")
}

// UnpackGetPreMigrationBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x49b42321.
//
// Solidity: function getPreMigrationBalance() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetPreMigrationBalance(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getPreMigrationBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetScrubVoted is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd45dc628.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getScrubVoted(address _member) view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetScrubVoted(member common.Address) []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getScrubVoted", member)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetScrubVoted is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd45dc628.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getScrubVoted(address _member) view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetScrubVoted(member common.Address) ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getScrubVoted", member)
}

// UnpackGetScrubVoted is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd45dc628.
//
// Solidity: function getScrubVoted(address _member) view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetScrubVoted(data []byte) (bool, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getScrubVoted", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetStatus is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e69d560.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getStatus() view returns(uint8)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetStatus() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getStatus")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetStatus is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e69d560.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getStatus() view returns(uint8)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetStatus() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getStatus")
}

// UnpackGetStatus is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4e69d560.
//
// Solidity: function getStatus() view returns(uint8)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetStatus(data []byte) (uint8, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getStatus", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackGetStatusBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe67cd5b0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getStatusBlock() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetStatusBlock() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getStatusBlock")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetStatusBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe67cd5b0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getStatusBlock() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetStatusBlock() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getStatusBlock")
}

// UnpackGetStatusBlock is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe67cd5b0.
//
// Solidity: function getStatusBlock() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetStatusBlock(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getStatusBlock", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetStatusTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3e0a56b0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getStatusTime() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetStatusTime() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getStatusTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetStatusTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3e0a56b0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getStatusTime() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetStatusTime() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getStatusTime")
}

// UnpackGetStatusTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3e0a56b0.
//
// Solidity: function getStatusTime() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetStatusTime(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getStatusTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetTotalScrubVotes is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x68f449b2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTotalScrubVotes() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetTotalScrubVotes() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getTotalScrubVotes")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTotalScrubVotes is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x68f449b2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTotalScrubVotes() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetTotalScrubVotes() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getTotalScrubVotes")
}

// UnpackGetTotalScrubVotes is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x68f449b2.
//
// Solidity: function getTotalScrubVotes() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetTotalScrubVotes(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getTotalScrubVotes", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetUserDepositAssigned is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd91eda62.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUserDepositAssigned() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetUserDepositAssigned() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getUserDepositAssigned")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUserDepositAssigned is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd91eda62.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUserDepositAssigned() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetUserDepositAssigned() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getUserDepositAssigned")
}

// UnpackGetUserDepositAssigned is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd91eda62.
//
// Solidity: function getUserDepositAssigned() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetUserDepositAssigned(data []byte) (bool, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getUserDepositAssigned", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetUserDepositAssignedTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa2940a90.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUserDepositAssignedTime() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetUserDepositAssignedTime() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getUserDepositAssignedTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUserDepositAssignedTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa2940a90.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUserDepositAssignedTime() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetUserDepositAssignedTime() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getUserDepositAssignedTime")
}

// UnpackGetUserDepositAssignedTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa2940a90.
//
// Solidity: function getUserDepositAssignedTime() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetUserDepositAssignedTime(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getUserDepositAssignedTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetUserDepositBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe7e04aba.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUserDepositBalance() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetUserDepositBalance() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getUserDepositBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUserDepositBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe7e04aba.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUserDepositBalance() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetUserDepositBalance() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getUserDepositBalance")
}

// UnpackGetUserDepositBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe7e04aba.
//
// Solidity: function getUserDepositBalance() view returns(uint256)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetUserDepositBalance(data []byte) (*big.Int, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getUserDepositBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetUserDistributed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7bfaef7d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUserDistributed() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetUserDistributed() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getUserDistributed")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUserDistributed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7bfaef7d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUserDistributed() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetUserDistributed() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getUserDistributed")
}

// UnpackGetUserDistributed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7bfaef7d.
//
// Solidity: function getUserDistributed() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetUserDistributed(data []byte) (bool, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getUserDistributed", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetVacant is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbbe38fe1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVacant() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackGetVacant() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("getVacant")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVacant is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbbe38fe1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVacant() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackGetVacant() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("getVacant")
}

// UnpackGetVacant is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xbbe38fe1.
//
// Solidity: function getVacant() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackGetVacant(data []byte) (bool, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("getVacant", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackInitialise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9d6a890f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function initialise(address _nodeAddress) returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackInitialise(nodeAddress common.Address) []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("initialise", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackInitialise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9d6a890f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function initialise(address _nodeAddress) returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackInitialise(nodeAddress common.Address) ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("initialise", nodeAddress)
}

// PackPreDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3ca742e9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function preDeposit(uint256 _bondValue, bytes _validatorPubkey, bytes _validatorSignature, bytes32 _depositDataRoot) payable returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackPreDeposit(bondValue *big.Int, validatorPubkey []byte, validatorSignature []byte, depositDataRoot [32]byte) []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("preDeposit", bondValue, validatorPubkey, validatorSignature, depositDataRoot)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPreDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3ca742e9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function preDeposit(uint256 _bondValue, bytes _validatorPubkey, bytes _validatorSignature, bytes32 _depositDataRoot) payable returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackPreDeposit(bondValue *big.Int, validatorPubkey []byte, validatorSignature []byte, depositDataRoot [32]byte) ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("preDeposit", bondValue, validatorPubkey, validatorSignature, depositDataRoot)
}

// PackPrepareVacancy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0871ffef.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function prepareVacancy(uint256 _bondAmount, uint256 _currentBalance) returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackPrepareVacancy(bondAmount *big.Int, currentBalance *big.Int) []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("prepareVacancy", bondAmount, currentBalance)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPrepareVacancy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0871ffef.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function prepareVacancy(uint256 _bondAmount, uint256 _currentBalance) returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackPrepareVacancy(bondAmount *big.Int, currentBalance *big.Int) ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("prepareVacancy", bondAmount, currentBalance)
}

// PackPromote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x13dc01dc.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function promote() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackPromote() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("promote")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPromote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x13dc01dc.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function promote() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackPromote() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("promote")
}

// PackReduceBondAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd191ea9c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function reduceBondAmount() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackReduceBondAmount() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("reduceBondAmount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackReduceBondAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd191ea9c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function reduceBondAmount() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackReduceBondAmount() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("reduceBondAmount")
}

// PackRefund is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x590e1ae3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function refund() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackRefund() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("refund")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRefund is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x590e1ae3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function refund() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackRefund() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("refund")
}

// PackSlash is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2da25de3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function slash() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackSlash() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("slash")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSlash is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2da25de3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function slash() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackSlash() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("slash")
}

// PackStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf7ae36d1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function stake(bytes _validatorSignature, bytes32 _depositDataRoot) returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackStake(validatorSignature []byte, depositDataRoot [32]byte) []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("stake", validatorSignature, depositDataRoot)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf7ae36d1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function stake(bytes _validatorSignature, bytes32 _depositDataRoot) returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackStake(validatorSignature []byte, depositDataRoot [32]byte) ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("stake", validatorSignature, depositDataRoot)
}

// PackUserDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x48146113.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function userDeposit() payable returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackUserDeposit() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("userDeposit")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUserDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x48146113.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function userDeposit() payable returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackUserDeposit() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("userDeposit")
}

// PackUserDistributeAllowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23e4e3e4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function userDistributeAllowed() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackUserDistributeAllowed() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("userDistributeAllowed")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUserDistributeAllowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23e4e3e4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function userDistributeAllowed() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackUserDistributeAllowed() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("userDistributeAllowed")
}

// UnpackUserDistributeAllowed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x23e4e3e4.
//
// Solidity: function userDistributeAllowed() view returns(bool)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackUserDistributeAllowed(data []byte) (bool, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("userDistributeAllowed", data)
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
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackVersion() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("version")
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
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackVersion() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketMinipoolDelegate.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackVoteScrub is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe117d192.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function voteScrub() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) PackVoteScrub() []byte {
	enc, err := rocketMinipoolDelegate.abi.Pack("voteScrub")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVoteScrub is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe117d192.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function voteScrub() returns()
func (rocketMinipoolDelegate *RocketMinipoolDelegate) TryPackVoteScrub() ([]byte, error) {
	return rocketMinipoolDelegate.abi.Pack("voteScrub")
}

// RocketMinipoolDelegateBondReduced represents a BondReduced event raised by the RocketMinipoolDelegate contract.
type RocketMinipoolDelegateBondReduced struct {
	PreviousBondAmount *big.Int
	NewBondAmount      *big.Int
	Time               *big.Int
	Raw                *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolDelegateBondReducedEventName = "BondReduced"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolDelegateBondReduced) ContractEventName() string {
	return RocketMinipoolDelegateBondReducedEventName
}

// UnpackBondReducedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BondReduced(uint256 previousBondAmount, uint256 newBondAmount, uint256 time)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackBondReducedEvent(log *types.Log) (*RocketMinipoolDelegateBondReduced, error) {
	event := "BondReduced"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolDelegateBondReduced)
	if len(log.Data) > 0 {
		if err := rocketMinipoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolDelegate.abi.Events[event].Inputs {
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

// RocketMinipoolDelegateEtherDeposited represents a EtherDeposited event raised by the RocketMinipoolDelegate contract.
type RocketMinipoolDelegateEtherDeposited struct {
	From   common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolDelegateEtherDepositedEventName = "EtherDeposited"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolDelegateEtherDeposited) ContractEventName() string {
	return RocketMinipoolDelegateEtherDepositedEventName
}

// UnpackEtherDepositedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event EtherDeposited(address indexed from, uint256 amount, uint256 time)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackEtherDepositedEvent(log *types.Log) (*RocketMinipoolDelegateEtherDeposited, error) {
	event := "EtherDeposited"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolDelegateEtherDeposited)
	if len(log.Data) > 0 {
		if err := rocketMinipoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolDelegate.abi.Events[event].Inputs {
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

// RocketMinipoolDelegateEtherWithdrawalProcessed represents a EtherWithdrawalProcessed event raised by the RocketMinipoolDelegate contract.
type RocketMinipoolDelegateEtherWithdrawalProcessed struct {
	Executed     common.Address
	NodeAmount   *big.Int
	UserAmount   *big.Int
	TotalBalance *big.Int
	Time         *big.Int
	Raw          *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolDelegateEtherWithdrawalProcessedEventName = "EtherWithdrawalProcessed"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolDelegateEtherWithdrawalProcessed) ContractEventName() string {
	return RocketMinipoolDelegateEtherWithdrawalProcessedEventName
}

// UnpackEtherWithdrawalProcessedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event EtherWithdrawalProcessed(address indexed executed, uint256 nodeAmount, uint256 userAmount, uint256 totalBalance, uint256 time)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackEtherWithdrawalProcessedEvent(log *types.Log) (*RocketMinipoolDelegateEtherWithdrawalProcessed, error) {
	event := "EtherWithdrawalProcessed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolDelegateEtherWithdrawalProcessed)
	if len(log.Data) > 0 {
		if err := rocketMinipoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolDelegate.abi.Events[event].Inputs {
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

// RocketMinipoolDelegateEtherWithdrawn represents a EtherWithdrawn event raised by the RocketMinipoolDelegate contract.
type RocketMinipoolDelegateEtherWithdrawn struct {
	To     common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolDelegateEtherWithdrawnEventName = "EtherWithdrawn"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolDelegateEtherWithdrawn) ContractEventName() string {
	return RocketMinipoolDelegateEtherWithdrawnEventName
}

// UnpackEtherWithdrawnEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event EtherWithdrawn(address indexed to, uint256 amount, uint256 time)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackEtherWithdrawnEvent(log *types.Log) (*RocketMinipoolDelegateEtherWithdrawn, error) {
	event := "EtherWithdrawn"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolDelegateEtherWithdrawn)
	if len(log.Data) > 0 {
		if err := rocketMinipoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolDelegate.abi.Events[event].Inputs {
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

// RocketMinipoolDelegateMinipoolPrestaked represents a MinipoolPrestaked event raised by the RocketMinipoolDelegate contract.
type RocketMinipoolDelegateMinipoolPrestaked struct {
	ValidatorPubkey       []byte
	ValidatorSignature    []byte
	DepositDataRoot       [32]byte
	Amount                *big.Int
	WithdrawalCredentials []byte
	Time                  *big.Int
	Raw                   *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolDelegateMinipoolPrestakedEventName = "MinipoolPrestaked"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolDelegateMinipoolPrestaked) ContractEventName() string {
	return RocketMinipoolDelegateMinipoolPrestakedEventName
}

// UnpackMinipoolPrestakedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MinipoolPrestaked(bytes validatorPubkey, bytes validatorSignature, bytes32 depositDataRoot, uint256 amount, bytes withdrawalCredentials, uint256 time)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackMinipoolPrestakedEvent(log *types.Log) (*RocketMinipoolDelegateMinipoolPrestaked, error) {
	event := "MinipoolPrestaked"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolDelegateMinipoolPrestaked)
	if len(log.Data) > 0 {
		if err := rocketMinipoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolDelegate.abi.Events[event].Inputs {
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

// RocketMinipoolDelegateMinipoolPromoted represents a MinipoolPromoted event raised by the RocketMinipoolDelegate contract.
type RocketMinipoolDelegateMinipoolPromoted struct {
	Time *big.Int
	Raw  *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolDelegateMinipoolPromotedEventName = "MinipoolPromoted"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolDelegateMinipoolPromoted) ContractEventName() string {
	return RocketMinipoolDelegateMinipoolPromotedEventName
}

// UnpackMinipoolPromotedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MinipoolPromoted(uint256 time)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackMinipoolPromotedEvent(log *types.Log) (*RocketMinipoolDelegateMinipoolPromoted, error) {
	event := "MinipoolPromoted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolDelegateMinipoolPromoted)
	if len(log.Data) > 0 {
		if err := rocketMinipoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolDelegate.abi.Events[event].Inputs {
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

// RocketMinipoolDelegateMinipoolScrubbed represents a MinipoolScrubbed event raised by the RocketMinipoolDelegate contract.
type RocketMinipoolDelegateMinipoolScrubbed struct {
	Time *big.Int
	Raw  *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolDelegateMinipoolScrubbedEventName = "MinipoolScrubbed"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolDelegateMinipoolScrubbed) ContractEventName() string {
	return RocketMinipoolDelegateMinipoolScrubbedEventName
}

// UnpackMinipoolScrubbedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MinipoolScrubbed(uint256 time)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackMinipoolScrubbedEvent(log *types.Log) (*RocketMinipoolDelegateMinipoolScrubbed, error) {
	event := "MinipoolScrubbed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolDelegateMinipoolScrubbed)
	if len(log.Data) > 0 {
		if err := rocketMinipoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolDelegate.abi.Events[event].Inputs {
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

// RocketMinipoolDelegateMinipoolVacancyPrepared represents a MinipoolVacancyPrepared event raised by the RocketMinipoolDelegate contract.
type RocketMinipoolDelegateMinipoolVacancyPrepared struct {
	BondAmount     *big.Int
	CurrentBalance *big.Int
	Time           *big.Int
	Raw            *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolDelegateMinipoolVacancyPreparedEventName = "MinipoolVacancyPrepared"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolDelegateMinipoolVacancyPrepared) ContractEventName() string {
	return RocketMinipoolDelegateMinipoolVacancyPreparedEventName
}

// UnpackMinipoolVacancyPreparedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MinipoolVacancyPrepared(uint256 bondAmount, uint256 currentBalance, uint256 time)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackMinipoolVacancyPreparedEvent(log *types.Log) (*RocketMinipoolDelegateMinipoolVacancyPrepared, error) {
	event := "MinipoolVacancyPrepared"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolDelegateMinipoolVacancyPrepared)
	if len(log.Data) > 0 {
		if err := rocketMinipoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolDelegate.abi.Events[event].Inputs {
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

// RocketMinipoolDelegateScrubVoted represents a ScrubVoted event raised by the RocketMinipoolDelegate contract.
type RocketMinipoolDelegateScrubVoted struct {
	Member common.Address
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolDelegateScrubVotedEventName = "ScrubVoted"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolDelegateScrubVoted) ContractEventName() string {
	return RocketMinipoolDelegateScrubVotedEventName
}

// UnpackScrubVotedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ScrubVoted(address indexed member, uint256 time)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackScrubVotedEvent(log *types.Log) (*RocketMinipoolDelegateScrubVoted, error) {
	event := "ScrubVoted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolDelegateScrubVoted)
	if len(log.Data) > 0 {
		if err := rocketMinipoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolDelegate.abi.Events[event].Inputs {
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

// RocketMinipoolDelegateStatusUpdated represents a StatusUpdated event raised by the RocketMinipoolDelegate contract.
type RocketMinipoolDelegateStatusUpdated struct {
	Status uint8
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketMinipoolDelegateStatusUpdatedEventName = "StatusUpdated"

// ContractEventName returns the user-defined event name.
func (RocketMinipoolDelegateStatusUpdated) ContractEventName() string {
	return RocketMinipoolDelegateStatusUpdatedEventName
}

// UnpackStatusUpdatedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event StatusUpdated(uint8 indexed status, uint256 time)
func (rocketMinipoolDelegate *RocketMinipoolDelegate) UnpackStatusUpdatedEvent(log *types.Log) (*RocketMinipoolDelegateStatusUpdated, error) {
	event := "StatusUpdated"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMinipoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMinipoolDelegateStatusUpdated)
	if len(log.Data) > 0 {
		if err := rocketMinipoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMinipoolDelegate.abi.Events[event].Inputs {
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
