// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketmerkledistributormainnet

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

// Claim is an auto generated low-level Go binding around an user-defined struct.
type Claim struct {
	RewardIndex            *big.Int
	AmountRPL              *big.Int
	AmountSmoothingPoolETH *big.Int
	AmountVoterETH         *big.Int
	MerkleProof            [][32]byte
}

// RocketMerkleDistributorMainnetMetaData contains all meta data concerning the RocketMerkleDistributorMainnet contract.
var RocketMerkleDistributorMainnetMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"claimer\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"rewardIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountRPL\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountSmoothingPoolETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountVoterETH\",\"type\":\"uint256\"},{\"internalType\":\"bytes32[]\",\"name\":\"merkleProof\",\"type\":\"bytes32[]\"}],\"indexed\":false,\"internalType\":\"structClaim[]\",\"name\":\"claims\",\"type\":\"tuple[]\"}],\"name\":\"RewardsClaimed\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"rewardIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountRPL\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountSmoothingPoolETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountVoterETH\",\"type\":\"uint256\"},{\"internalType\":\"bytes32[]\",\"name\":\"merkleProof\",\"type\":\"bytes32[]\"}],\"internalType\":\"structClaim[]\",\"name\":\"_claims\",\"type\":\"tuple[]\"}],\"name\":\"claim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"rewardIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountRPL\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountSmoothingPoolETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountVoterETH\",\"type\":\"uint256\"},{\"internalType\":\"bytes32[]\",\"name\":\"merkleProof\",\"type\":\"bytes32[]\"}],\"internalType\":\"structClaim[]\",\"name\":\"_claims\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"_stakeAmount\",\"type\":\"uint256\"}],\"name\":\"claimAndStake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"claimOutstandingEth\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"getOutstandingEth\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initialise\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_rewardIndex\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_claimer\",\"type\":\"address\"}],\"name\":\"isClaimed\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"receiveVaultWithdrawalETH\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_rewardIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_treeVersion\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"_root\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"_rewardsRPL\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_rewardsETH\",\"type\":\"uint256\"}],\"name\":\"relayRewards\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "RocketMerkleDistributorMainnet",
}

// RocketMerkleDistributorMainnet is an auto generated Go binding around an Ethereum contract.
type RocketMerkleDistributorMainnet struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketMerkleDistributorMainnet) GetABI() abi.ABI {
	return c.abi
}

// NewRocketMerkleDistributorMainnet creates a new instance of RocketMerkleDistributorMainnet.
func NewRocketMerkleDistributorMainnet() *RocketMerkleDistributorMainnet {
	parsed, err := RocketMerkleDistributorMainnetMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketMerkleDistributorMainnet{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketMerkleDistributorMainnet) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketMerkleDistributorMainnet.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf3cd7686.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function claim(address _nodeAddress, (uint256,uint256,uint256,uint256,bytes32[])[] _claims) returns()
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) PackClaim(nodeAddress common.Address, claims []Claim) []byte {
	enc, err := rocketMerkleDistributorMainnet.abi.Pack("claim", nodeAddress, claims)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf3cd7686.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function claim(address _nodeAddress, (uint256,uint256,uint256,uint256,bytes32[])[] _claims) returns()
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) TryPackClaim(nodeAddress common.Address, claims []Claim) ([]byte, error) {
	return rocketMerkleDistributorMainnet.abi.Pack("claim", nodeAddress, claims)
}

// PackClaimAndStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x89dcff7b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function claimAndStake(address _nodeAddress, (uint256,uint256,uint256,uint256,bytes32[])[] _claims, uint256 _stakeAmount) returns()
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) PackClaimAndStake(nodeAddress common.Address, claims []Claim, stakeAmount *big.Int) []byte {
	enc, err := rocketMerkleDistributorMainnet.abi.Pack("claimAndStake", nodeAddress, claims, stakeAmount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackClaimAndStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x89dcff7b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function claimAndStake(address _nodeAddress, (uint256,uint256,uint256,uint256,bytes32[])[] _claims, uint256 _stakeAmount) returns()
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) TryPackClaimAndStake(nodeAddress common.Address, claims []Claim, stakeAmount *big.Int) ([]byte, error) {
	return rocketMerkleDistributorMainnet.abi.Pack("claimAndStake", nodeAddress, claims, stakeAmount)
}

// PackClaimOutstandingEth is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf012062c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function claimOutstandingEth() returns()
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) PackClaimOutstandingEth() []byte {
	enc, err := rocketMerkleDistributorMainnet.abi.Pack("claimOutstandingEth")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackClaimOutstandingEth is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf012062c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function claimOutstandingEth() returns()
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) TryPackClaimOutstandingEth() ([]byte, error) {
	return rocketMerkleDistributorMainnet.abi.Pack("claimOutstandingEth")
}

// PackGetOutstandingEth is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfa8779c8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getOutstandingEth(address _address) view returns(uint256)
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) PackGetOutstandingEth(address common.Address) []byte {
	enc, err := rocketMerkleDistributorMainnet.abi.Pack("getOutstandingEth", address)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetOutstandingEth is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfa8779c8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getOutstandingEth(address _address) view returns(uint256)
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) TryPackGetOutstandingEth(address common.Address) ([]byte, error) {
	return rocketMerkleDistributorMainnet.abi.Pack("getOutstandingEth", address)
}

