// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaoprotocolsettingsnetwork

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

// RocketDAOProtocolSettingsNetworkMetaData contains all meta data concerning the RocketDAOProtocolSettingsNetwork contract.
var RocketDAOProtocolSettingsNetworkMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"getAllowListedControllers\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getEffectiveNodeShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getEffectiveVoterShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMaxNodeShareSecurityCouncilAdder\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMaxRethDelta\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMaximumNodeFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMinimumNodeFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeConsensusThreshold\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeFeeDemandRange\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodePenaltyThreshold\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeShareSecurityCouncilAdder\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPerPenaltyRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getProtocolDAOShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRethCommission\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRethDepositDelay\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingAddressList\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingBool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"}],\"name\":\"getSettingUint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSubmitBalancesEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSubmitBalancesFrequency\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSubmitPricesEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSubmitPricesFrequency\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSubmitRewardsEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTargetNodeFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTargetRethCollateralRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVoterShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"isAllowListedController\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setNodeCommissionShare\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setNodeShareSecurityCouncilAdder\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setProtocolDAOShare\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_value\",\"type\":\"address\"}],\"name\":\"setSettingAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"address[]\",\"name\":\"_value\",\"type\":\"address[]\"}],\"name\":\"setSettingAddressList\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"bool\",\"name\":\"_value\",\"type\":\"bool\"}],\"name\":\"setSettingBool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_settingPath\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setSettingUint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"setVoterShare\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAOProtocolSettingsNetwork",
}

// RocketDAOProtocolSettingsNetwork is an auto generated Go binding around an Ethereum contract.
type RocketDAOProtocolSettingsNetwork struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOProtocolSettingsNetwork) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOProtocolSettingsNetwork creates a new instance of RocketDAOProtocolSettingsNetwork.
func NewRocketDAOProtocolSettingsNetwork() *RocketDAOProtocolSettingsNetwork {
	parsed, err := RocketDAOProtocolSettingsNetworkMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOProtocolSettingsNetwork{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOProtocolSettingsNetwork) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetAllowListedControllers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x81c210e0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getAllowListedControllers() view returns(address[])
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetAllowListedControllers() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getAllowListedControllers")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetAllowListedControllers is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x81c210e0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getAllowListedControllers() view returns(address[])
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetAllowListedControllers() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getAllowListedControllers")
}

// UnpackGetAllowListedControllers is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x81c210e0.
//
// Solidity: function getAllowListedControllers() view returns(address[])
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetAllowListedControllers(data []byte) ([]common.Address, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getAllowListedControllers", data)
	if err != nil {
		return *new([]common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	return out0, nil
}

// PackGetEffectiveNodeShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8f42733e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getEffectiveNodeShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetEffectiveNodeShare() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getEffectiveNodeShare")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetEffectiveNodeShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8f42733e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getEffectiveNodeShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetEffectiveNodeShare() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getEffectiveNodeShare")
}

// UnpackGetEffectiveNodeShare is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8f42733e.
//
// Solidity: function getEffectiveNodeShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetEffectiveNodeShare(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getEffectiveNodeShare", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetEffectiveVoterShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6dc71279.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getEffectiveVoterShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetEffectiveVoterShare() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getEffectiveVoterShare")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetEffectiveVoterShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6dc71279.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getEffectiveVoterShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetEffectiveVoterShare() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getEffectiveVoterShare")
}

// UnpackGetEffectiveVoterShare is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6dc71279.
//
// Solidity: function getEffectiveVoterShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetEffectiveVoterShare(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getEffectiveVoterShare", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMaxNodeShareSecurityCouncilAdder is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa32314d3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMaxNodeShareSecurityCouncilAdder() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetMaxNodeShareSecurityCouncilAdder() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getMaxNodeShareSecurityCouncilAdder")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMaxNodeShareSecurityCouncilAdder is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa32314d3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMaxNodeShareSecurityCouncilAdder() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetMaxNodeShareSecurityCouncilAdder() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getMaxNodeShareSecurityCouncilAdder")
}

// UnpackGetMaxNodeShareSecurityCouncilAdder is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa32314d3.
//
// Solidity: function getMaxNodeShareSecurityCouncilAdder() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetMaxNodeShareSecurityCouncilAdder(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getMaxNodeShareSecurityCouncilAdder", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMaxRethDelta is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdfb9a9db.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMaxRethDelta() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetMaxRethDelta() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getMaxRethDelta")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMaxRethDelta is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdfb9a9db.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMaxRethDelta() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetMaxRethDelta() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getMaxRethDelta")
}

