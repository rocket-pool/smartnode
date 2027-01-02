// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaosecurityupgrade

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

// RocketDAOSecurityUpgradeMetaData contains all meta data concerning the RocketDAOSecurityUpgrade contract.
var RocketDAOSecurityUpgradeMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"cancel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"execute\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_upgradeProposalID\",\"type\":\"uint256\"}],\"name\":\"proposalVeto\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_proposalMessage\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_upgradeProposalID\",\"type\":\"uint256\"}],\"name\":\"proposeVeto\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"_support\",\"type\":\"bool\"}],\"name\":\"vote\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "RocketDAOSecurityUpgrade",
}

// RocketDAOSecurityUpgrade is an auto generated Go binding around an Ethereum contract.
type RocketDAOSecurityUpgrade struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOSecurityUpgrade) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOSecurityUpgrade creates a new instance of RocketDAOSecurityUpgrade.
func NewRocketDAOSecurityUpgrade() *RocketDAOSecurityUpgrade {
	parsed, err := RocketDAOSecurityUpgradeMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOSecurityUpgrade{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOSecurityUpgrade) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOSecurityUpgrade.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackCancel is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x40e58ee5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function cancel(uint256 _proposalID) returns()
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) PackCancel(proposalID *big.Int) []byte {
	enc, err := rocketDAOSecurityUpgrade.abi.Pack("cancel", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCancel is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x40e58ee5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function cancel(uint256 _proposalID) returns()
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) TryPackCancel(proposalID *big.Int) ([]byte, error) {
	return rocketDAOSecurityUpgrade.abi.Pack("cancel", proposalID)
}

// PackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe0d94c1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function execute(uint256 _proposalID) returns()
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) PackExecute(proposalID *big.Int) []byte {
	enc, err := rocketDAOSecurityUpgrade.abi.Pack("execute", proposalID)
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
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) TryPackExecute(proposalID *big.Int) ([]byte, error) {
	return rocketDAOSecurityUpgrade.abi.Pack("execute", proposalID)
}

// PackProposalVeto is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8c492c37.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposalVeto(uint256 _upgradeProposalID) returns()
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) PackProposalVeto(upgradeProposalID *big.Int) []byte {
	enc, err := rocketDAOSecurityUpgrade.abi.Pack("proposalVeto", upgradeProposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposalVeto is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8c492c37.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposalVeto(uint256 _upgradeProposalID) returns()
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) TryPackProposalVeto(upgradeProposalID *big.Int) ([]byte, error) {
	return rocketDAOSecurityUpgrade.abi.Pack("proposalVeto", upgradeProposalID)
}

// PackProposeVeto is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x374f9b1a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function proposeVeto(string _proposalMessage, uint256 _upgradeProposalID) returns(uint256)
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) PackProposeVeto(proposalMessage string, upgradeProposalID *big.Int) []byte {
	enc, err := rocketDAOSecurityUpgrade.abi.Pack("proposeVeto", proposalMessage, upgradeProposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackProposeVeto is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x374f9b1a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function proposeVeto(string _proposalMessage, uint256 _upgradeProposalID) returns(uint256)
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) TryPackProposeVeto(proposalMessage string, upgradeProposalID *big.Int) ([]byte, error) {
	return rocketDAOSecurityUpgrade.abi.Pack("proposeVeto", proposalMessage, upgradeProposalID)
}

// UnpackProposeVeto is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x374f9b1a.
//
// Solidity: function proposeVeto(string _proposalMessage, uint256 _upgradeProposalID) returns(uint256)
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) UnpackProposeVeto(data []byte) (*big.Int, error) {
	out, err := rocketDAOSecurityUpgrade.abi.Unpack("proposeVeto", data)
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
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) PackVersion() []byte {
	enc, err := rocketDAOSecurityUpgrade.abi.Pack("version")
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
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) TryPackVersion() ([]byte, error) {
	return rocketDAOSecurityUpgrade.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOSecurityUpgrade.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackVote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc9d27afe.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function vote(uint256 _proposalID, bool _support) returns()
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) PackVote(proposalID *big.Int, support bool) []byte {
	enc, err := rocketDAOSecurityUpgrade.abi.Pack("vote", proposalID, support)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc9d27afe.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function vote(uint256 _proposalID, bool _support) returns()
func (rocketDAOSecurityUpgrade *RocketDAOSecurityUpgrade) TryPackVote(proposalID *big.Int, support bool) ([]byte, error) {
	return rocketDAOSecurityUpgrade.abi.Pack("vote", proposalID, support)
}