// UnpackGetOutstandingEth is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfa8779c8.
//
// Solidity: function getOutstandingEth(address _address) view returns(uint256)
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) UnpackGetOutstandingEth(data []byte) (*big.Int, error) {
	out, err := rocketMerkleDistributorMainnet.abi.Unpack("getOutstandingEth", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackInitialise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x592e6f59.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function initialise() returns()
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) PackInitialise() []byte {
	enc, err := rocketMerkleDistributorMainnet.abi.Pack("initialise")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackInitialise is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x592e6f59.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function initialise() returns()
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) TryPackInitialise() ([]byte, error) {
	return rocketMerkleDistributorMainnet.abi.Pack("initialise")
}

// PackIsClaimed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd2ef0795.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isClaimed(uint256 _rewardIndex, address _claimer) view returns(bool)
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) PackIsClaimed(rewardIndex *big.Int, claimer common.Address) []byte {
	enc, err := rocketMerkleDistributorMainnet.abi.Pack("isClaimed", rewardIndex, claimer)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsClaimed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd2ef0795.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isClaimed(uint256 _rewardIndex, address _claimer) view returns(bool)
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) TryPackIsClaimed(rewardIndex *big.Int, claimer common.Address) ([]byte, error) {
	return rocketMerkleDistributorMainnet.abi.Pack("isClaimed", rewardIndex, claimer)
}

// UnpackIsClaimed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd2ef0795.
//
// Solidity: function isClaimed(uint256 _rewardIndex, address _claimer) view returns(bool)
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) UnpackIsClaimed(data []byte) (bool, error) {
	out, err := rocketMerkleDistributorMainnet.abi.Unpack("isClaimed", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackReceiveVaultWithdrawalETH is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc095415d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function receiveVaultWithdrawalETH() payable returns()
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) PackReceiveVaultWithdrawalETH() []byte {
	enc, err := rocketMerkleDistributorMainnet.abi.Pack("receiveVaultWithdrawalETH")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackReceiveVaultWithdrawalETH is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc095415d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function receiveVaultWithdrawalETH() payable returns()
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) TryPackReceiveVaultWithdrawalETH() ([]byte, error) {
	return rocketMerkleDistributorMainnet.abi.Pack("receiveVaultWithdrawalETH")
}

// PackRelayRewards is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x44701afb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function relayRewards(uint256 _rewardIndex, uint256 _treeVersion, bytes32 _root, uint256 _rewardsRPL, uint256 _rewardsETH) returns()
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) PackRelayRewards(rewardIndex *big.Int, treeVersion *big.Int, root [32]byte, rewardsRPL *big.Int, rewardsETH *big.Int) []byte {
	enc, err := rocketMerkleDistributorMainnet.abi.Pack("relayRewards", rewardIndex, treeVersion, root, rewardsRPL, rewardsETH)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRelayRewards is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x44701afb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function relayRewards(uint256 _rewardIndex, uint256 _treeVersion, bytes32 _root, uint256 _rewardsRPL, uint256 _rewardsETH) returns()
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) TryPackRelayRewards(rewardIndex *big.Int, treeVersion *big.Int, root [32]byte, rewardsRPL *big.Int, rewardsETH *big.Int) ([]byte, error) {
	return rocketMerkleDistributorMainnet.abi.Pack("relayRewards", rewardIndex, treeVersion, root, rewardsRPL, rewardsETH)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) PackVersion() []byte {
	enc, err := rocketMerkleDistributorMainnet.abi.Pack("version")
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
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) TryPackVersion() ([]byte, error) {
	return rocketMerkleDistributorMainnet.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketMerkleDistributorMainnet.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketMerkleDistributorMainnetRewardsClaimed represents a RewardsClaimed event raised by the RocketMerkleDistributorMainnet contract.
type RocketMerkleDistributorMainnetRewardsClaimed struct {
	Claimer common.Address
	Claims  []Claim
	Raw     *types.Log // Blockchain specific contextual infos
}

const RocketMerkleDistributorMainnetRewardsClaimedEventName = "RewardsClaimed"

// ContractEventName returns the user-defined event name.
func (RocketMerkleDistributorMainnetRewardsClaimed) ContractEventName() string {
	return RocketMerkleDistributorMainnetRewardsClaimedEventName
}

// UnpackRewardsClaimedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RewardsClaimed(address indexed claimer, (uint256,uint256,uint256,uint256,bytes32[])[] claims)
func (rocketMerkleDistributorMainnet *RocketMerkleDistributorMainnet) UnpackRewardsClaimedEvent(log *types.Log) (*RocketMerkleDistributorMainnetRewardsClaimed, error) {
	event := "RewardsClaimed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMerkleDistributorMainnet.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMerkleDistributorMainnetRewardsClaimed)
	if len(log.Data) > 0 {
		if err := rocketMerkleDistributorMainnet.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMerkleDistributorMainnet.abi.Events[event].Inputs {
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
