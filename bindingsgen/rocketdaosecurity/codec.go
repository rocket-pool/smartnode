// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaosecurity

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

// RocketDAOSecurityMetaData contains all meta data concerning the RocketDAOSecurity contract.
var RocketDAOSecurityMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getMemberAt\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMemberCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_memberAddress\",\"type\":\"address\"}],\"name\":\"getMemberID\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_memberAddress\",\"type\":\"address\"}],\"name\":\"getMemberIsValid\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_memberAddress\",\"type\":\"address\"}],\"name\":\"getMemberJoinedTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_proposalType\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_memberAddress\",\"type\":\"address\"}],\"name\":\"getMemberProposalExecutedTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMemberQuorumVotesRequired\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAOSecurity",
}

// RocketDAOSecurity is an auto generated Go binding around an Ethereum contract.
type RocketDAOSecurity struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOSecurity) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOSecurity creates a new instance of RocketDAOSecurity.
func NewRocketDAOSecurity() *RocketDAOSecurity {
	parsed, err := RocketDAOSecurityMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOSecurity{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOSecurity) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOSecurity *RocketDAOSecurity) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOSecurity.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetMemberAt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe992c817.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberAt(uint256 _index) view returns(address)
func (rocketDAOSecurity *RocketDAOSecurity) PackGetMemberAt(index *big.Int) []byte {
	enc, err := rocketDAOSecurity.abi.Pack("getMemberAt", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberAt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe992c817.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberAt(uint256 _index) view returns(address)
func (rocketDAOSecurity *RocketDAOSecurity) TryPackGetMemberAt(index *big.Int) ([]byte, error) {
	return rocketDAOSecurity.abi.Pack("getMemberAt", index)
}

// UnpackGetMemberAt is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe992c817.
//
// Solidity: function getMemberAt(uint256 _index) view returns(address)
func (rocketDAOSecurity *RocketDAOSecurity) UnpackGetMemberAt(data []byte) (common.Address, error) {
	out, err := rocketDAOSecurity.abi.Unpack("getMemberAt", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetMemberCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x997072f7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberCount() view returns(uint256)
func (rocketDAOSecurity *RocketDAOSecurity) PackGetMemberCount() []byte {
	enc, err := rocketDAOSecurity.abi.Pack("getMemberCount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x997072f7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberCount() view returns(uint256)
func (rocketDAOSecurity *RocketDAOSecurity) TryPackGetMemberCount() ([]byte, error) {
	return rocketDAOSecurity.abi.Pack("getMemberCount")
}

// UnpackGetMemberCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x997072f7.
//
// Solidity: function getMemberCount() view returns(uint256)
func (rocketDAOSecurity *RocketDAOSecurity) UnpackGetMemberCount(data []byte) (*big.Int, error) {
	out, err := rocketDAOSecurity.abi.Unpack("getMemberCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMemberID is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3e2d45d1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberID(address _memberAddress) view returns(string)
func (rocketDAOSecurity *RocketDAOSecurity) PackGetMemberID(memberAddress common.Address) []byte {
	enc, err := rocketDAOSecurity.abi.Pack("getMemberID", memberAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberID is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3e2d45d1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberID(address _memberAddress) view returns(string)
func (rocketDAOSecurity *RocketDAOSecurity) TryPackGetMemberID(memberAddress common.Address) ([]byte, error) {
	return rocketDAOSecurity.abi.Pack("getMemberID", memberAddress)
}

// UnpackGetMemberID is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3e2d45d1.
//
// Solidity: function getMemberID(address _memberAddress) view returns(string)
func (rocketDAOSecurity *RocketDAOSecurity) UnpackGetMemberID(data []byte) (string, error) {
	out, err := rocketDAOSecurity.abi.Unpack("getMemberID", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackGetMemberIsValid is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5dc33bdd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberIsValid(address _memberAddress) view returns(bool)
func (rocketDAOSecurity *RocketDAOSecurity) PackGetMemberIsValid(memberAddress common.Address) []byte {
	enc, err := rocketDAOSecurity.abi.Pack("getMemberIsValid", memberAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberIsValid is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5dc33bdd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberIsValid(address _memberAddress) view returns(bool)
func (rocketDAOSecurity *RocketDAOSecurity) TryPackGetMemberIsValid(memberAddress common.Address) ([]byte, error) {
	return rocketDAOSecurity.abi.Pack("getMemberIsValid", memberAddress)
}

// UnpackGetMemberIsValid is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5dc33bdd.
//
// Solidity: function getMemberIsValid(address _memberAddress) view returns(bool)
func (rocketDAOSecurity *RocketDAOSecurity) UnpackGetMemberIsValid(data []byte) (bool, error) {
	out, err := rocketDAOSecurity.abi.Unpack("getMemberIsValid", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetMemberJoinedTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5987956e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberJoinedTime(address _memberAddress) view returns(uint256)
func (rocketDAOSecurity *RocketDAOSecurity) PackGetMemberJoinedTime(memberAddress common.Address) []byte {
	enc, err := rocketDAOSecurity.abi.Pack("getMemberJoinedTime", memberAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberJoinedTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5987956e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberJoinedTime(address _memberAddress) view returns(uint256)
func (rocketDAOSecurity *RocketDAOSecurity) TryPackGetMemberJoinedTime(memberAddress common.Address) ([]byte, error) {
	return rocketDAOSecurity.abi.Pack("getMemberJoinedTime", memberAddress)
}

// UnpackGetMemberJoinedTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5987956e.
//
// Solidity: function getMemberJoinedTime(address _memberAddress) view returns(uint256)
func (rocketDAOSecurity *RocketDAOSecurity) UnpackGetMemberJoinedTime(data []byte) (*big.Int, error) {
	out, err := rocketDAOSecurity.abi.Unpack("getMemberJoinedTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMemberProposalExecutedTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x803f94e3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberProposalExecutedTime(string _proposalType, address _memberAddress) view returns(uint256)
func (rocketDAOSecurity *RocketDAOSecurity) PackGetMemberProposalExecutedTime(proposalType string, memberAddress common.Address) []byte {
	enc, err := rocketDAOSecurity.abi.Pack("getMemberProposalExecutedTime", proposalType, memberAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberProposalExecutedTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x803f94e3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberProposalExecutedTime(string _proposalType, address _memberAddress) view returns(uint256)
func (rocketDAOSecurity *RocketDAOSecurity) TryPackGetMemberProposalExecutedTime(proposalType string, memberAddress common.Address) ([]byte, error) {
	return rocketDAOSecurity.abi.Pack("getMemberProposalExecutedTime", proposalType, memberAddress)
}

// UnpackGetMemberProposalExecutedTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x803f94e3.
//
// Solidity: function getMemberProposalExecutedTime(string _proposalType, address _memberAddress) view returns(uint256)
func (rocketDAOSecurity *RocketDAOSecurity) UnpackGetMemberProposalExecutedTime(data []byte) (*big.Int, error) {
	out, err := rocketDAOSecurity.abi.Unpack("getMemberProposalExecutedTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetMemberQuorumVotesRequired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x43906fea.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMemberQuorumVotesRequired() view returns(uint256)
func (rocketDAOSecurity *RocketDAOSecurity) PackGetMemberQuorumVotesRequired() []byte {
	enc, err := rocketDAOSecurity.abi.Pack("getMemberQuorumVotesRequired")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetMemberQuorumVotesRequired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x43906fea.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getMemberQuorumVotesRequired() view returns(uint256)
func (rocketDAOSecurity *RocketDAOSecurity) TryPackGetMemberQuorumVotesRequired() ([]byte, error) {
	return rocketDAOSecurity.abi.Pack("getMemberQuorumVotesRequired")
}

// UnpackGetMemberQuorumVotesRequired is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x43906fea.
//
// Solidity: function getMemberQuorumVotesRequired() view returns(uint256)
func (rocketDAOSecurity *RocketDAOSecurity) UnpackGetMemberQuorumVotesRequired(data []byte) (*big.Int, error) {
	out, err := rocketDAOSecurity.abi.Unpack("getMemberQuorumVotesRequired", data)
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
func (rocketDAOSecurity *RocketDAOSecurity) PackVersion() []byte {
	enc, err := rocketDAOSecurity.abi.Pack("version")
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
func (rocketDAOSecurity *RocketDAOSecurity) TryPackVersion() ([]byte, error) {
	return rocketDAOSecurity.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOSecurity *RocketDAOSecurity) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOSecurity.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
