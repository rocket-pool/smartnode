// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketdaoprotocolverifier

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

// RocketDAOProtocolVerifierMetaData contains all meta data concerning the RocketDAOProtocolVerifier contract.
var RocketDAOProtocolVerifierMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"proposalID\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"challenger\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"ChallengeSubmitted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"proposalID\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"ProposalBondBurned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"proposalID\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"proposer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"blockNumber\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sum\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"hash\",\"type\":\"bytes32\"}],\"indexed\":false,\"internalType\":\"structTypes.Node\",\"name\":\"root\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sum\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"hash\",\"type\":\"bytes32\"}],\"indexed\":false,\"internalType\":\"structTypes.Node[]\",\"name\":\"treeNodes\",\"type\":\"tuple[]\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"RootSubmitted\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"burnProposalBond\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"_indices\",\"type\":\"uint256[]\"}],\"name\":\"claimBondChallenger\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"_indices\",\"type\":\"uint256[]\"}],\"name\":\"claimBondProposer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sum\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"hash\",\"type\":\"bytes32\"}],\"internalType\":\"structTypes.Node\",\"name\":\"_node\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sum\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"hash\",\"type\":\"bytes32\"}],\"internalType\":\"structTypes.Node[]\",\"name\":\"_witness\",\"type\":\"tuple[]\"}],\"name\":\"createChallenge\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"defeatProposal\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getChallengeBond\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getChallengePeriod\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getChallengeState\",\"outputs\":[{\"internalType\":\"enumTypes.ChallengeState\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getDefeatIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDepthPerRound\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getNode\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sum\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"hash\",\"type\":\"bytes32\"}],\"internalType\":\"structTypes.Node\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"}],\"name\":\"getProposalBond\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_proposer\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"_blockNumber\",\"type\":\"uint32\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sum\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"hash\",\"type\":\"bytes32\"}],\"internalType\":\"structTypes.Node[]\",\"name\":\"_treeNodes\",\"type\":\"tuple[]\"}],\"name\":\"submitProposalRoot\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sum\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"hash\",\"type\":\"bytes32\"}],\"internalType\":\"structTypes.Node[]\",\"name\":\"_nodes\",\"type\":\"tuple[]\"}],\"name\":\"submitRoot\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_voter\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_nodeIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_proposalID\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_votingPower\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sum\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"hash\",\"type\":\"bytes32\"}],\"internalType\":\"structTypes.Node[]\",\"name\":\"_witness\",\"type\":\"tuple[]\"}],\"name\":\"verifyVote\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketDAOProtocolVerifier",
}

// RocketDAOProtocolVerifier is an auto generated Go binding around an Ethereum contract.
type RocketDAOProtocolVerifier struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketDAOProtocolVerifier) GetABI() abi.ABI {
	return c.abi
}

// NewRocketDAOProtocolVerifier creates a new instance of RocketDAOProtocolVerifier.
func NewRocketDAOProtocolVerifier() *RocketDAOProtocolVerifier {
	parsed, err := RocketDAOProtocolVerifierMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketDAOProtocolVerifier{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketDAOProtocolVerifier) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackBurnProposalBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf1149528.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function burnProposalBond(uint256 _proposalID) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackBurnProposalBond(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("burnProposalBond", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBurnProposalBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf1149528.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function burnProposalBond(uint256 _proposalID) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackBurnProposalBond(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("burnProposalBond", proposalID)
}

// PackClaimBondChallenger is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf53b37eb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function claimBondChallenger(uint256 _proposalID, uint256[] _indices) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackClaimBondChallenger(proposalID *big.Int, indices []*big.Int) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("claimBondChallenger", proposalID, indices)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackClaimBondChallenger is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf53b37eb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function claimBondChallenger(uint256 _proposalID, uint256[] _indices) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackClaimBondChallenger(proposalID *big.Int, indices []*big.Int) ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("claimBondChallenger", proposalID, indices)
}

// PackClaimBondProposer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x03ff4664.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function claimBondProposer(uint256 _proposalID, uint256[] _indices) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackClaimBondProposer(proposalID *big.Int, indices []*big.Int) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("claimBondProposer", proposalID, indices)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackClaimBondProposer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x03ff4664.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function claimBondProposer(uint256 _proposalID, uint256[] _indices) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackClaimBondProposer(proposalID *big.Int, indices []*big.Int) ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("claimBondProposer", proposalID, indices)
}

// PackCreateChallenge is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4fc8807c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function createChallenge(uint256 _proposalID, uint256 _index, (uint256,bytes32) _node, (uint256,bytes32)[] _witness) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackCreateChallenge(proposalID *big.Int, index *big.Int, node TypesNode, witness []TypesNode) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("createChallenge", proposalID, index, node, witness)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCreateChallenge is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4fc8807c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function createChallenge(uint256 _proposalID, uint256 _index, (uint256,bytes32) _node, (uint256,bytes32)[] _witness) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackCreateChallenge(proposalID *big.Int, index *big.Int, node TypesNode, witness []TypesNode) ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("createChallenge", proposalID, index, node, witness)
}

