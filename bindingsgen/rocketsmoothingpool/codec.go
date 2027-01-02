// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketsmoothingpool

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

// RocketSmoothingPoolMetaData contains all meta data concerning the RocketSmoothingPool contract.
var RocketSmoothingPoolMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"string\",\"name\":\"by\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"EtherWithdrawn\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"withdrawEther\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "RocketSmoothingPool",
}

// RocketSmoothingPool is an auto generated Go binding around an Ethereum contract.
type RocketSmoothingPool struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketSmoothingPool) GetABI() abi.ABI {
	return c.abi
}

// NewRocketSmoothingPool creates a new instance of RocketSmoothingPool.
func NewRocketSmoothingPool() *RocketSmoothingPool {
	parsed, err := RocketSmoothingPoolMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketSmoothingPool{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketSmoothingPool) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketSmoothingPool *RocketSmoothingPool) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketSmoothingPool.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketSmoothingPool *RocketSmoothingPool) PackVersion() []byte {
	enc, err := rocketSmoothingPool.abi.Pack("version")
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
func (rocketSmoothingPool *RocketSmoothingPool) TryPackVersion() ([]byte, error) {
	return rocketSmoothingPool.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketSmoothingPool *RocketSmoothingPool) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketSmoothingPool.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackWithdrawEther is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x522f6815.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdrawEther(address _to, uint256 _amount) returns()
func (rocketSmoothingPool *RocketSmoothingPool) PackWithdrawEther(to common.Address, amount *big.Int) []byte {
	enc, err := rocketSmoothingPool.abi.Pack("withdrawEther", to, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdrawEther is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x522f6815.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdrawEther(address _to, uint256 _amount) returns()
func (rocketSmoothingPool *RocketSmoothingPool) TryPackWithdrawEther(to common.Address, amount *big.Int) ([]byte, error) {
	return rocketSmoothingPool.abi.Pack("withdrawEther", to, amount)
}

// RocketSmoothingPoolEtherWithdrawn represents a EtherWithdrawn event raised by the RocketSmoothingPool contract.
type RocketSmoothingPoolEtherWithdrawn struct {
	By     common.Hash
	To     common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketSmoothingPoolEtherWithdrawnEventName = "EtherWithdrawn"

// ContractEventName returns the user-defined event name.
func (RocketSmoothingPoolEtherWithdrawn) ContractEventName() string {
	return RocketSmoothingPoolEtherWithdrawnEventName
}

// UnpackEtherWithdrawnEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event EtherWithdrawn(string indexed by, address indexed to, uint256 amount, uint256 time)
func (rocketSmoothingPool *RocketSmoothingPool) UnpackEtherWithdrawnEvent(log *types.Log) (*RocketSmoothingPoolEtherWithdrawn, error) {
	event := "EtherWithdrawn"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketSmoothingPool.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketSmoothingPoolEtherWithdrawn)
	if len(log.Data) > 0 {
		if err := rocketSmoothingPool.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketSmoothingPool.abi.Events[event].Inputs {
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
