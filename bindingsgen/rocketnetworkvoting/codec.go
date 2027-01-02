// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketnetworkvoting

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

// RocketNetworkVotingMetaData contains all meta data concerning the RocketNetworkVoting contract.
var RocketNetworkVotingMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"nodeOperator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"delegate\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"DelegateSet\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getCurrentDelegate\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"_block\",\"type\":\"uint32\"}],\"name\":\"getDelegate\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_block\",\"type\":\"uint32\"}],\"name\":\"getNodeCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"_block\",\"type\":\"uint32\"}],\"name\":\"getVotingPower\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newDelegate\",\"type\":\"address\"}],\"name\":\"setDelegate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketNetworkVoting",
}

// RocketNetworkVoting is an auto generated Go binding around an Ethereum contract.
type RocketNetworkVoting struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketNetworkVoting) GetABI() abi.ABI {
	return c.abi
}

// NewRocketNetworkVoting creates a new instance of RocketNetworkVoting.
func NewRocketNetworkVoting() *RocketNetworkVoting {
	parsed, err := RocketNetworkVotingMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketNetworkVoting{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketNetworkVoting) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketNetworkVoting *RocketNetworkVoting) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketNetworkVoting.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetCurrentDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8e95df90.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCurrentDelegate(address _nodeAddress) view returns(address)
func (rocketNetworkVoting *RocketNetworkVoting) PackGetCurrentDelegate(nodeAddress common.Address) []byte {
	enc, err := rocketNetworkVoting.abi.Pack("getCurrentDelegate", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetCurrentDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8e95df90.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getCurrentDelegate(address _nodeAddress) view returns(address)
func (rocketNetworkVoting *RocketNetworkVoting) TryPackGetCurrentDelegate(nodeAddress common.Address) ([]byte, error) {
	return rocketNetworkVoting.abi.Pack("getCurrentDelegate", nodeAddress)
}

// UnpackGetCurrentDelegate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8e95df90.
//
// Solidity: function getCurrentDelegate(address _nodeAddress) view returns(address)
func (rocketNetworkVoting *RocketNetworkVoting) UnpackGetCurrentDelegate(data []byte) (common.Address, error) {
	out, err := rocketNetworkVoting.abi.Unpack("getCurrentDelegate", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x28c70de0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDelegate(address _nodeAddress, uint32 _block) view returns(address)
func (rocketNetworkVoting *RocketNetworkVoting) PackGetDelegate(nodeAddress common.Address, block uint32) []byte {
	enc, err := rocketNetworkVoting.abi.Pack("getDelegate", nodeAddress, block)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x28c70de0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getDelegate(address _nodeAddress, uint32 _block) view returns(address)
func (rocketNetworkVoting *RocketNetworkVoting) TryPackGetDelegate(nodeAddress common.Address, block uint32) ([]byte, error) {
	return rocketNetworkVoting.abi.Pack("getDelegate", nodeAddress, block)
}

// UnpackGetDelegate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x28c70de0.
//
// Solidity: function getDelegate(address _nodeAddress, uint32 _block) view returns(address)
func (rocketNetworkVoting *RocketNetworkVoting) UnpackGetDelegate(data []byte) (common.Address, error) {
	out, err := rocketNetworkVoting.abi.Unpack("getDelegate", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetNodeCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x66bf3ffb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeCount(uint32 _block) view returns(uint256)
func (rocketNetworkVoting *RocketNetworkVoting) PackGetNodeCount(block uint32) []byte {
	enc, err := rocketNetworkVoting.abi.Pack("getNodeCount", block)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x66bf3ffb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeCount(uint32 _block) view returns(uint256)
func (rocketNetworkVoting *RocketNetworkVoting) TryPackGetNodeCount(block uint32) ([]byte, error) {
	return rocketNetworkVoting.abi.Pack("getNodeCount", block)
}

// UnpackGetNodeCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x66bf3ffb.
//
// Solidity: function getNodeCount(uint32 _block) view returns(uint256)
func (rocketNetworkVoting *RocketNetworkVoting) UnpackGetNodeCount(data []byte) (*big.Int, error) {
	out, err := rocketNetworkVoting.abi.Unpack("getNodeCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVotingPower is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x87f78dc6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVotingPower(address _nodeAddress, uint32 _block) view returns(uint256)
func (rocketNetworkVoting *RocketNetworkVoting) PackGetVotingPower(nodeAddress common.Address, block uint32) []byte {
	enc, err := rocketNetworkVoting.abi.Pack("getVotingPower", nodeAddress, block)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVotingPower is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x87f78dc6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVotingPower(address _nodeAddress, uint32 _block) view returns(uint256)
func (rocketNetworkVoting *RocketNetworkVoting) TryPackGetVotingPower(nodeAddress common.Address, block uint32) ([]byte, error) {
	return rocketNetworkVoting.abi.Pack("getVotingPower", nodeAddress, block)
}

// UnpackGetVotingPower is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x87f78dc6.
//
// Solidity: function getVotingPower(address _nodeAddress, uint32 _block) view returns(uint256)
func (rocketNetworkVoting *RocketNetworkVoting) UnpackGetVotingPower(data []byte) (*big.Int, error) {
	out, err := rocketNetworkVoting.abi.Unpack("getVotingPower", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackSetDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xca5eb5e1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setDelegate(address _newDelegate) returns()
func (rocketNetworkVoting *RocketNetworkVoting) PackSetDelegate(newDelegate common.Address) []byte {
	enc, err := rocketNetworkVoting.abi.Pack("setDelegate", newDelegate)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetDelegate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xca5eb5e1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setDelegate(address _newDelegate) returns()
func (rocketNetworkVoting *RocketNetworkVoting) TryPackSetDelegate(newDelegate common.Address) ([]byte, error) {
	return rocketNetworkVoting.abi.Pack("setDelegate", newDelegate)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkVoting *RocketNetworkVoting) PackVersion() []byte {
	enc, err := rocketNetworkVoting.abi.Pack("version")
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
func (rocketNetworkVoting *RocketNetworkVoting) TryPackVersion() ([]byte, error) {
	return rocketNetworkVoting.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketNetworkVoting *RocketNetworkVoting) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketNetworkVoting.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketNetworkVotingDelegateSet represents a DelegateSet event raised by the RocketNetworkVoting contract.
type RocketNetworkVotingDelegateSet struct {
	NodeOperator common.Address
	Delegate     common.Address
	Time         *big.Int
	Raw          *types.Log // Blockchain specific contextual infos
}

const RocketNetworkVotingDelegateSetEventName = "DelegateSet"

// ContractEventName returns the user-defined event name.
func (RocketNetworkVotingDelegateSet) ContractEventName() string {
	return RocketNetworkVotingDelegateSetEventName
}

// UnpackDelegateSetEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event DelegateSet(address nodeOperator, address delegate, uint256 time)
func (rocketNetworkVoting *RocketNetworkVoting) UnpackDelegateSetEvent(log *types.Log) (*RocketNetworkVotingDelegateSet, error) {
	event := "DelegateSet"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNetworkVoting.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNetworkVotingDelegateSet)
	if len(log.Data) > 0 {
		if err := rocketNetworkVoting.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNetworkVoting.abi.Events[event].Inputs {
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