// PackDefeatProposal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa300425c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function defeatProposal(uint256 _proposalID, uint256 _index) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackDefeatProposal(proposalID *big.Int, index *big.Int) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("defeatProposal", proposalID, index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDefeatProposal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa300425c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function defeatProposal(uint256 _proposalID, uint256 _index) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackDefeatProposal(proposalID *big.Int, index *big.Int) ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("defeatProposal", proposalID, index)
}

// PackGetChallengeBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x68ced499.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getChallengeBond(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackGetChallengeBond(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("getChallengeBond", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetChallengeBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x68ced499.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getChallengeBond(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackGetChallengeBond(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("getChallengeBond", proposalID)
}

// UnpackGetChallengeBond is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x68ced499.
//
// Solidity: function getChallengeBond(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) UnpackGetChallengeBond(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolVerifier.abi.Unpack("getChallengeBond", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetChallengePeriod is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcb852ce7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getChallengePeriod(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackGetChallengePeriod(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("getChallengePeriod", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetChallengePeriod is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcb852ce7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getChallengePeriod(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackGetChallengePeriod(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("getChallengePeriod", proposalID)
}

// UnpackGetChallengePeriod is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xcb852ce7.
//
// Solidity: function getChallengePeriod(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) UnpackGetChallengePeriod(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolVerifier.abi.Unpack("getChallengePeriod", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetChallengeState is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3c564f0a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getChallengeState(uint256 _proposalID, uint256 _index) view returns(uint8)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackGetChallengeState(proposalID *big.Int, index *big.Int) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("getChallengeState", proposalID, index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetChallengeState is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3c564f0a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getChallengeState(uint256 _proposalID, uint256 _index) view returns(uint8)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackGetChallengeState(proposalID *big.Int, index *big.Int) ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("getChallengeState", proposalID, index)
}

// UnpackGetChallengeState is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3c564f0a.
//
// Solidity: function getChallengeState(uint256 _proposalID, uint256 _index) view returns(uint8)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) UnpackGetChallengeState(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolVerifier.abi.Unpack("getChallengeState", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackGetDefeatIndex is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9e88e00b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDefeatIndex(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackGetDefeatIndex(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("getDefeatIndex", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetDefeatIndex is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9e88e00b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getDefeatIndex(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackGetDefeatIndex(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("getDefeatIndex", proposalID)
}

// UnpackGetDefeatIndex is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9e88e00b.
//
// Solidity: function getDefeatIndex(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) UnpackGetDefeatIndex(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolVerifier.abi.Unpack("getDefeatIndex", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetDepthPerRound is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9d124bc5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDepthPerRound() pure returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackGetDepthPerRound() []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("getDepthPerRound")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetDepthPerRound is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9d124bc5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getDepthPerRound() pure returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackGetDepthPerRound() ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("getDepthPerRound")
}

