// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaoprotocolproposal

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

// TypesNode is an auto generated low-level Go binding around an user-defined struct.
type TypesNode struct {
	Sum  *big.Int
	Hash [32]byte
}

// RocketDAOProtocolProposalMetaData contains all meta data concerning the RocketDAOProtocolProposal contract.
var RocketDAOProtocolProposalMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"proposalID\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"proposalID\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalDestroyed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"proposalID\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"executor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalExecuted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"proposalID\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"executor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalFinalised\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"proposalID\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"delegate\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"voter\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"votingPower\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalVoteOverridden\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"proposalID\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"voter\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"enumRocketDAOProtocolProposalInterface.VoteDirection\",\"name\":\"direction\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"votingPower\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"ProposalVoted\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"destroy\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"execute\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"finalise\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getCreated\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getDestroyed\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getExecuted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getExpires\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getFinalised\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getMessage\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getPayload\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getPhase1End\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getPhase2End\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getProposalBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getProposalVetoQuorum\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getProposer\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getReceiptDirection\",\"outputs\":[{\"internalType\":\"enumRocketDAOProtocolProposalInterface.VoteDirection\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getReceiptHasVoted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getReceiptHasVotedPhase1\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getStart\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getState\",\"outputs\":[{\"internalType\":\"enumRocketDAOProtocolProposalInterface.ProposalState\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotal\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getVetoQuorum\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getVetoed\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getVotingPowerAbstained\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getVotingPowerAgainst\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getVotingPowerFor\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getVotingPowerRequired\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getVotingPowerVeto\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"enumRocketDAOProtocolProposalInterface.VoteDirection\",\"name\":\"_voteDirection\",\"type\":\"uint8\"}],\"name\":\"overrideVote\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_proposalMessage\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"_payload\",\"type\":\"bytes\"},{\"internalType\":\"uint32\",\"name\":\"_blockNumber\",\"type\":\"uint32\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sum\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"hash\",\"type\":\"bytes32\"}],\"internalType\":\"structTypes.Node[]\",\"name\":\"_treeNodes\",\"type\":\"tuple[]\"}],\"name\":\"propose\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"enumRocketDAOProtocolProposalInterface.VoteDirection\",\"name\":\"_voteDirection\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"_votingPower\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_nodeIndex\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sum\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"hash\",\"type\":\"bytes32\"}],\"internalType\":\"structTypes.Node[]\",\"name\":\"_witness\",\"type\":\"tuple[]\"}],\"name\":\"vote\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "RocketDAOProtocolProposal",
}

// RocketDAOProtocolProposal is an auto generated Go binding around an Ethereum contract.
type RocketDAOProtocolProposal struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOProtocolProposal) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOProtocolProposal creates a new instance of RocketDAOProtocolProposal.
func NewRocketDAOProtocolProposal() *RocketDAOProtocolProposal {
	parsed, err := RocketDAOProtocolProposalMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOProtocolProposal{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOProtocolProposal) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackDestroy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9d118770.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function destroy(uint256 _proposalID) returns()
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackDestroy(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("destroy", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDestroy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9d118770.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function destroy(uint256 _proposalID) returns()
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackDestroy(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("destroy", proposalID)
}

// PackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe0d94c1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function execute(uint256 _proposalID) returns()
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackExecute(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("execute", proposalID)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackExecute(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("execute", proposalID)
}

// PackFinalise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6b75dbde.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function finalise(uint256 _proposalID) returns()
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackFinalise(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("finalise", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFinalise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6b75dbde.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function finalise(uint256 _proposalID) returns()
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackFinalise(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("finalise", proposalID)
}

// PackGetCreated is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9cb2b69b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getCreated(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetCreated(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getCreated", proposalID)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetCreated(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getCreated", proposalID)
}

// UnpackGetCreated is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9cb2b69b.
//
// Solidity: function getCreated(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetCreated(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getCreated", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetDestroyed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x44ff2d99.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDestroyed(uint256 _proposalID) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetDestroyed(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getDestroyed", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetDestroyed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x44ff2d99.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getDestroyed(uint256 _proposalID) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetDestroyed(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getDestroyed", proposalID)
}

// UnpackGetDestroyed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x44ff2d99.
//
// Solidity: function getDestroyed(uint256 _proposalID) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetDestroyed(data []byte) (bool, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getDestroyed", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetExecuted is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x21947507.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getExecuted(uint256 _proposalID) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetExecuted(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getExecuted", proposalID)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetExecuted(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getExecuted", proposalID)
}

// UnpackGetExecuted is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x21947507.
//
// Solidity: function getExecuted(uint256 _proposalID) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetExecuted(data []byte) (bool, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getExecuted", data)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetExpires(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getExpires", proposalID)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetExpires(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getExpires", proposalID)
}

// UnpackGetExpires is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3dca885d.
//
// Solidity: function getExpires(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetExpires(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getExpires", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetFinalised is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe641455e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getFinalised(uint256 _proposalID) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetFinalised(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getFinalised", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetFinalised is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe641455e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getFinalised(uint256 _proposalID) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetFinalised(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getFinalised", proposalID)
}

// UnpackGetFinalised is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe641455e.
//
// Solidity: function getFinalised(uint256 _proposalID) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetFinalised(data []byte) (bool, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getFinalised", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetMessage is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x86f79edb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getMessage(uint256 _proposalID) view returns(string)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetMessage(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getMessage", proposalID)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetMessage(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getMessage", proposalID)
}

