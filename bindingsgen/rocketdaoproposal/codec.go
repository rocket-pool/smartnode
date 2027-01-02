// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaoproposal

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

// RocketDAOProposalMetaData contains all meta data concerning the RocketDAOProposal contract.
var RocketDAOProposalMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"string\",\"name\":\"proposalDAO\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"proposalID\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"proposalID\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"canceller\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalCancelled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"proposalID\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"executor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalExecuted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"proposalID\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"voter\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bool\",\"name\":\"supported\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalVoted\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_member\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"_dao\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_message\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_startTime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_duration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_expires\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_votesRequired\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"_payload\",\"type\":\"bytes\"}],\"name\":\"add\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_member\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"cancel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"execute\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getCancelled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getCreated\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getDAO\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getEnd\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getExecuted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getExpires\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getMessage\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getPayload\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getProposer\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getReceiptHasVoted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getReceiptSupported\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getStart\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getState\",\"outputs\":[{\"internalType\":\"enumRocketDAOProposalInterface.ProposalState\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotal\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getVotesAgainst\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getVotesFor\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getVotesRequired\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_member\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_votes\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"_support\",\"type\":\"bool\"}],\"name\":\"vote\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "RocketDAOProposal",
}

// RocketDAOProposal is an auto generated Go binding around an Ethereum contract.
type RocketDAOProposal struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOProposal) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOProposal creates a new instance of RocketDAOProposal.
func NewRocketDAOProposal() *RocketDAOProposal {
	parsed, err := RocketDAOProposalMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOProposal{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOProposal) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOProposal *RocketDAOProposal) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOProposal.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackAdd is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc6d95cc8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function add(address _member, string _dao, string _message, uint256 _startTime, uint256 _duration, uint256 _expires, uint256 _votesRequired, bytes _payload) returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) PackAdd(member common.Address, dao string, message string, startTime *big.Int, duration *big.Int, expires *big.Int, votesRequired *big.Int, payload []byte) []byte {
	enc, err := rocketDAOProposal.abi.Pack("add", member, dao, message, startTime, duration, expires, votesRequired, payload)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAdd is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc6d95cc8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function add(address _member, string _dao, string _message, uint256 _startTime, uint256 _duration, uint256 _expires, uint256 _votesRequired, bytes _payload) returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) TryPackAdd(member common.Address, dao string, message string, startTime *big.Int, duration *big.Int, expires *big.Int, votesRequired *big.Int, payload []byte) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("add", member, dao, message, startTime, duration, expires, votesRequired, payload)
}