// UnpackGetDepthPerRound is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9d124bc5.
//
// Solidity: function getDepthPerRound() pure returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) UnpackGetDepthPerRound(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolVerifier.abi.Unpack("getDepthPerRound", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNode is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2dede94.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNode(uint256 _proposalID, uint256 _index) view returns((uint256,bytes32))
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackGetNode(proposalID *big.Int, index *big.Int) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("getNode", proposalID, index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNode is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2dede94.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNode(uint256 _proposalID, uint256 _index) view returns((uint256,bytes32))
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackGetNode(proposalID *big.Int, index *big.Int) ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("getNode", proposalID, index)
}

// UnpackGetNode is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe2dede94.
//
// Solidity: function getNode(uint256 _proposalID, uint256 _index) view returns((uint256,bytes32))
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) UnpackGetNode(data []byte) (TypesNode, error) {
	out, err := rocketDAOProtocolVerifier.abi.Unpack("getNode", data)
	if err != nil {
		return *new(TypesNode), err
	}
	out0 := *abi.ConvertType(out[0], new(TypesNode)).(*TypesNode)
	return out0, nil
}

// PackGetProposalBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb6e19328.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getProposalBond(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackGetProposalBond(proposalID *big.Int) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("getProposalBond", proposalID)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetProposalBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb6e19328.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getProposalBond(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackGetProposalBond(proposalID *big.Int) ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("getProposalBond", proposalID)
}

// UnpackGetProposalBond is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb6e19328.
//
// Solidity: function getProposalBond(uint256 _proposalID) view returns(uint256)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) UnpackGetProposalBond(data []byte) (*big.Int, error) {
	out, err := rocketDAOProtocolVerifier.abi.Unpack("getProposalBond", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackSubmitProposalRoot is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5817abc5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function submitProposalRoot(uint256 _proposalID, address _proposer, uint32 _blockNumber, (uint256,bytes32)[] _treeNodes) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackSubmitProposalRoot(proposalID *big.Int, proposer common.Address, blockNumber uint32, treeNodes []TypesNode) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("submitProposalRoot", proposalID, proposer, blockNumber, treeNodes)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSubmitProposalRoot is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5817abc5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function submitProposalRoot(uint256 _proposalID, address _proposer, uint32 _blockNumber, (uint256,bytes32)[] _treeNodes) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackSubmitProposalRoot(proposalID *big.Int, proposer common.Address, blockNumber uint32, treeNodes []TypesNode) ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("submitProposalRoot", proposalID, proposer, blockNumber, treeNodes)
}

// PackSubmitRoot is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0eb77b4e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function submitRoot(uint256 _proposalID, uint256 _index, (uint256,bytes32)[] _nodes) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackSubmitRoot(proposalID *big.Int, index *big.Int, nodes []TypesNode) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("submitRoot", proposalID, index, nodes)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSubmitRoot is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0eb77b4e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function submitRoot(uint256 _proposalID, uint256 _index, (uint256,bytes32)[] _nodes) returns()
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackSubmitRoot(proposalID *big.Int, index *big.Int, nodes []TypesNode) ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("submitRoot", proposalID, index, nodes)
}

// PackVerifyVote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x011f992f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function verifyVote(address _voter, uint256 _nodeIndex, uint256 _proposalID, uint256 _votingPower, (uint256,bytes32)[] _witness) view returns(bool)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackVerifyVote(voter common.Address, nodeIndex *big.Int, proposalID *big.Int, votingPower *big.Int, witness []TypesNode) []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("verifyVote", voter, nodeIndex, proposalID, votingPower, witness)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVerifyVote is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x011f992f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function verifyVote(address _voter, uint256 _nodeIndex, uint256 _proposalID, uint256 _votingPower, (uint256,bytes32)[] _witness) view returns(bool)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackVerifyVote(voter common.Address, nodeIndex *big.Int, proposalID *big.Int, votingPower *big.Int, witness []TypesNode) ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("verifyVote", voter, nodeIndex, proposalID, votingPower, witness)
}