// UnpackGetMessage is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x86f79edb.
//
// Solidity: function getMessage(uint256 _proposalID) view returns(string)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetMessage(data []byte) (string, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getMessage", data)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetPayload(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getPayload", proposalID)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetPayload(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getPayload", proposalID)
}

// UnpackGetPayload is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1d2db6c8.
//
// Solidity: function getPayload(uint256 _proposalID) view returns(bytes)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetPayload(data []byte) ([]byte, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getPayload", data)
	if err != nil {
		return *new([]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)
	return out0, nil
}

// PackGetPhase1End is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x92d4d1de.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPhase1End(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetPhase1End(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getPhase1End", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPhase1End is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x92d4d1de.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPhase1End(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetPhase1End(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getPhase1End", proposalID)
}

// UnpackGetPhase1End is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x92d4d1de.
//
// Solidity: function getPhase1End(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetPhase1End(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getPhase1End", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPhase2End is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xaeb9be7e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPhase2End(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetPhase2End(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getPhase2End", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPhase2End is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xaeb9be7e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPhase2End(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetPhase2End(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getPhase2End", proposalID)
}

// UnpackGetPhase2End is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xaeb9be7e.
//
// Solidity: function getPhase2End(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetPhase2End(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getPhase2End", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetProposalBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x74f6c650.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getProposalBlock(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetProposalBlock(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getProposalBlock", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetProposalBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x74f6c650.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getProposalBlock(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetProposalBlock(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getProposalBlock", proposalID)
}

// UnpackGetProposalBlock is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x74f6c650.
//
// Solidity: function getProposalBlock(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetProposalBlock(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getProposalBlock", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetProposalVetoQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7960ee02.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getProposalVetoQuorum(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetProposalVetoQuorum(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getProposalVetoQuorum", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetProposalVetoQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7960ee02.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getProposalVetoQuorum(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetProposalVetoQuorum(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getProposalVetoQuorum", proposalID)
}

// UnpackGetProposalVetoQuorum is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7960ee02.
//
// Solidity: function getProposalVetoQuorum(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetProposalVetoQuorum(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getProposalVetoQuorum", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetProposer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe14bd874.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getProposer(uint256 _proposalID) view returns(address)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetProposer(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getProposer", proposalID)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetProposer(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getProposer", proposalID)
}

// UnpackGetProposer is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe14bd874.
//
// Solidity: function getProposer(uint256 _proposalID) view returns(address)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetProposer(data []byte) (common.Address, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getProposer", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetReceiptDirection is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x021eca58.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getReceiptDirection(uint256 _proposalID, address _nodeAddress) view returns(uint8)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetReceiptDirection(proposalID *big.Int, nodeAddress common.Address) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getReceiptDirection", proposalID, nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetReceiptDirection is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x021eca58.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getReceiptDirection(uint256 _proposalID, address _nodeAddress) view returns(uint8)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetReceiptDirection(proposalID *big.Int, nodeAddress common.Address) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getReceiptDirection", proposalID, nodeAddress)
}

