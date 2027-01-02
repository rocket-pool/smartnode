// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketnodestaking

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

// RocketNodeStakingMetaData contains all meta data concerning the RocketNodeStaking contract.
var RocketNodeStakingMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLBurned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLLegacyUnstaked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLLocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"node\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"allowed\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLLockingAllowed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"node\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"ethValue\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLSlashed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"node\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLStaked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLStaked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLUnlocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLUnstaked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLWithdrawn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"node\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"allowed\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"StakeRPLForAllowed\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"burnRPL\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeETHBonded\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeETHBorrowed\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeETHCollateralisationRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeLastUnstakeTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeLegacyStakedRPL\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeLockedRPL\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeMegapoolETHBonded\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeMegapoolETHBorrowed\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeMegapoolStakedRPL\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeMinimumLegacyRPLStake\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeMinipoolETHBonded\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeMinipoolETHBorrowed\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeRPLStakedTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeStakedRPL\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeUnstakingRPL\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getRPLLockingAllowed\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalLegacyStakedRPL\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalMegapoolStakedRPL\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalStakedRPL\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"lockRPL\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_allowed\",\"type\":\"bool\"}],\"name\":\"setRPLLockingAllowed\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_caller\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_allowed\",\"type\":\"bool\"}],\"name\":\"setStakeRPLForAllowed\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_caller\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_allowed\",\"type\":\"bool\"}],\"name\":\"setStakeRPLForAllowed\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_ethSlashAmount\",\"type\":\"uint256\"}],\"name\":\"slashRPL\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"stakeRPL\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"stakeRPLFor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transferRPL\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"unlockRPL\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"unstakeLegacyRPL\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"unstakeLegacyRPLFor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"unstakeRPL\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"unstakeRPLFor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawRPL\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"withdrawRPLFor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "RocketNodeStaking",
}

// RocketNodeStaking is an auto generated Go binding around an Ethereum contract.
type RocketNodeStaking struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketNodeStaking) GetABI() abi.ABI {
	return c.abi
}

// NewRocketNodeStaking creates a new instance of RocketNodeStaking.
func NewRocketNodeStaking() *RocketNodeStaking {
	parsed, err := RocketNodeStakingMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketNodeStaking{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketNodeStaking) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketNodeStaking *RocketNodeStaking) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackBurnRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa39e96c3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function burnRPL(address _from, uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) PackBurnRPL(from common.Address, amount *big.Int) []byte {
	enc, err := rocketNodeStaking.abi.Pack("burnRPL", from, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBurnRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa39e96c3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function burnRPL(address _from, uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackBurnRPL(from common.Address, amount *big.Int) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("burnRPL", from, amount)
}

// PackGetNodeETHBonded is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xecac6936.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeETHBonded(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeETHBonded(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeETHBonded", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeETHBonded is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xecac6936.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeETHBonded(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeETHBonded(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeETHBonded", nodeAddress)
}

// UnpackGetNodeETHBonded is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xecac6936.
//
// Solidity: function getNodeETHBonded(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeETHBonded(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeETHBonded", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeETHBorrowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x60043fb8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeETHBorrowed(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeETHBorrowed(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeETHBorrowed", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeETHBorrowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x60043fb8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeETHBorrowed(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeETHBorrowed(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeETHBorrowed", nodeAddress)
}

// UnpackGetNodeETHBorrowed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x60043fb8.
//
// Solidity: function getNodeETHBorrowed(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeETHBorrowed(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeETHBorrowed", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeETHCollateralisationRatio is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x97be2143.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeETHCollateralisationRatio(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeETHCollateralisationRatio(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeETHCollateralisationRatio", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeETHCollateralisationRatio is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x97be2143.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeETHCollateralisationRatio(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeETHCollateralisationRatio(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeETHCollateralisationRatio", nodeAddress)
}