// UnpackVerifyVote is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x011f992f.
//
// Solidity: function verifyVote(address _voter, uint256 _nodeIndex, uint256 _proposalID, uint256 _votingPower, (uint256,bytes32)[] _witness) view returns(bool)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) UnpackVerifyVote(data []byte) (bool, error) {
	out, err := rocketDAOProtocolVerifier.abi.Unpack("verifyVote", data)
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
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) PackVersion() []byte {
	enc, err := rocketDAOProtocolVerifier.abi.Pack("version")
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
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) TryPackVersion() ([]byte, error) {
	return rocketDAOProtocolVerifier.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketDAOProtocolVerifier.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketDAOProtocolVerifierChallengeSubmitted represents a ChallengeSubmitted event raised by the RocketDAOProtocolVerifier contract.
type RocketDAOProtocolVerifierChallengeSubmitted struct {
	ProposalID *big.Int
	Challenger common.Address
	Index      *big.Int
	Timestamp  *big.Int
	Raw        *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolVerifierChallengeSubmittedEventName = "ChallengeSubmitted"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolVerifierChallengeSubmitted) ContractEventName() string {
	return RocketDAOProtocolVerifierChallengeSubmittedEventName
}

// UnpackChallengeSubmittedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ChallengeSubmitted(uint256 indexed proposalID, address indexed challenger, uint256 index, uint256 timestamp)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) UnpackChallengeSubmittedEvent(log *types.Log) (*RocketDAOProtocolVerifierChallengeSubmitted, error) {
	event := "ChallengeSubmitted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolVerifier.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolVerifierChallengeSubmitted)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolVerifier.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolVerifier.abi.Events[event].Inputs {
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

// RocketDAOProtocolVerifierProposalBondBurned represents a ProposalBondBurned event raised by the RocketDAOProtocolVerifier contract.
type RocketDAOProtocolVerifierProposalBondBurned struct {
	ProposalID *big.Int
	Proposer   common.Address
	Amount     *big.Int
	Timestamp  *big.Int
	Raw        *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolVerifierProposalBondBurnedEventName = "ProposalBondBurned"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolVerifierProposalBondBurned) ContractEventName() string {
	return RocketDAOProtocolVerifierProposalBondBurnedEventName
}

// UnpackProposalBondBurnedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event ProposalBondBurned(uint256 indexed proposalID, address indexed proposer, uint256 amount, uint256 timestamp)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) UnpackProposalBondBurnedEvent(log *types.Log) (*RocketDAOProtocolVerifierProposalBondBurned, error) {
	event := "ProposalBondBurned"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolVerifier.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolVerifierProposalBondBurned)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolVerifier.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolVerifier.abi.Events[event].Inputs {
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

// RocketDAOProtocolVerifierRootSubmitted represents a RootSubmitted event raised by the RocketDAOProtocolVerifier contract.
type RocketDAOProtocolVerifierRootSubmitted struct {
	ProposalID  *big.Int
	Proposer    common.Address
	BlockNumber uint32
	Index       *big.Int
	Root        TypesNode
	TreeNodes   []TypesNode
	Timestamp   *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketDAOProtocolVerifierRootSubmittedEventName = "RootSubmitted"

// ContractEventName returns the user-defined event name.
func (RocketDAOProtocolVerifierRootSubmitted) ContractEventName() string {
	return RocketDAOProtocolVerifierRootSubmittedEventName
}

// UnpackRootSubmittedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RootSubmitted(uint256 indexed proposalID, address indexed proposer, uint32 blockNumber, uint256 index, (uint256,bytes32) root, (uint256,bytes32)[] treeNodes, uint256 timestamp)
func (rocketDAOProtocolVerifier *RocketDAOProtocolVerifier) UnpackRootSubmittedEvent(log *types.Log) (*RocketDAOProtocolVerifierRootSubmitted, error) {
	event := "RootSubmitted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketDAOProtocolVerifier.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketDAOProtocolVerifierRootSubmitted)
	if len(log.Data) > 0 {
		if err := rocketDAOProtocolVerifier.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketDAOProtocolVerifier.abi.Events[event].Inputs {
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