// UnpackGetReceiptDirection is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x021eca58.
//
// Solidity: function getReceiptDirection(uint256 _proposalID, address _nodeAddress) view returns(uint8)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetReceiptDirection(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getReceiptDirection", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackGetReceiptHasVoted is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23d44f0d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getReceiptHasVoted(uint256 _proposalID, address _nodeAddress) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetReceiptHasVoted(proposalID *big.Int, nodeAddress common.Address) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getReceiptHasVoted", proposalID, nodeAddress)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetReceiptHasVoted(proposalID *big.Int, nodeAddress common.Address) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getReceiptHasVoted", proposalID, nodeAddress)
}

// UnpackGetReceiptHasVoted is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x23d44f0d.
//
// Solidity: function getReceiptHasVoted(uint256 _proposalID, address _nodeAddress) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetReceiptHasVoted(data []byte) (bool, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getReceiptHasVoted", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetReceiptHasVotedPhase1 is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x58590de3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getReceiptHasVotedPhase1(uint256 _proposalID, address _nodeAddress) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetReceiptHasVotedPhase1(proposalID *big.Int, nodeAddress common.Address) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getReceiptHasVotedPhase1", proposalID, nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetReceiptHasVotedPhase1 is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x58590de3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getReceiptHasVotedPhase1(uint256 _proposalID, address _nodeAddress) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetReceiptHasVotedPhase1(proposalID *big.Int, nodeAddress common.Address) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getReceiptHasVotedPhase1", proposalID, nodeAddress)
}

// UnpackGetReceiptHasVotedPhase1 is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x58590de3.
//
// Solidity: function getReceiptHasVotedPhase1(uint256 _proposalID, address _nodeAddress) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetReceiptHasVotedPhase1(data []byte) (bool, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getReceiptHasVotedPhase1", data)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetStart(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getStart", proposalID)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetStart(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getStart", proposalID)
}

// UnpackGetStart is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5bc22d1b.
//
// Solidity: function getStart(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetStart(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getStart", data)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetState(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getState", proposalID)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetState(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getState", proposalID)
}

// UnpackGetState is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x44c9af28.
//
// Solidity: function getState(uint256 _proposalID) view returns(uint8)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetState(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getState", data)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetTotal() []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getTotal")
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetTotal() ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getTotal")
}

// UnpackGetTotal is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x775a25e3.
//
// Solidity: function getTotal() view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetTotal(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getTotal", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVetoQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1709e0e6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVetoQuorum(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetVetoQuorum(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getVetoQuorum", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVetoQuorum is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1709e0e6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVetoQuorum(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetVetoQuorum(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getVetoQuorum", proposalID)
}

// UnpackGetVetoQuorum is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1709e0e6.
//
// Solidity: function getVetoQuorum(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetVetoQuorum(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getVetoQuorum", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVetoed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9de1c862.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVetoed(uint256 _proposalID) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetVetoed(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getVetoed", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVetoed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9de1c862.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVetoed(uint256 _proposalID) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetVetoed(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getVetoed", proposalID)
}

// UnpackGetVetoed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9de1c862.
//
// Solidity: function getVetoed(uint256 _proposalID) view returns(bool)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetVetoed(data []byte) (bool, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getVetoed", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetVotingPowerAbstained is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x716c3f32.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVotingPowerAbstained(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetVotingPowerAbstained(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getVotingPowerAbstained", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVotingPowerAbstained is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x716c3f32.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVotingPowerAbstained(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetVotingPowerAbstained(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getVotingPowerAbstained", proposalID)
}

// UnpackGetVotingPowerAbstained is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x716c3f32.
//
// Solidity: function getVotingPowerAbstained(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetVotingPowerAbstained(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getVotingPowerAbstained", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVotingPowerAgainst is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2cb9186f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVotingPowerAgainst(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetVotingPowerAgainst(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getVotingPowerAgainst", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVotingPowerAgainst is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2cb9186f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVotingPowerAgainst(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetVotingPowerAgainst(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getVotingPowerAgainst", proposalID)
}

// UnpackGetVotingPowerAgainst is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2cb9186f.
//
// Solidity: function getVotingPowerAgainst(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetVotingPowerAgainst(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getVotingPowerAgainst", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVotingPowerFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x80a6cdd4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVotingPowerFor(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetVotingPowerFor(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getVotingPowerFor", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVotingPowerFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x80a6cdd4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVotingPowerFor(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetVotingPowerFor(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getVotingPowerFor", proposalID)
}

