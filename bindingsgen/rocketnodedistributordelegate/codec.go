// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketnodedistributordelegate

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

// RocketNodeDistributorDelegateMetaData contains all meta data concerning the RocketNodeDistributorDelegate contract.
var RocketNodeDistributorDelegateMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_userAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_nodeAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_time\",\"type\":\"uint256\"}],\"name\":\"FeesDistributed\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"distribute\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUserShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketNodeDistributorDelegate",
}

// RocketNodeDistributorDelegate is an auto generated Go binding around an Ethereum contract.
type RocketNodeDistributorDelegate struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketNodeDistributorDelegate) GetABI() abi.ABI {
	return c.abi
}

// NewRocketNodeDistributorDelegate creates a new instance of RocketNodeDistributorDelegate.
func NewRocketNodeDistributorDelegate() *RocketNodeDistributorDelegate {
	parsed, err := RocketNodeDistributorDelegateMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketNodeDistributorDelegate{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketNodeDistributorDelegate) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackDistribute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe4fc6b6d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function distribute() returns()
func (rocketNodeDistributorDelegate *RocketNodeDistributorDelegate) PackDistribute() []byte {
	enc, err := rocketNodeDistributorDelegate.abi.Pack("distribute")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDistribute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe4fc6b6d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function distribute() returns()
func (rocketNodeDistributorDelegate *RocketNodeDistributorDelegate) TryPackDistribute() ([]byte, error) {
	return rocketNodeDistributorDelegate.abi.Pack("distribute")
}

// PackGetNodeShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x372d054b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeShare() view returns(uint256)
func (rocketNodeDistributorDelegate *RocketNodeDistributorDelegate) PackGetNodeShare() []byte {
	enc, err := rocketNodeDistributorDelegate.abi.Pack("getNodeShare")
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
func (rocketNodeDistributorDelegate *RocketNodeDistributorDelegate) TryPackGetNodeShare() ([]byte, error) {
	return rocketNodeDistributorDelegate.abi.Pack("getNodeShare")
}

// UnpackGetNodeShare is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x372d054b.
//
// Solidity: function getNodeShare() view returns(uint256)
func (rocketNodeDistributorDelegate *RocketNodeDistributorDelegate) UnpackGetNodeShare(data []byte) (*big.Int, error) {
	out, err := rocketNodeDistributorDelegate.abi.Unpack("getNodeShare", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetUserShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5fb8a8f0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUserShare() view returns(uint256)
func (rocketNodeDistributorDelegate *RocketNodeDistributorDelegate) PackGetUserShare() []byte {
	enc, err := rocketNodeDistributorDelegate.abi.Pack("getUserShare")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUserShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5fb8a8f0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUserShare() view returns(uint256)
func (rocketNodeDistributorDelegate *RocketNodeDistributorDelegate) TryPackGetUserShare() ([]byte, error) {
	return rocketNodeDistributorDelegate.abi.Pack("getUserShare")
}

// UnpackGetUserShare is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5fb8a8f0.
//
// Solidity: function getUserShare() view returns(uint256)
func (rocketNodeDistributorDelegate *RocketNodeDistributorDelegate) UnpackGetUserShare(data []byte) (*big.Int, error) {
	out, err := rocketNodeDistributorDelegate.abi.Unpack("getUserShare", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketNodeDistributorDelegate *RocketNodeDistributorDelegate) PackVersion() []byte {
	enc, err := rocketNodeDistributorDelegate.abi.Pack("version")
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
func (rocketNodeDistributorDelegate *RocketNodeDistributorDelegate) TryPackVersion() ([]byte, error) {
	return rocketNodeDistributorDelegate.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketNodeDistributorDelegate *RocketNodeDistributorDelegate) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketNodeDistributorDelegate.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketNodeDistributorDelegateFeesDistributed represents a FeesDistributed event raised by the RocketNodeDistributorDelegate contract.
type RocketNodeDistributorDelegateFeesDistributed struct {
	NodeAddress common.Address
	UserAmount  *big.Int
	NodeAmount  *big.Int
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketNodeDistributorDelegateFeesDistributedEventName = "FeesDistributed"

// ContractEventName returns the user-defined event name.
func (RocketNodeDistributorDelegateFeesDistributed) ContractEventName() string {
	return RocketNodeDistributorDelegateFeesDistributedEventName
}

// UnpackFeesDistributedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event FeesDistributed(address _nodeAddress, uint256 _userAmount, uint256 _nodeAmount, uint256 _time)
func (rocketNodeDistributorDelegate *RocketNodeDistributorDelegate) UnpackFeesDistributedEvent(log *types.Log) (*RocketNodeDistributorDelegateFeesDistributed, error) {
	event := "FeesDistributed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeDistributorDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeDistributorDelegateFeesDistributed)
	if len(log.Data) > 0 {
		if err := rocketNodeDistributorDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeDistributorDelegate.abi.Events[event].Inputs {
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