// UnpackGetNodeETHCollateralisationRatio is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x97be2143.
//
// Solidity: function getNodeETHCollateralisationRatio(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeETHCollateralisationRatio(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeETHCollateralisationRatio", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeLastUnstakeTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8236f813.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeLastUnstakeTime(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeLastUnstakeTime(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeLastUnstakeTime", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeLastUnstakeTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8236f813.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeLastUnstakeTime(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeLastUnstakeTime(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeLastUnstakeTime", nodeAddress)
}

// UnpackGetNodeLastUnstakeTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8236f813.
//
// Solidity: function getNodeLastUnstakeTime(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeLastUnstakeTime(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeLastUnstakeTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeLegacyStakedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe75942f9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeLegacyStakedRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeLegacyStakedRPL(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeLegacyStakedRPL", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeLegacyStakedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe75942f9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeLegacyStakedRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeLegacyStakedRPL(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeLegacyStakedRPL", nodeAddress)
}

// UnpackGetNodeLegacyStakedRPL is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe75942f9.
//
// Solidity: function getNodeLegacyStakedRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeLegacyStakedRPL(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeLegacyStakedRPL", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeLockedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6cbcf962.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeLockedRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeLockedRPL(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeLockedRPL", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeLockedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6cbcf962.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeLockedRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeLockedRPL(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeLockedRPL", nodeAddress)
}

// UnpackGetNodeLockedRPL is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6cbcf962.
//
// Solidity: function getNodeLockedRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeLockedRPL(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeLockedRPL", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeMegapoolETHBonded is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x45c2e448.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeMegapoolETHBonded(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeMegapoolETHBonded(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeMegapoolETHBonded", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeMegapoolETHBonded is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x45c2e448.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeMegapoolETHBonded(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeMegapoolETHBonded(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeMegapoolETHBonded", nodeAddress)
}

// UnpackGetNodeMegapoolETHBonded is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x45c2e448.
//
// Solidity: function getNodeMegapoolETHBonded(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeMegapoolETHBonded(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeMegapoolETHBonded", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeMegapoolETHBorrowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb770f86e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeMegapoolETHBorrowed(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeMegapoolETHBorrowed(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeMegapoolETHBorrowed", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeMegapoolETHBorrowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb770f86e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeMegapoolETHBorrowed(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeMegapoolETHBorrowed(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeMegapoolETHBorrowed", nodeAddress)
}

// UnpackGetNodeMegapoolETHBorrowed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb770f86e.
//
// Solidity: function getNodeMegapoolETHBorrowed(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeMegapoolETHBorrowed(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeMegapoolETHBorrowed", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeMegapoolStakedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0dd56dfb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeMegapoolStakedRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeMegapoolStakedRPL(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeMegapoolStakedRPL", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeMegapoolStakedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0dd56dfb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeMegapoolStakedRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeMegapoolStakedRPL(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeMegapoolStakedRPL", nodeAddress)
}

// UnpackGetNodeMegapoolStakedRPL is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0dd56dfb.
//
// Solidity: function getNodeMegapoolStakedRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeMegapoolStakedRPL(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeMegapoolStakedRPL", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeMinimumLegacyRPLStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe9e70769.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeMinimumLegacyRPLStake(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeMinimumLegacyRPLStake(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeMinimumLegacyRPLStake", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeMinimumLegacyRPLStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe9e70769.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeMinimumLegacyRPLStake(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeMinimumLegacyRPLStake(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeMinimumLegacyRPLStake", nodeAddress)
}

// UnpackGetNodeMinimumLegacyRPLStake is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe9e70769.
//
// Solidity: function getNodeMinimumLegacyRPLStake(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeMinimumLegacyRPLStake(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeMinimumLegacyRPLStake", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeMinipoolETHBonded is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa4be67df.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeMinipoolETHBonded(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeMinipoolETHBonded(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeMinipoolETHBonded", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeMinipoolETHBonded is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa4be67df.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeMinipoolETHBonded(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeMinipoolETHBonded(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeMinipoolETHBonded", nodeAddress)
}