// UnpackGetVotingPowerFor is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x80a6cdd4.
//
// Solidity: function getVotingPowerFor(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetVotingPowerFor(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getVotingPowerFor", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVotingPowerRequired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9eb07575.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVotingPowerRequired(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetVotingPowerRequired(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getVotingPowerRequired", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVotingPowerRequired is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9eb07575.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVotingPowerRequired(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetVotingPowerRequired(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getVotingPowerRequired", proposalID)
}

// UnpackGetVotingPowerRequired is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9eb07575.
//
// Solidity: function getVotingPowerRequired(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetVotingPowerRequired(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getVotingPowerRequired", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetVotingPowerVeto is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeb86e7c0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getVotingPowerVeto(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackGetVotingPowerVeto(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("getVotingPowerVeto", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetVotingPowerVeto is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeb86e7c0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getVotingPowerVeto(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackGetVotingPowerVeto(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("getVotingPowerVeto", proposalID)
}

// UnpackGetVotingPowerVeto is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xeb86e7c0.
//
// Solidity: function getVotingPowerVeto(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackGetVotingPowerVeto(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("getVotingPowerVeto", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackOverrideVote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1c15da27.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function overrideVote(uint256 _proposalID, uint8 _voteDirection) returns()
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackOverrideVote(proposalID *big.Int, voteDirection uint8) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("overrideVote", proposalID, voteDirection)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOverrideVote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1c15da27.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function overrideVote(uint256 _proposalID, uint8 _voteDirection) returns()
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackOverrideVote(proposalID *big.Int, voteDirection uint8) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("overrideVote", proposalID, voteDirection)
}

// PackPropose is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x75fc2c13.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function propose(string _proposalMessage, bytes _payload, uint32 _blockNumber, (uint256,bytes32)[] _treeNodes) returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackPropose(proposalMessage string, payload []byte, blockNumber uint32, treeNodes []TypesNode) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("propose", proposalMessage, payload, blockNumber, treeNodes)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPropose is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x75fc2c13.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function propose(string _proposalMessage, bytes _payload, uint32 _blockNumber, (uint256,bytes32)[] _treeNodes) returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackPropose(proposalMessage string, payload []byte, blockNumber uint32, treeNodes []TypesNode) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("propose", proposalMessage, payload, blockNumber, treeNodes)
}

// UnpackPropose is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x75fc2c13.
//
// Solidity: function propose(string _proposalMessage, bytes _payload, uint32 _blockNumber, (uint256,bytes32)[] _treeNodes) returns(uint256)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackPropose(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("propose", data)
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackVersion() []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("version")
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
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackVersion() ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolProposal.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackVote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb5171d19.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function vote(uint256 _proposalID, uint8 _voteDirection, uint256 _votingPower, uint256 _nodeIndex, (uint256,bytes32)[] _witness) returns()
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) PackVote(proposalID *big.Int, voteDirection uint8, votingPower *big.Int, nodeIndex *big.Int, witness []TypesNode) []byte {
	enc, err := rocketDAOProtocolProposal.abi.Pack("vote", proposalID, voteDirection, votingPower, nodeIndex, witness)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb5171d19.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function vote(uint256 _proposalID, uint8 _voteDirection, uint256 _votingPower, uint256 _nodeIndex, (uint256,bytes32)[] _witness) returns()
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) TryPackVote(proposalID *big.Int, voteDirection uint8, votingPower *big.Int, nodeIndex *big.Int, witness []TypesNode) ([]byte, error) {
	return rocketDAOProtocolProposal.abi.Pack("vote", proposalID, voteDirection, votingPower, nodeIndex, witness)
}

// RocketDAOProtocolProposalProposalAdded represents a ProposalAdded event raised by the RocketDAOProtocolProposal contract.
type RocketDAOProtocolProposalProposalAdded struct {
	Proposer   common.Address
	ProposalID *big.Int
	Payload    []byte
	Time       *big.Int
	Raw        *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalProposalAddedEventName = "ProposalAdded"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalProposalAdded) ContractEventName() string {
	return RocketDAOProtocolProposalProposalAddedEventName
}

// UnpackProposalAddedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalAdded(address indexed proposer, uint256 indexed proposalID, bytes payload, uint256 time)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackProposalAddedEvent(log *types.Log) (*RocketDAOProtocolProposalProposalAdded, error) {
	event := "ProposalAdded"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposal.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalProposalAdded)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposal.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposal.abi.Events[event].Inputs {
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

// RocketDAOProtocolProposalProposalDestroyed represents a ProposalDestroyed event raised by the RocketDAOProtocolProposal contract.
type RocketDAOProtocolProposalProposalDestroyed struct {
	ProposalID *big.Int
	Time       *big.Int
	Raw        *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalProposalDestroyedEventName = "ProposalDestroyed"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalProposalDestroyed) ContractEventName() string {
	return RocketDAOProtocolProposalProposalDestroyedEventName
}

// UnpackProposalDestroyedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalDestroyed(uint256 indexed proposalID, uint256 time)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackProposalDestroyedEvent(log *types.Log) (*RocketDAOProtocolProposalProposalDestroyed, error) {
	event := "ProposalDestroyed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposal.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalProposalDestroyed)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposal.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposal.abi.Events[event].Inputs {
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

// RocketDAOProtocolProposalProposalExecuted represents a ProposalExecuted event raised by the RocketDAOProtocolProposal contract.
type RocketDAOProtocolProposalProposalExecuted struct {
	ProposalID *big.Int
	Executor   common.Address
	Time       *big.Int
	Raw        *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalProposalExecutedEventName = "ProposalExecuted"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalProposalExecuted) ContractEventName() string {
	return RocketDAOProtocolProposalProposalExecutedEventName
}

// UnpackProposalExecutedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalExecuted(uint256 indexed proposalID, address indexed executor, uint256 time)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackProposalExecutedEvent(log *types.Log) (*RocketDAOProtocolProposalProposalExecuted, error) {
	event := "ProposalExecuted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposal.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalProposalExecuted)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposal.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposal.abi.Events[event].Inputs {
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

// RocketDAOProtocolProposalProposalFinalised represents a ProposalFinalised event raised by the RocketDAOProtocolProposal contract.
type RocketDAOProtocolProposalProposalFinalised struct {
	ProposalID *big.Int
	Executor   common.Address
	Time       *big.Int
	Raw        *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalProposalFinalisedEventName = "ProposalFinalised"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalProposalFinalised) ContractEventName() string {
	return RocketDAOProtocolProposalProposalFinalisedEventName
}

// UnpackProposalFinalisedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalFinalised(uint256 indexed proposalID, address indexed executor, uint256 time)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackProposalFinalisedEvent(log *types.Log) (*RocketDAOProtocolProposalProposalFinalised, error) {
	event := "ProposalFinalised"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposal.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalProposalFinalised)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposal.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposal.abi.Events[event].Inputs {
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

// RocketDAOProtocolProposalProposalVoteOverridden represents a ProposalVoteOverridden event raised by the RocketDAOProtocolProposal contract.
type RocketDAOProtocolProposalProposalVoteOverridden struct {
	ProposalID  *big.Int
	Delegate    common.Address
	Voter       common.Address
	VotingPower *big.Int
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalProposalVoteOverriddenEventName = "ProposalVoteOverridden"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalProposalVoteOverridden) ContractEventName() string {
	return RocketDAOProtocolProposalProposalVoteOverriddenEventName
}

// UnpackProposalVoteOverriddenEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalVoteOverridden(uint256 indexed proposalID, address indexed delegate, address indexed voter, uint256 votingPower, uint256 time)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackProposalVoteOverriddenEvent(log *types.Log) (*RocketDAOProtocolProposalProposalVoteOverridden, error) {
	event := "ProposalVoteOverridden"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposal.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalProposalVoteOverridden)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposal.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposal.abi.Events[event].Inputs {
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

// RocketDAOProtocolProposalProposalVoted represents a ProposalVoted event raised by the RocketDAOProtocolProposal contract.
type RocketDAOProtocolProposalProposalVoted struct {
	ProposalID  *big.Int
	Voter       common.Address
	Direction   uint8
	VotingPower *big.Int
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolProposalProposalVotedEventName = "ProposalVoted"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolProposalProposalVoted) ContractEventName() string {
	return RocketDAOProtocolProposalProposalVotedEventName
}

// UnpackProposalVotedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalVoted(uint256 indexed proposalID, address indexed voter, uint8 direction, uint256 votingPower, uint256 time)
func (rocketDAOProtocolProposal *RocketDAOProtocolProposal) UnpackProposalVotedEvent(log *types.Log) (*RocketDAOProtocolProposalProposalVoted, error) {
	event := "ProposalVoted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolProposal.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolProposalProposalVoted)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolProposal.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolProposal.abi.Events[event].Inputs {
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