// UnpackGetMaxRethDelta is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdfb9a9db.
//
// Solidity: function getMaxRethDelta() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetMaxRethDelta(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getMaxRethDelta", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMaximumNodeFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf3d4149c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMaximumNodeFee() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetMaximumNodeFee() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getMaximumNodeFee")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMaximumNodeFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf3d4149c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMaximumNodeFee() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetMaximumNodeFee() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getMaximumNodeFee")
}

// UnpackGetMaximumNodeFee is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf3d4149c.
//
// Solidity: function getMaximumNodeFee() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetMaximumNodeFee(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getMaximumNodeFee", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMinimumNodeFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xadd7a12d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMinimumNodeFee() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetMinimumNodeFee() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getMinimumNodeFee")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMinimumNodeFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xadd7a12d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMinimumNodeFee() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetMinimumNodeFee() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getMinimumNodeFee")
}

// UnpackGetMinimumNodeFee is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xadd7a12d.
//
// Solidity: function getMinimumNodeFee() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetMinimumNodeFee(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getMinimumNodeFee", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeConsensusThreshold is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1f66e8ed.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeConsensusThreshold() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetNodeConsensusThreshold() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getNodeConsensusThreshold")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeConsensusThreshold is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1f66e8ed.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeConsensusThreshold() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetNodeConsensusThreshold() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getNodeConsensusThreshold")
}

// UnpackGetNodeConsensusThreshold is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1f66e8ed.
//
// Solidity: function getNodeConsensusThreshold() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetNodeConsensusThreshold(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getNodeConsensusThreshold", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeFeeDemandRange is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xac93f57f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeFeeDemandRange() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetNodeFeeDemandRange() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getNodeFeeDemandRange")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeFeeDemandRange is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xac93f57f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeFeeDemandRange() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetNodeFeeDemandRange() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getNodeFeeDemandRange")
}

// UnpackGetNodeFeeDemandRange is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xac93f57f.
//
// Solidity: function getNodeFeeDemandRange() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetNodeFeeDemandRange(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getNodeFeeDemandRange", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodePenaltyThreshold is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x58485df6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodePenaltyThreshold() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetNodePenaltyThreshold() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getNodePenaltyThreshold")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodePenaltyThreshold is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x58485df6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodePenaltyThreshold() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetNodePenaltyThreshold() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getNodePenaltyThreshold")
}

// UnpackGetNodePenaltyThreshold is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x58485df6.
//
// Solidity: function getNodePenaltyThreshold() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetNodePenaltyThreshold(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getNodePenaltyThreshold", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x372d054b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetNodeShare() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getNodeShare")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x372d054b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetNodeShare() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getNodeShare")
}

// UnpackGetNodeShare is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x372d054b.
//
// Solidity: function getNodeShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetNodeShare(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getNodeShare", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeShareSecurityCouncilAdder is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x63c7eff3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeShareSecurityCouncilAdder() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetNodeShareSecurityCouncilAdder() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getNodeShareSecurityCouncilAdder")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeShareSecurityCouncilAdder is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x63c7eff3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeShareSecurityCouncilAdder() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetNodeShareSecurityCouncilAdder() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getNodeShareSecurityCouncilAdder")
}

// UnpackGetNodeShareSecurityCouncilAdder is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x63c7eff3.
//
// Solidity: function getNodeShareSecurityCouncilAdder() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetNodeShareSecurityCouncilAdder(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getNodeShareSecurityCouncilAdder", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPerPenaltyRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x97fa4f40.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPerPenaltyRate() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetPerPenaltyRate() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getPerPenaltyRate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPerPenaltyRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x97fa4f40.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPerPenaltyRate() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetPerPenaltyRate() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getPerPenaltyRate")
}

// UnpackGetPerPenaltyRate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x97fa4f40.
//
// Solidity: function getPerPenaltyRate() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetPerPenaltyRate(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getPerPenaltyRate", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetProtocolDAOShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbe81ac08.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getProtocolDAOShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetProtocolDAOShare() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getProtocolDAOShare")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetProtocolDAOShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbe81ac08.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getProtocolDAOShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetProtocolDAOShare() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getProtocolDAOShare")
}

// UnpackGetProtocolDAOShare is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xbe81ac08.
//
// Solidity: function getProtocolDAOShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetProtocolDAOShare(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getProtocolDAOShare", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRethCommission is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7638f374.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRethCommission() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetRethCommission() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getRethCommission")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRethCommission is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7638f374.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRethCommission() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetRethCommission() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getRethCommission")
}

// UnpackGetRethCommission is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7638f374.
//
// Solidity: function getRethCommission() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetRethCommission(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getRethCommission", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRethDepositDelay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcecaef21.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRethDepositDelay() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetRethDepositDelay() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getRethDepositDelay")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRethDepositDelay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcecaef21.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRethDepositDelay() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetRethDepositDelay() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getRethDepositDelay")
}