// UnpackGetNodeMinipoolETHBonded is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa4be67df.
//
// Solidity: function getNodeMinipoolETHBonded(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeMinipoolETHBonded(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeMinipoolETHBonded", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeMinipoolETHBorrowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x479c5047.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeMinipoolETHBorrowed(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeMinipoolETHBorrowed(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeMinipoolETHBorrowed", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeMinipoolETHBorrowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x479c5047.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeMinipoolETHBorrowed(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeMinipoolETHBorrowed(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeMinipoolETHBorrowed", nodeAddress)
}

// UnpackGetNodeMinipoolETHBorrowed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x479c5047.
//
// Solidity: function getNodeMinipoolETHBorrowed(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeMinipoolETHBorrowed(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeMinipoolETHBorrowed", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeRPLStakedTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc0d05dd8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeRPLStakedTime(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeRPLStakedTime(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeRPLStakedTime", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeRPLStakedTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc0d05dd8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeRPLStakedTime(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeRPLStakedTime(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeRPLStakedTime", nodeAddress)
}

// UnpackGetNodeRPLStakedTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc0d05dd8.
//
// Solidity: function getNodeRPLStakedTime(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeRPLStakedTime(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeRPLStakedTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeStakedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x73897be8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeStakedRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeStakedRPL(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeStakedRPL", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeStakedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x73897be8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeStakedRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeStakedRPL(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeStakedRPL", nodeAddress)
}

// UnpackGetNodeStakedRPL is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x73897be8.
//
// Solidity: function getNodeStakedRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeStakedRPL(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeStakedRPL", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeUnstakingRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb51c62ae.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeUnstakingRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetNodeUnstakingRPL(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getNodeUnstakingRPL", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeUnstakingRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb51c62ae.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeUnstakingRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetNodeUnstakingRPL(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getNodeUnstakingRPL", nodeAddress)
}