// UnpackAdd is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc6d95cc8.
//
// Solidity: function add(address _member, string _dao, string _message, uint256 _startTime, uint256 _duration, uint256 _expires, uint256 _votesRequired, bytes _payload) returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) UnpackAdd(data []byte) (*big.Int, error) {
	out, err := rocketDAOProposal.abi.Unpack("add", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackCancel is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x98590ef9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function cancel(address _member, uint256 _proposalID) returns()
func (rocketDAOProposal *RocketDAOProposal) PackCancel(member common.Address, proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("cancel", member, proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCancel is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x98590ef9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function cancel(address _member, uint256 _proposalID) returns()
func (rocketDAOProposal *RocketDAOProposal) TryPackCancel(member common.Address, proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("cancel", member, proposalID)
}

// PackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe0d94c1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function execute(uint256 _proposalID) returns()
func (rocketDAOProposal *RocketDAOProposal) PackExecute(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("execute", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe0d94c1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function execute(uint256 _proposalID) returns()
func (rocketDAOProposal *RocketDAOProposal) TryPackExecute(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("execute", proposalID)
}

// PackGetCancelled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7d4066c0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCancelled(uint256 _proposalID) view returns(bool)
func (rocketDAOProposal *RocketDAOProposal) PackGetCancelled(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getCancelled", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetCancelled is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7d4066c0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getCancelled(uint256 _proposalID) view returns(bool)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetCancelled(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getCancelled", proposalID)
}

// UnpackGetCancelled is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7d4066c0.
//
// Solidity: function getCancelled(uint256 _proposalID) view returns(bool)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetCancelled(data []byte) (bool, error) {
	out, err := rocketDAOProposal.abi.Unpack("getCancelled", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetCreated is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9cb2b69b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCreated(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) PackGetCreated(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getCreated", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetCreated is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9cb2b69b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getCreated(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetCreated(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getCreated", proposalID)
}

// UnpackGetCreated is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9cb2b69b.
//
// Solidity: function getCreated(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetCreated(data []byte) (*big.Int, error) {
	out, err := rocketDAOProposal.abi.Unpack("getCreated", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetDAO is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5a29426c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDAO(uint256 _proposalID) view returns(string)
func (rocketDAOProposal *RocketDAOProposal) PackGetDAO(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getDAO", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetDAO is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5a29426c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getDAO(uint256 _proposalID) view returns(string)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetDAO(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getDAO", proposalID)
}

// UnpackGetDAO is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5a29426c.
//
// Solidity: function getDAO(uint256 _proposalID) view returns(string)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetDAO(data []byte) (string, error) {
	out, err := rocketDAOProposal.abi.Unpack("getDAO", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackGetEnd is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7ee96f6d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getEnd(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) PackGetEnd(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getEnd", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetEnd is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7ee96f6d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getEnd(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetEnd(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getEnd", proposalID)
}

// UnpackGetEnd is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7ee96f6d.
//
// Solidity: function getEnd(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetEnd(data []byte) (*big.Int, error) {
	out, err := rocketDAOProposal.abi.Unpack("getEnd", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetExecuted is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x21947507.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getExecuted(uint256 _proposalID) view returns(bool)
func (rocketDAOProposal *RocketDAOProposal) PackGetExecuted(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getExecuted", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetExecuted is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x21947507.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getExecuted(uint256 _proposalID) view returns(bool)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetExecuted(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getExecuted", proposalID)
}

// UnpackGetExecuted is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x21947507.
//
// Solidity: function getExecuted(uint256 _proposalID) view returns(bool)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetExecuted(data []byte) (bool, error) {
	out, err := rocketDAOProposal.abi.Unpack("getExecuted", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetExpires is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3dca885d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getExpires(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) PackGetExpires(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getExpires", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetExpires is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3dca885d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getExpires(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetExpires(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getExpires", proposalID)
}

// UnpackGetExpires is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3dca885d.
//
// Solidity: function getExpires(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetExpires(data []byte) (*big.Int, error) {
	out, err := rocketDAOProposal.abi.Unpack("getExpires", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMessage is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x86f79edb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMessage(uint256 _proposalID) view returns(string)
func (rocketDAOProposal *RocketDAOProposal) PackGetMessage(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getMessage", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMessage is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x86f79edb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMessage(uint256 _proposalID) view returns(string)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetMessage(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getMessage", proposalID)
}

// UnpackGetMessage is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x86f79edb.
//
// Solidity: function getMessage(uint256 _proposalID) view returns(string)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetMessage(data []byte) (string, error) {
	out, err := rocketDAOProposal.abi.Unpack("getMessage", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackGetPayload is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1d2db6c8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPayload(uint256 _proposalID) view returns(bytes)
func (rocketDAOProposal *RocketDAOProposal) PackGetPayload(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getPayload", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPayload is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1d2db6c8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPayload(uint256 _proposalID) view returns(bytes)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetPayload(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getPayload", proposalID)
}

// UnpackGetPayload is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1d2db6c8.
//
// Solidity: function getPayload(uint256 _proposalID) view returns(bytes)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetPayload(data []byte) ([]byte, error) {
	out, err := rocketDAOProposal.abi.Unpack("getPayload", data)
	if err != nil {
		return *new([]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)
	return out0, nil
}

// PackGetProposer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe14bd874.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getProposer(uint256 _proposalID) view returns(address)
func (rocketDAOProposal *RocketDAOProposal) PackGetProposer(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getProposer", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetProposer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe14bd874.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getProposer(uint256 _proposalID) view returns(address)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetProposer(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getProposer", proposalID)
}

// UnpackGetProposer is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe14bd874.
//
// Solidity: function getProposer(uint256 _proposalID) view returns(address)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetProposer(data []byte) (common.Address, error) {
	out, err := rocketDAOProposal.abi.Unpack("getProposer", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetReceiptHasVoted is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23d44f0d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getReceiptHasVoted(uint256 _proposalID, address _nodeAddress) view returns(bool)
func (rocketDAOProposal *RocketDAOProposal) PackGetReceiptHasVoted(proposalID *big.Int, nodeAddress common.Address) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getReceiptHasVoted", proposalID, nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetReceiptHasVoted is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23d44f0d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getReceiptHasVoted(uint256 _proposalID, address _nodeAddress) view returns(bool)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetReceiptHasVoted(proposalID *big.Int, nodeAddress common.Address) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getReceiptHasVoted", proposalID, nodeAddress)
}

// UnpackGetReceiptHasVoted is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x23d44f0d.
//
// Solidity: function getReceiptHasVoted(uint256 _proposalID, address _nodeAddress) view returns(bool)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetReceiptHasVoted(data []byte) (bool, error) {
	out, err := rocketDAOProposal.abi.Unpack("getReceiptHasVoted", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetReceiptSupported is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd68e0ab0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getReceiptSupported(uint256 _proposalID, address _nodeAddress) view returns(bool)
func (rocketDAOProposal *RocketDAOProposal) PackGetReceiptSupported(proposalID *big.Int, nodeAddress common.Address) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getReceiptSupported", proposalID, nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetReceiptSupported is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd68e0ab0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getReceiptSupported(uint256 _proposalID, address _nodeAddress) view returns(bool)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetReceiptSupported(proposalID *big.Int, nodeAddress common.Address) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getReceiptSupported", proposalID, nodeAddress)
}

// UnpackGetReceiptSupported is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd68e0ab0.
//
// Solidity: function getReceiptSupported(uint256 _proposalID, address _nodeAddress) view returns(bool)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetReceiptSupported(data []byte) (bool, error) {
	out, err := rocketDAOProposal.abi.Unpack("getReceiptSupported", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetStart is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5bc22d1b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getStart(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) PackGetStart(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getStart", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetStart is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5bc22d1b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getStart(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetStart(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getStart", proposalID)
}

// UnpackGetStart is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5bc22d1b.
//
// Solidity: function getStart(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetStart(data []byte) (*big.Int, error) {
	out, err := rocketDAOProposal.abi.Unpack("getStart", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetState is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x44c9af28.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getState(uint256 _proposalID) view returns(uint8)
func (rocketDAOProposal *RocketDAOProposal) PackGetState(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getState", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetState is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x44c9af28.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getState(uint256 _proposalID) view returns(uint8)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetState(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getState", proposalID)
}

// UnpackGetState is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x44c9af28.
//
// Solidity: function getState(uint256 _proposalID) view returns(uint8)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetState(data []byte) (uint8, error) {
	out, err := rocketDAOProposal.abi.Unpack("getState", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackGetTotal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x775a25e3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTotal() view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) PackGetTotal() []byte {
	enc, err := rocketDAOProposal.abi.Pack("getTotal")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTotal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x775a25e3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTotal() view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetTotal() ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getTotal")
}

// UnpackGetTotal is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x775a25e3.
//
// Solidity: function getTotal() view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetTotal(data []byte) (*big.Int, error) {
	out, err := rocketDAOProposal.abi.Unpack("getTotal", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVotesAgainst is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb6f61f66.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVotesAgainst(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) PackGetVotesAgainst(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getVotesAgainst", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVotesAgainst is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb6f61f66.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVotesAgainst(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetVotesAgainst(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getVotesAgainst", proposalID)
}

// UnpackGetVotesAgainst is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb6f61f66.
//
// Solidity: function getVotesAgainst(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetVotesAgainst(data []byte) (*big.Int, error) {
	out, err := rocketDAOProposal.abi.Unpack("getVotesAgainst", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVotesFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd40b65eb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVotesFor(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) PackGetVotesFor(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getVotesFor", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVotesFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd40b65eb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVotesFor(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetVotesFor(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getVotesFor", proposalID)
}

// UnpackGetVotesFor is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd40b65eb.
//
// Solidity: function getVotesFor(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetVotesFor(data []byte) (*big.Int, error) {
	out, err := rocketDAOProposal.abi.Unpack("getVotesFor", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVotesRequired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xef0c0408.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVotesRequired(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) PackGetVotesRequired(proposalID *big.Int) []byte {
	enc, err := rocketDAOProposal.abi.Pack("getVotesRequired", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVotesRequired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xef0c0408.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVotesRequired(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) TryPackGetVotesRequired(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("getVotesRequired", proposalID)
}

// UnpackGetVotesRequired is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xef0c0408.
//
// Solidity: function getVotesRequired(uint256 _proposalID) view returns(uint256)
func (rocketDAOProposal *RocketDAOProposal) UnpackGetVotesRequired(data []byte) (*big.Int, error) {
	out, err := rocketDAOProposal.abi.Unpack("getVotesRequired", data)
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
func (rocketDAOProposal *RocketDAOProposal) PackVersion() []byte {
	enc, err := rocketDAOProposal.abi.Pack("version")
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
func (rocketDAOProposal *RocketDAOProposal) TryPackVersion() ([]byte, error) {
	return rocketDAOProposal.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProposal *RocketDAOProposal) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOProposal.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackVote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1d318f1b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function vote(address _member, uint256 _votes, uint256 _proposalID, bool _support) returns()
func (rocketDAOProposal *RocketDAOProposal) PackVote(member common.Address, votes *big.Int, proposalID *big.Int, support bool) []byte {
	enc, err := rocketDAOProposal.abi.Pack("vote", member, votes, proposalID, support)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1d318f1b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function vote(address _member, uint256 _votes, uint256 _proposalID, bool _support) returns()
func (rocketDAOProposal *RocketDAOProposal) TryPackVote(member common.Address, votes *big.Int, proposalID *big.Int, support bool) ([]byte, error) {
	return rocketDAOProposal.abi.Pack("vote", member, votes, proposalID, support)
}

// RocketDAOProposalProposalAdded represents a ProposalAdded event raised by the RocketDAOProposal contract.
type RocketDAOProposalProposalAdded struct {
	Proposer    common.Address
	ProposalDAO common.Hash
	ProposalID  *big.Int
	Payload     []byte
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketDAOProposalProposalAddedEventName = "ProposalAdded"

// ContractEventName returns the user-defined event name.
func (RocketDAOProposalProposalAdded) ContractEventName() string {
	return RocketDAOProposalProposalAddedEventName
}

// UnpackProposalAddedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalAdded(address indexed proposer, string indexed proposalDAO, uint256 indexed proposalID, bytes payload, uint256 time)
func (rocketDAOProposal *RocketDAOProposal) UnpackProposalAddedEvent(log *types.Log) (*RocketDAOProposalProposalAdded, error) {
	event := "ProposalAdded"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProposal.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProposalProposalAdded)
	if len(log.Data) > 0 {
		if err := rocketDAOProposal.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProposal.abi.Events[event].Inputs {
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

// RocketDAOProposalProposalCancelled represents a ProposalCancelled event raised by the RocketDAOProposal contract.
type RocketDAOProposalProposalCancelled struct {
	ProposalID *big.Int
	Canceller  common.Address
	Time       *big.Int
	Raw        *types.Log // Blockchain specific contextual infos
}

const RocketDAOProposalProposalCancelledEventName = "ProposalCancelled"

// ContractEventName returns the user-defined event name.
func (RocketDAOProposalProposalCancelled) ContractEventName() string {
	return RocketDAOProposalProposalCancelledEventName
}

// UnpackProposalCancelledEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalCancelled(uint256 indexed proposalID, address indexed canceller, uint256 time)
func (rocketDAOProposal *RocketDAOProposal) UnpackProposalCancelledEvent(log *types.Log) (*RocketDAOProposalProposalCancelled, error) {
	event := "ProposalCancelled"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProposal.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProposalProposalCancelled)
	if len(log.Data) > 0 {
		if err := rocketDAOProposal.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProposal.abi.Events[event].Inputs {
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

// RocketDAOProposalProposalExecuted represents a ProposalExecuted event raised by the RocketDAOProposal contract.
type RocketDAOProposalProposalExecuted struct {
	ProposalID *big.Int
	Executor   common.Address
	Time       *big.Int
	Raw        *types.Log // Blockchain specific contextual infos
}

const RocketDAOProposalProposalExecutedEventName = "ProposalExecuted"

// ContractEventName returns the user-defined event name.
func (RocketDAOProposalProposalExecuted) ContractEventName() string {
	return RocketDAOProposalProposalExecutedEventName
}

// UnpackProposalExecutedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalExecuted(uint256 indexed proposalID, address indexed executor, uint256 time)
func (rocketDAOProposal *RocketDAOProposal) UnpackProposalExecutedEvent(log *types.Log) (*RocketDAOProposalProposalExecuted, error) {
	event := "ProposalExecuted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProposal.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProposalProposalExecuted)
	if len(log.Data) > 0 {
		if err := rocketDAOProposal.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProposal.abi.Events[event].Inputs {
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

// RocketDAOProposalProposalVoted represents a ProposalVoted event raised by the RocketDAOProposal contract.
type RocketDAOProposalProposalVoted struct {
	ProposalID *big.Int
	Voter      common.Address
	Supported  bool
	Time       *big.Int
	Raw        *types.Log // Blockchain specific contextual infos
}

const RocketDAOProposalProposalVotedEventName = "ProposalVoted"

// ContractEventName returns the user-defined event name.
func (RocketDAOProposalProposalVoted) ContractEventName() string {
	return RocketDAOProposalProposalVotedEventName
}

// UnpackProposalVotedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalVoted(uint256 indexed proposalID, address indexed voter, bool indexed supported, uint256 time)
func (rocketDAOProposal *RocketDAOProposal) UnpackProposalVotedEvent(log *types.Log) (*RocketDAOProposalProposalVoted, error) {
	event := "ProposalVoted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProposal.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProposalProposalVoted)
	if len(log.Data) > 0 {
		if err := rocketDAOProposal.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProposal.abi.Events[event].Inputs {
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