// UnpackGetRethDepositDelay is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xcecaef21.
//
// Solidity: function getRethDepositDelay() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetRethDepositDelay(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getRethDepositDelay", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1386a244.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSettingAddress(string _settingPath) view returns(address)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetSettingAddress(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getSettingAddress", settingPath)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1386a244.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSettingAddress(string _settingPath) view returns(address)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetSettingAddress(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getSettingAddress", settingPath)
}

// UnpackGetSettingAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1386a244.
//
// Solidity: function getSettingAddress(string _settingPath) view returns(address)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetSettingAddress(data []byte) (common.Address, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getSettingAddress", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x232c187a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSettingAddressList(string _settingPath) view returns(address[])
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetSettingAddressList(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getSettingAddressList", settingPath)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x232c187a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSettingAddressList(string _settingPath) view returns(address[])
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetSettingAddressList(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getSettingAddressList", settingPath)
}

// UnpackGetSettingAddressList is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x232c187a.
//
// Solidity: function getSettingAddressList(string _settingPath) view returns(address[])
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetSettingAddressList(data []byte) ([]common.Address, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getSettingAddressList", data)
	if err != nil {
		return *new([]common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	return out0, nil
}

// PackGetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1bfcc24e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetSettingBool(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getSettingBool", settingPath)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1bfcc24e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetSettingBool(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getSettingBool", settingPath)
}

// UnpackGetSettingBool is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1bfcc24e.
//
// Solidity: function getSettingBool(string _settingPath) view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetSettingBool(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getSettingBool", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc56710ff.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetSettingUint(settingPath string) []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getSettingUint", settingPath)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc56710ff.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetSettingUint(settingPath string) ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getSettingUint", settingPath)
}

// UnpackGetSettingUint is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc56710ff.
//
// Solidity: function getSettingUint(string _settingPath) view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetSettingUint(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getSettingUint", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetSubmitBalancesEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfcdb60db.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSubmitBalancesEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetSubmitBalancesEnabled() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getSubmitBalancesEnabled")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSubmitBalancesEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfcdb60db.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSubmitBalancesEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetSubmitBalancesEnabled() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getSubmitBalancesEnabled")
}

// UnpackGetSubmitBalancesEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfcdb60db.
//
// Solidity: function getSubmitBalancesEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetSubmitBalancesEnabled(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getSubmitBalancesEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetSubmitBalancesFrequency is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1d5e50ea.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSubmitBalancesFrequency() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetSubmitBalancesFrequency() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getSubmitBalancesFrequency")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSubmitBalancesFrequency is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1d5e50ea.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSubmitBalancesFrequency() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetSubmitBalancesFrequency() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getSubmitBalancesFrequency")
}

// UnpackGetSubmitBalancesFrequency is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1d5e50ea.
//
// Solidity: function getSubmitBalancesFrequency() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetSubmitBalancesFrequency(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getSubmitBalancesFrequency", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetSubmitPricesEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd7c8953c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSubmitPricesEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetSubmitPricesEnabled() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getSubmitPricesEnabled")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSubmitPricesEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd7c8953c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSubmitPricesEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetSubmitPricesEnabled() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getSubmitPricesEnabled")
}

// UnpackGetSubmitPricesEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd7c8953c.
//
// Solidity: function getSubmitPricesEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetSubmitPricesEnabled(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getSubmitPricesEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetSubmitPricesFrequency is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x31607418.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSubmitPricesFrequency() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetSubmitPricesFrequency() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getSubmitPricesFrequency")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSubmitPricesFrequency is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x31607418.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSubmitPricesFrequency() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetSubmitPricesFrequency() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getSubmitPricesFrequency")
}

// UnpackGetSubmitPricesFrequency is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x31607418.
//
// Solidity: function getSubmitPricesFrequency() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetSubmitPricesFrequency(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getSubmitPricesFrequency", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetSubmitRewardsEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x63ed62da.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSubmitRewardsEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetSubmitRewardsEnabled() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getSubmitRewardsEnabled")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSubmitRewardsEnabled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x63ed62da.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSubmitRewardsEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetSubmitRewardsEnabled() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getSubmitRewardsEnabled")
}

// UnpackGetSubmitRewardsEnabled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x63ed62da.
//
// Solidity: function getSubmitRewardsEnabled() view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetSubmitRewardsEnabled(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getSubmitRewardsEnabled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetTargetNodeFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa03eec10.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTargetNodeFee() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetTargetNodeFee() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getTargetNodeFee")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTargetNodeFee is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa03eec10.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTargetNodeFee() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetTargetNodeFee() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getTargetNodeFee")
}