// UnpackGetNodeUnstakingRPL is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb51c62ae.
//
// Solidity: function getNodeUnstakingRPL(address _nodeAddress) view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetNodeUnstakingRPL(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getNodeUnstakingRPL", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRPLLockingAllowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x641a24d2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRPLLockingAllowed(address _nodeAddress) view returns(bool)
func (rocketNodeStaking *RocketNodeStaking) PackGetRPLLockingAllowed(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("getRPLLockingAllowed", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRPLLockingAllowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x641a24d2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRPLLockingAllowed(address _nodeAddress) view returns(bool)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetRPLLockingAllowed(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getRPLLockingAllowed", nodeAddress)
}

// UnpackGetRPLLockingAllowed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x641a24d2.
//
// Solidity: function getRPLLockingAllowed(address _nodeAddress) view returns(bool)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetRPLLockingAllowed(data []byte) (bool, error) {
	out, err := rocketNodeStaking.abi.Unpack("getRPLLockingAllowed", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetTotalLegacyStakedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x68325022.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTotalLegacyStakedRPL() view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetTotalLegacyStakedRPL() []byte {
	enc, err := rocketNodeStaking.abi.Pack("getTotalLegacyStakedRPL")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTotalLegacyStakedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x68325022.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTotalLegacyStakedRPL() view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetTotalLegacyStakedRPL() ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getTotalLegacyStakedRPL")
}

// UnpackGetTotalLegacyStakedRPL is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x68325022.
//
// Solidity: function getTotalLegacyStakedRPL() view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetTotalLegacyStakedRPL(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getTotalLegacyStakedRPL", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetTotalMegapoolStakedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x978fe3ed.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTotalMegapoolStakedRPL() view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetTotalMegapoolStakedRPL() []byte {
	enc, err := rocketNodeStaking.abi.Pack("getTotalMegapoolStakedRPL")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTotalMegapoolStakedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x978fe3ed.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTotalMegapoolStakedRPL() view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetTotalMegapoolStakedRPL() ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getTotalMegapoolStakedRPL")
}

// UnpackGetTotalMegapoolStakedRPL is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x978fe3ed.
//
// Solidity: function getTotalMegapoolStakedRPL() view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetTotalMegapoolStakedRPL(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getTotalMegapoolStakedRPL", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetTotalStakedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb018c7d3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTotalStakedRPL() view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) PackGetTotalStakedRPL() []byte {
	enc, err := rocketNodeStaking.abi.Pack("getTotalStakedRPL")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTotalStakedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb018c7d3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTotalStakedRPL() view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) TryPackGetTotalStakedRPL() ([]byte, error) {
	return rocketNodeStaking.abi.Pack("getTotalStakedRPL")
}

// UnpackGetTotalStakedRPL is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb018c7d3.
//
// Solidity: function getTotalStakedRPL() view returns(uint256)
func (rocketNodeStaking *RocketNodeStaking) UnpackGetTotalStakedRPL(data []byte) (*big.Int, error) {
	out, err := rocketNodeStaking.abi.Unpack("getTotalStakedRPL", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackLockRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc601bf78.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function lockRPL(address _nodeAddress, uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) PackLockRPL(nodeAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketNodeStaking.abi.Pack("lockRPL", nodeAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLockRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc601bf78.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function lockRPL(address _nodeAddress, uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackLockRPL(nodeAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("lockRPL", nodeAddress, amount)
}

// PackSetRPLLockingAllowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x194c63d8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setRPLLockingAllowed(address _nodeAddress, bool _allowed) returns()
func (rocketNodeStaking *RocketNodeStaking) PackSetRPLLockingAllowed(nodeAddress common.Address, allowed bool) []byte {
	enc, err := rocketNodeStaking.abi.Pack("setRPLLockingAllowed", nodeAddress, allowed)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetRPLLockingAllowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x194c63d8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setRPLLockingAllowed(address _nodeAddress, bool _allowed) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackSetRPLLockingAllowed(nodeAddress common.Address, allowed bool) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("setRPLLockingAllowed", nodeAddress, allowed)
}

// PackSetStakeRPLForAllowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x088903a4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setStakeRPLForAllowed(address _caller, bool _allowed) returns()
func (rocketNodeStaking *RocketNodeStaking) PackSetStakeRPLForAllowed(caller common.Address, allowed bool) []byte {
	enc, err := rocketNodeStaking.abi.Pack("setStakeRPLForAllowed", caller, allowed)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetStakeRPLForAllowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x088903a4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setStakeRPLForAllowed(address _caller, bool _allowed) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackSetStakeRPLForAllowed(caller common.Address, allowed bool) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("setStakeRPLForAllowed", caller, allowed)
}

// PackSetNodeStakeRPLForAllowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3d65c1fa.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setStakeRPLForAllowed(address _nodeAddress, address _caller, bool _allowed) returns()
func (rocketNodeStaking *RocketNodeStaking) PackSetNodeStakeRPLForAllowed(nodeAddress common.Address, caller common.Address, allowed bool) []byte {
	enc, err := rocketNodeStaking.abi.Pack("setStakeRPLForAllowed0", nodeAddress, caller, allowed)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetNodeStakeRPLForAllowed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3d65c1fa.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setStakeRPLForAllowed(address _nodeAddress, address _caller, bool _allowed) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackSetNodeStakeRPLForAllowed(nodeAddress common.Address, caller common.Address, allowed bool) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("setStakeRPLForAllowed0", nodeAddress, caller, allowed)
}

// PackSlashRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x245395a6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function slashRPL(address _nodeAddress, uint256 _ethSlashAmount) returns()
func (rocketNodeStaking *RocketNodeStaking) PackSlashRPL(nodeAddress common.Address, ethSlashAmount *big.Int) []byte {
	enc, err := rocketNodeStaking.abi.Pack("slashRPL", nodeAddress, ethSlashAmount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSlashRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x245395a6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function slashRPL(address _nodeAddress, uint256 _ethSlashAmount) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackSlashRPL(nodeAddress common.Address, ethSlashAmount *big.Int) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("slashRPL", nodeAddress, ethSlashAmount)
}

// PackStakeRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3e200d4b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function stakeRPL(uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) PackStakeRPL(amount *big.Int) []byte {
	enc, err := rocketNodeStaking.abi.Pack("stakeRPL", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackStakeRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3e200d4b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function stakeRPL(uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackStakeRPL(amount *big.Int) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("stakeRPL", amount)
}

// PackStakeRPLFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcb1c8321.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function stakeRPLFor(address _nodeAddress, uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) PackStakeRPLFor(nodeAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketNodeStaking.abi.Pack("stakeRPLFor", nodeAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackStakeRPLFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcb1c8321.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function stakeRPLFor(address _nodeAddress, uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackStakeRPLFor(nodeAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("stakeRPLFor", nodeAddress, amount)
}

// PackTransferRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x10b63749.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transferRPL(address _from, address _to, uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) PackTransferRPL(from common.Address, to common.Address, amount *big.Int) []byte {
	enc, err := rocketNodeStaking.abi.Pack("transferRPL", from, to, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransferRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x10b63749.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transferRPL(address _from, address _to, uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackTransferRPL(from common.Address, to common.Address, amount *big.Int) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("transferRPL", from, to, amount)
}

// PackUnlockRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2c177a53.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function unlockRPL(address _nodeAddress, uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) PackUnlockRPL(nodeAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketNodeStaking.abi.Pack("unlockRPL", nodeAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUnlockRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2c177a53.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function unlockRPL(address _nodeAddress, uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackUnlockRPL(nodeAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("unlockRPL", nodeAddress, amount)
}

// PackUnstakeLegacyRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa06286bf.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function unstakeLegacyRPL(uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) PackUnstakeLegacyRPL(amount *big.Int) []byte {
	enc, err := rocketNodeStaking.abi.Pack("unstakeLegacyRPL", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUnstakeLegacyRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa06286bf.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function unstakeLegacyRPL(uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackUnstakeLegacyRPL(amount *big.Int) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("unstakeLegacyRPL", amount)
}

// PackUnstakeLegacyRPLFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd35e8c83.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function unstakeLegacyRPLFor(address _nodeAddress, uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) PackUnstakeLegacyRPLFor(nodeAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketNodeStaking.abi.Pack("unstakeLegacyRPLFor", nodeAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUnstakeLegacyRPLFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd35e8c83.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function unstakeLegacyRPLFor(address _nodeAddress, uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackUnstakeLegacyRPLFor(nodeAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("unstakeLegacyRPLFor", nodeAddress, amount)
}

// PackUnstakeRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xed2fde70.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function unstakeRPL(uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) PackUnstakeRPL(amount *big.Int) []byte {
	enc, err := rocketNodeStaking.abi.Pack("unstakeRPL", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUnstakeRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xed2fde70.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function unstakeRPL(uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackUnstakeRPL(amount *big.Int) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("unstakeRPL", amount)
}

// PackUnstakeRPLFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf4410be4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function unstakeRPLFor(address _nodeAddress, uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) PackUnstakeRPLFor(nodeAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketNodeStaking.abi.Pack("unstakeRPLFor", nodeAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUnstakeRPLFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf4410be4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function unstakeRPLFor(address _nodeAddress, uint256 _amount) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackUnstakeRPLFor(nodeAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("unstakeRPLFor", nodeAddress, amount)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketNodeStaking *RocketNodeStaking) PackVersion() []byte {
	enc, err := rocketNodeStaking.abi.Pack("version")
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
func (rocketNodeStaking *RocketNodeStaking) TryPackVersion() ([]byte, error) {
	return rocketNodeStaking.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketNodeStaking *RocketNodeStaking) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketNodeStaking.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackWithdrawRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x33621a76.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdrawRPL() returns()
func (rocketNodeStaking *RocketNodeStaking) PackWithdrawRPL() []byte {
	enc, err := rocketNodeStaking.abi.Pack("withdrawRPL")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdrawRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x33621a76.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdrawRPL() returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackWithdrawRPL() ([]byte, error) {
	return rocketNodeStaking.abi.Pack("withdrawRPL")
}

// PackWithdrawRPLFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54e8ca0a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdrawRPLFor(address _nodeAddress) returns()
func (rocketNodeStaking *RocketNodeStaking) PackWithdrawRPLFor(nodeAddress common.Address) []byte {
	enc, err := rocketNodeStaking.abi.Pack("withdrawRPLFor", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdrawRPLFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54e8ca0a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdrawRPLFor(address _nodeAddress) returns()
func (rocketNodeStaking *RocketNodeStaking) TryPackWithdrawRPLFor(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeStaking.abi.Pack("withdrawRPLFor", nodeAddress)
}

// RocketNodeStakingRPLBurned represents a RPLBurned event raised by the RocketNodeStaking contract.
type RocketNodeStakingRPLBurned struct {
	From   common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketNodeStakingRPLBurnedEventName = "RPLBurned"

// ContractEventName returns the user-defined event name.
func (RocketNodeStakingRPLBurned) ContractEventName() string {
	return RocketNodeStakingRPLBurnedEventName
}

// UnpackRPLBurnedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLBurned(address indexed from, uint256 amount, uint256 time)
func (rocketNodeStaking *RocketNodeStaking) UnpackRPLBurnedEvent(log *types.Log) (*RocketNodeStakingRPLBurned, error) {
	event := "RPLBurned"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeStaking.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeStakingRPLBurned)
	if len(log.Data) > 0 {
		if err := rocketNodeStaking.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeStaking.abi.Events[event].Inputs {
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

// RocketNodeStakingRPLLegacyUnstaked represents a RPLLegacyUnstaked event raised by the RocketNodeStaking contract.
type RocketNodeStakingRPLLegacyUnstaked struct {
	To     common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketNodeStakingRPLLegacyUnstakedEventName = "RPLLegacyUnstaked"

// ContractEventName returns the user-defined event name.
func (RocketNodeStakingRPLLegacyUnstaked) ContractEventName() string {
	return RocketNodeStakingRPLLegacyUnstakedEventName
}

// UnpackRPLLegacyUnstakedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLLegacyUnstaked(address indexed to, uint256 amount, uint256 time)
func (rocketNodeStaking *RocketNodeStaking) UnpackRPLLegacyUnstakedEvent(log *types.Log) (*RocketNodeStakingRPLLegacyUnstaked, error) {
	event := "RPLLegacyUnstaked"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeStaking.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeStakingRPLLegacyUnstaked)
	if len(log.Data) > 0 {
		if err := rocketNodeStaking.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeStaking.abi.Events[event].Inputs {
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

// RocketNodeStakingRPLLocked represents a RPLLocked event raised by the RocketNodeStaking contract.
type RocketNodeStakingRPLLocked struct {
	From   common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketNodeStakingRPLLockedEventName = "RPLLocked"

// ContractEventName returns the user-defined event name.
func (RocketNodeStakingRPLLocked) ContractEventName() string {
	return RocketNodeStakingRPLLockedEventName
}

// UnpackRPLLockedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLLocked(address indexed from, uint256 amount, uint256 time)
func (rocketNodeStaking *RocketNodeStaking) UnpackRPLLockedEvent(log *types.Log) (*RocketNodeStakingRPLLocked, error) {
	event := "RPLLocked"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeStaking.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeStakingRPLLocked)
	if len(log.Data) > 0 {
		if err := rocketNodeStaking.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeStaking.abi.Events[event].Inputs {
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

// RocketNodeStakingRPLLockingAllowed represents a RPLLockingAllowed event raised by the RocketNodeStaking contract.
type RocketNodeStakingRPLLockingAllowed struct {
	Node    common.Address
	Allowed bool
	Time    *big.Int
	Raw     *types.Log // Blockchain specific contextual infos
}

const RocketNodeStakingRPLLockingAllowedEventName = "RPLLockingAllowed"

// ContractEventName returns the user-defined event name.
func (RocketNodeStakingRPLLockingAllowed) ContractEventName() string {
	return RocketNodeStakingRPLLockingAllowedEventName
}

// UnpackRPLLockingAllowedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLLockingAllowed(address indexed node, bool allowed, uint256 time)
func (rocketNodeStaking *RocketNodeStaking) UnpackRPLLockingAllowedEvent(log *types.Log) (*RocketNodeStakingRPLLockingAllowed, error) {
	event := "RPLLockingAllowed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeStaking.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeStakingRPLLockingAllowed)
	if len(log.Data) > 0 {
		if err := rocketNodeStaking.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeStaking.abi.Events[event].Inputs {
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

// RocketNodeStakingRPLSlashed represents a RPLSlashed event raised by the RocketNodeStaking contract.
type RocketNodeStakingRPLSlashed struct {
	Node     common.Address
	Amount   *big.Int
	EthValue *big.Int
	Time     *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const RocketNodeStakingRPLSlashedEventName = "RPLSlashed"

// ContractEventName returns the user-defined event name.
func (RocketNodeStakingRPLSlashed) ContractEventName() string {
	return RocketNodeStakingRPLSlashedEventName
}

// UnpackRPLSlashedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLSlashed(address indexed node, uint256 amount, uint256 ethValue, uint256 time)
func (rocketNodeStaking *RocketNodeStaking) UnpackRPLSlashedEvent(log *types.Log) (*RocketNodeStakingRPLSlashed, error) {
	event := "RPLSlashed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeStaking.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeStakingRPLSlashed)
	if len(log.Data) > 0 {
		if err := rocketNodeStaking.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeStaking.abi.Events[event].Inputs {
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

// RocketNodeStakingRPLStaked represents a RPLStaked event raised by the RocketNodeStaking contract.
type RocketNodeStakingRPLStaked struct {
	Node   common.Address
	From   common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketNodeStakingRPLStakedEventName = "RPLStaked"

// ContractEventName returns the user-defined event name.
func (RocketNodeStakingRPLStaked) ContractEventName() string {
	return RocketNodeStakingRPLStakedEventName
}

// UnpackRPLStakedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLStaked(address indexed node, address from, uint256 amount, uint256 time)
func (rocketNodeStaking *RocketNodeStaking) UnpackRPLStakedEvent(log *types.Log) (*RocketNodeStakingRPLStaked, error) {
	event := "RPLStaked"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeStaking.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeStakingRPLStaked)
	if len(log.Data) > 0 {
		if err := rocketNodeStaking.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeStaking.abi.Events[event].Inputs {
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

// RocketNodeStakingRPLStaked0 represents a RPLStaked0 event raised by the RocketNodeStaking contract.
type RocketNodeStakingRPLStaked0 struct {
	From   common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketNodeStakingRPLStaked0EventName = "RPLStaked0"

// ContractEventName returns the user-defined event name.
func (RocketNodeStakingRPLStaked0) ContractEventName() string {
	return RocketNodeStakingRPLStaked0EventName
}

// UnpackRPLStaked0Event is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLStaked(address indexed from, uint256 amount, uint256 time)
func (rocketNodeStaking *RocketNodeStaking) UnpackRPLStaked0Event(log *types.Log) (*RocketNodeStakingRPLStaked0, error) {
	event := "RPLStaked0"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeStaking.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeStakingRPLStaked0)
	if len(log.Data) > 0 {
		if err := rocketNodeStaking.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeStaking.abi.Events[event].Inputs {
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

// RocketNodeStakingRPLTransferred represents a RPLTransferred event raised by the RocketNodeStaking contract.
type RocketNodeStakingRPLTransferred struct {
	From   common.Address
	To     common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketNodeStakingRPLTransferredEventName = "RPLTransferred"

// ContractEventName returns the user-defined event name.
func (RocketNodeStakingRPLTransferred) ContractEventName() string {
	return RocketNodeStakingRPLTransferredEventName
}

// UnpackRPLTransferredEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLTransferred(address indexed from, address indexed to, uint256 amount, uint256 time)
func (rocketNodeStaking *RocketNodeStaking) UnpackRPLTransferredEvent(log *types.Log) (*RocketNodeStakingRPLTransferred, error) {
	event := "RPLTransferred"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeStaking.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeStakingRPLTransferred)
	if len(log.Data) > 0 {
		if err := rocketNodeStaking.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeStaking.abi.Events[event].Inputs {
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

// RocketNodeStakingRPLUnlocked represents a RPLUnlocked event raised by the RocketNodeStaking contract.
type RocketNodeStakingRPLUnlocked struct {
	From   common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketNodeStakingRPLUnlockedEventName = "RPLUnlocked"

// ContractEventName returns the user-defined event name.
func (RocketNodeStakingRPLUnlocked) ContractEventName() string {
	return RocketNodeStakingRPLUnlockedEventName
}

// UnpackRPLUnlockedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLUnlocked(address indexed from, uint256 amount, uint256 time)
func (rocketNodeStaking *RocketNodeStaking) UnpackRPLUnlockedEvent(log *types.Log) (*RocketNodeStakingRPLUnlocked, error) {
	event := "RPLUnlocked"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeStaking.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeStakingRPLUnlocked)
	if len(log.Data) > 0 {
		if err := rocketNodeStaking.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeStaking.abi.Events[event].Inputs {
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

// RocketNodeStakingRPLUnstaked represents a RPLUnstaked event raised by the RocketNodeStaking contract.
type RocketNodeStakingRPLUnstaked struct {
	From   common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketNodeStakingRPLUnstakedEventName = "RPLUnstaked"

// ContractEventName returns the user-defined event name.
func (RocketNodeStakingRPLUnstaked) ContractEventName() string {
	return RocketNodeStakingRPLUnstakedEventName
}

// UnpackRPLUnstakedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLUnstaked(address indexed from, uint256 amount, uint256 time)
func (rocketNodeStaking *RocketNodeStaking) UnpackRPLUnstakedEvent(log *types.Log) (*RocketNodeStakingRPLUnstaked, error) {
	event := "RPLUnstaked"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeStaking.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeStakingRPLUnstaked)
	if len(log.Data) > 0 {
		if err := rocketNodeStaking.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeStaking.abi.Events[event].Inputs {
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

// RocketNodeStakingRPLWithdrawn represents a RPLWithdrawn event raised by the RocketNodeStaking contract.
type RocketNodeStakingRPLWithdrawn struct {
	To     common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketNodeStakingRPLWithdrawnEventName = "RPLWithdrawn"

// ContractEventName returns the user-defined event name.
func (RocketNodeStakingRPLWithdrawn) ContractEventName() string {
	return RocketNodeStakingRPLWithdrawnEventName
}

// UnpackRPLWithdrawnEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLWithdrawn(address indexed to, uint256 amount, uint256 time)
func (rocketNodeStaking *RocketNodeStaking) UnpackRPLWithdrawnEvent(log *types.Log) (*RocketNodeStakingRPLWithdrawn, error) {
	event := "RPLWithdrawn"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeStaking.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeStakingRPLWithdrawn)
	if len(log.Data) > 0 {
		if err := rocketNodeStaking.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeStaking.abi.Events[event].Inputs {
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

// RocketNodeStakingStakeRPLForAllowed represents a StakeRPLForAllowed event raised by the RocketNodeStaking contract.
type RocketNodeStakingStakeRPLForAllowed struct {
	Node    common.Address
	Caller  common.Address
	Allowed bool
	Time    *big.Int
	Raw     *types.Log // Blockchain specific contextual infos
}

const RocketNodeStakingStakeRPLForAllowedEventName = "StakeRPLForAllowed"

// ContractEventName returns the user-defined event name.
func (RocketNodeStakingStakeRPLForAllowed) ContractEventName() string {
	return RocketNodeStakingStakeRPLForAllowedEventName
}

// UnpackStakeRPLForAllowedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event StakeRPLForAllowed(address indexed node, address indexed caller, bool allowed, uint256 time)
func (rocketNodeStaking *RocketNodeStaking) UnpackStakeRPLForAllowedEvent(log *types.Log) (*RocketNodeStakingStakeRPLForAllowed, error) {
	event := "StakeRPLForAllowed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeStaking.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeStakingStakeRPLForAllowed)
	if len(log.Data) > 0 {
		if err := rocketNodeStaking.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeStaking.abi.Events[event].Inputs {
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