// UnpackGetTargetNodeFee is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa03eec10.
//
// Solidity: function getTargetNodeFee() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetTargetNodeFee(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getTargetNodeFee", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetTargetRethCollateralRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2876713.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTargetRethCollateralRate() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetTargetRethCollateralRate() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getTargetRethCollateralRate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTargetRethCollateralRate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2876713.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTargetRethCollateralRate() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetTargetRethCollateralRate() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getTargetRethCollateralRate")
}

// UnpackGetTargetRethCollateralRate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe2876713.
//
// Solidity: function getTargetRethCollateralRate() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetTargetRethCollateralRate(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getTargetRethCollateralRate", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVoterShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9f12e7d4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVoterShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackGetVoterShare() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("getVoterShare")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVoterShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9f12e7d4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVoterShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackGetVoterShare() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("getVoterShare")
}

// UnpackGetVoterShare is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9f12e7d4.
//
// Solidity: function getVoterShare() view returns(uint256)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackGetVoterShare(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("getVoterShare", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackIsAllowListedController is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x35002bcf.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isAllowListedController(address _address) view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackIsAllowListedController(address common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("isAllowListedController", address)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsAllowListedController is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x35002bcf.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isAllowListedController(address _address) view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackIsAllowListedController(address common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("isAllowListedController", address)
}

// UnpackIsAllowListedController is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x35002bcf.
//
// Solidity: function isAllowListedController(address _address) view returns(bool)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackIsAllowListedController(data []byte) (bool, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("isAllowListedController", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackSetNodeCommissionShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc8f2e98b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setNodeCommissionShare(uint256 _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackSetNodeCommissionShare(value *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("setNodeCommissionShare", value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetNodeCommissionShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc8f2e98b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setNodeCommissionShare(uint256 _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackSetNodeCommissionShare(value *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("setNodeCommissionShare", value)
}

// PackSetNodeShareSecurityCouncilAdder is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2d511b3b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setNodeShareSecurityCouncilAdder(uint256 _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackSetNodeShareSecurityCouncilAdder(value *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("setNodeShareSecurityCouncilAdder", value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetNodeShareSecurityCouncilAdder is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2d511b3b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setNodeShareSecurityCouncilAdder(uint256 _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackSetNodeShareSecurityCouncilAdder(value *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("setNodeShareSecurityCouncilAdder", value)
}

// PackSetProtocolDAOShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2f043149.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setProtocolDAOShare(uint256 _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackSetProtocolDAOShare(value *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("setProtocolDAOShare", value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetProtocolDAOShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2f043149.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setProtocolDAOShare(uint256 _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackSetProtocolDAOShare(value *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("setProtocolDAOShare", value)
}

// PackSetSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd6cd921e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingAddress(string _settingPath, address _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackSetSettingAddress(settingPath string, value common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("setSettingAddress", settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetSettingAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd6cd921e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setSettingAddress(string _settingPath, address _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackSetSettingAddress(settingPath string, value common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("setSettingAddress", settingPath, value)
}

// PackSetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1826005.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingAddressList(string _settingPath, address[] _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackSetSettingAddressList(settingPath string, value []common.Address) []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("setSettingAddressList", settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetSettingAddressList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc1826005.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setSettingAddressList(string _settingPath, address[] _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackSetSettingAddressList(settingPath string, value []common.Address) ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("setSettingAddressList", settingPath, value)
}

// PackSetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a57d018.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingBool(string _settingPath, bool _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackSetSettingBool(settingPath string, value bool) []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("setSettingBool", settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetSettingBool is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a57d018.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setSettingBool(string _settingPath, bool _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackSetSettingBool(settingPath string, value bool) ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("setSettingBool", settingPath, value)
}

// PackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackSetSettingUint(settingPath string, value *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("setSettingUint", settingPath, value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetSettingUint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e9d4044.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setSettingUint(string _settingPath, uint256 _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackSetSettingUint(settingPath string, value *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("setSettingUint", settingPath, value)
}

// PackSetVoterShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb31a3481.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setVoterShare(uint256 _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackSetVoterShare(value *big.Int) []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("setVoterShare", value)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetVoterShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb31a3481.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setVoterShare(uint256 _value) returns()
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackSetVoterShare(value *big.Int) ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("setVoterShare", value)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) PackVersion() []byte {
	enc, err := rocketDAOProtocolSettingsNetwork.abi.Pack("version")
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
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) TryPackVersion() ([]byte, error) {
	return rocketDAOProtocolSettingsNetwork.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolSettingsNetwork *RocketDAOProtocolSettingsNetwork) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolSettingsNetwork.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
