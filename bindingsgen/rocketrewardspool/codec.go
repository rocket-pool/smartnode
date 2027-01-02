// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketrewardspool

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

// RewardSubmission is an auto generated low-level Go binding around an user-defined struct.
type RewardSubmission struct {
	RewardIndex      *big.Int
	ExecutionBlock   *big.Int
	ConsensusBlock   *big.Int
	MerkleRoot       [32]byte
	IntervalsPassed  *big.Int
	SmoothingPoolETH *big.Int
	TreasuryRPL      *big.Int
	TreasuryETH      *big.Int
	UserETH          *big.Int
	TrustedNodeRPL   []*big.Int
	NodeRPL          []*big.Int
	NodeETH          []*big.Int
}

// RocketRewardsPoolMetaData contains all meta data concerning the RocketRewardsPool contract.
var RocketRewardsPoolMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"rewardIndex\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"rewardIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"executionBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"consensusBlock\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"merkleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"intervalsPassed\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"smoothingPoolETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryRPL\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"userETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"trustedNodeRPL\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"nodeRPL\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"nodeETH\",\"type\":\"uint256[]\"}],\"indexed\":false,\"internalType\":\"structRewardSubmission\",\"name\":\"submission\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"intervalStartTime\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"intervalEndTime\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RewardSnapshot\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"rewardIndex\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"rewardIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"executionBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"consensusBlock\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"merkleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"intervalsPassed\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"smoothingPoolETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryRPL\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"userETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"trustedNodeRPL\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"nodeRPL\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"nodeETH\",\"type\":\"uint256[]\"}],\"indexed\":false,\"internalType\":\"structRewardSubmission\",\"name\":\"submission\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RewardSnapshotSubmitted\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"depositVoterShare\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"rewardIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"executionBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"consensusBlock\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"merkleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"intervalsPassed\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"smoothingPoolETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryRPL\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"userETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"trustedNodeRPL\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"nodeRPL\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"nodeETH\",\"type\":\"uint256[]\"}],\"internalType\":\"structRewardSubmission\",\"name\":\"_submission\",\"type\":\"tuple\"}],\"name\":\"executeRewardSnapshot\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_interval\",\"type\":\"uint256\"}],\"name\":\"getClaimIntervalExecutionAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_interval\",\"type\":\"uint256\"}],\"name\":\"getClaimIntervalExecutionBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getClaimIntervalTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getClaimIntervalTimeStart\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getClaimIntervalsPassed\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_claimingContract\",\"type\":\"string\"}],\"name\":\"getClaimingContractPerc\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string[]\",\"name\":\"_claimingContracts\",\"type\":\"string[]\"}],\"name\":\"getClaimingContractsPerc\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getEthBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPendingETHRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPendingRPLRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPendingVoterShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRPLBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRewardIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"rewardIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"executionBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"consensusBlock\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"merkleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"intervalsPassed\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"smoothingPoolETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryRPL\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"userETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"trustedNodeRPL\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"nodeRPL\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"nodeETH\",\"type\":\"uint256[]\"}],\"internalType\":\"structRewardSubmission\",\"name\":\"_submission\",\"type\":\"tuple\"}],\"name\":\"getSubmissionCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_trustedNodeAddress\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"rewardIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"executionBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"consensusBlock\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"merkleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"intervalsPassed\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"smoothingPoolETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryRPL\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"userETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"trustedNodeRPL\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"nodeRPL\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"nodeETH\",\"type\":\"uint256[]\"}],\"internalType\":\"structRewardSubmission\",\"name\":\"_submission\",\"type\":\"tuple\"}],\"name\":\"getSubmissionFromNodeExists\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_trustedNodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_rewardIndex\",\"type\":\"uint256\"}],\"name\":\"getTrustedNodeSubmitted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"receiveVaultWithdrawalETH\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"rewardIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"executionBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"consensusBlock\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"merkleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"intervalsPassed\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"smoothingPoolETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryRPL\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"treasuryETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"userETH\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"trustedNodeRPL\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"nodeRPL\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"nodeETH\",\"type\":\"uint256[]\"}],\"internalType\":\"structRewardSubmission\",\"name\":\"_submission\",\"type\":\"tuple\"}],\"name\":\"submitRewardSnapshot\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "RocketRewardsPool",
}

// RocketRewardsPool is an auto generated Go binding around an Ethereum contract.
type RocketRewardsPool struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketRewardsPool) GetABI() abi.ABI {
	return c.abi
}

// NewRocketRewardsPool creates a new instance of RocketRewardsPool.
func NewRocketRewardsPool() *RocketRewardsPool {
	parsed, err := RocketRewardsPoolMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketRewardsPool{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketRewardsPool) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketRewardsPool *RocketRewardsPool) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketRewardsPool.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackDepositVoterShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf7b65fb2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function depositVoterShare() payable returns()
func (rocketRewardsPool *RocketRewardsPool) PackDepositVoterShare() []byte {
	enc, err := rocketRewardsPool.abi.Pack("depositVoterShare")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDepositVoterShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf7b65fb2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function depositVoterShare() payable returns()
func (rocketRewardsPool *RocketRewardsPool) TryPackDepositVoterShare() ([]byte, error) {
	return rocketRewardsPool.abi.Pack("depositVoterShare")
}

// PackExecuteRewardSnapshot is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2d9f7b3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function executeRewardSnapshot((uint256,uint256,uint256,bytes32,uint256,uint256,uint256,uint256,uint256,uint256[],uint256[],uint256[]) _submission) returns()
func (rocketRewardsPool *RocketRewardsPool) PackExecuteRewardSnapshot(submission RewardSubmission) []byte {
	enc, err := rocketRewardsPool.abi.Pack("executeRewardSnapshot", submission)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExecuteRewardSnapshot is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2d9f7b3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function executeRewardSnapshot((uint256,uint256,uint256,bytes32,uint256,uint256,uint256,uint256,uint256,uint256[],uint256[],uint256[]) _submission) returns()
func (rocketRewardsPool *RocketRewardsPool) TryPackExecuteRewardSnapshot(submission RewardSubmission) ([]byte, error) {
	return rocketRewardsPool.abi.Pack("executeRewardSnapshot", submission)
}

// PackGetClaimIntervalExecutionAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb0aa28de.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getClaimIntervalExecutionAddress(uint256 _interval) view returns(address)
func (rocketRewardsPool *RocketRewardsPool) PackGetClaimIntervalExecutionAddress(interval *big.Int) []byte {
	enc, err := rocketRewardsPool.abi.Pack("getClaimIntervalExecutionAddress", interval)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetClaimIntervalExecutionAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb0aa28de.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getClaimIntervalExecutionAddress(uint256 _interval) view returns(address)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetClaimIntervalExecutionAddress(interval *big.Int) ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getClaimIntervalExecutionAddress", interval)
}

// UnpackGetClaimIntervalExecutionAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb0aa28de.
//
// Solidity: function getClaimIntervalExecutionAddress(uint256 _interval) view returns(address)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetClaimIntervalExecutionAddress(data []byte) (common.Address, error) {
	out, err := rocketRewardsPool.abi.Unpack("getClaimIntervalExecutionAddress", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetClaimIntervalExecutionBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xab772cb1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getClaimIntervalExecutionBlock(uint256 _interval) view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) PackGetClaimIntervalExecutionBlock(interval *big.Int) []byte {
	enc, err := rocketRewardsPool.abi.Pack("getClaimIntervalExecutionBlock", interval)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetClaimIntervalExecutionBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xab772cb1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getClaimIntervalExecutionBlock(uint256 _interval) view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetClaimIntervalExecutionBlock(interval *big.Int) ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getClaimIntervalExecutionBlock", interval)
}

// UnpackGetClaimIntervalExecutionBlock is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xab772cb1.
//
// Solidity: function getClaimIntervalExecutionBlock(uint256 _interval) view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetClaimIntervalExecutionBlock(data []byte) (*big.Int, error) {
	out, err := rocketRewardsPool.abi.Unpack("getClaimIntervalExecutionBlock", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetClaimIntervalTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x50a2f7e5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getClaimIntervalTime() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) PackGetClaimIntervalTime() []byte {
	enc, err := rocketRewardsPool.abi.Pack("getClaimIntervalTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetClaimIntervalTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x50a2f7e5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getClaimIntervalTime() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetClaimIntervalTime() ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getClaimIntervalTime")
}

// UnpackGetClaimIntervalTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x50a2f7e5.
//
// Solidity: function getClaimIntervalTime() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetClaimIntervalTime(data []byte) (*big.Int, error) {
	out, err := rocketRewardsPool.abi.Unpack("getClaimIntervalTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetClaimIntervalTimeStart is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xba34cb4b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getClaimIntervalTimeStart() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) PackGetClaimIntervalTimeStart() []byte {
	enc, err := rocketRewardsPool.abi.Pack("getClaimIntervalTimeStart")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetClaimIntervalTimeStart is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xba34cb4b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getClaimIntervalTimeStart() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetClaimIntervalTimeStart() ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getClaimIntervalTimeStart")
}

// UnpackGetClaimIntervalTimeStart is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xba34cb4b.
//
// Solidity: function getClaimIntervalTimeStart() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetClaimIntervalTimeStart(data []byte) (*big.Int, error) {
	out, err := rocketRewardsPool.abi.Unpack("getClaimIntervalTimeStart", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetClaimIntervalsPassed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x043877d0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getClaimIntervalsPassed() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) PackGetClaimIntervalsPassed() []byte {
	enc, err := rocketRewardsPool.abi.Pack("getClaimIntervalsPassed")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetClaimIntervalsPassed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x043877d0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getClaimIntervalsPassed() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetClaimIntervalsPassed() ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getClaimIntervalsPassed")
}

// UnpackGetClaimIntervalsPassed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x043877d0.
//
// Solidity: function getClaimIntervalsPassed() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetClaimIntervalsPassed(data []byte) (*big.Int, error) {
	out, err := rocketRewardsPool.abi.Unpack("getClaimIntervalsPassed", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetClaimingContractPerc is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf6a3f6ef.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getClaimingContractPerc(string _claimingContract) view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) PackGetClaimingContractPerc(claimingContract string) []byte {
	enc, err := rocketRewardsPool.abi.Pack("getClaimingContractPerc", claimingContract)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetClaimingContractPerc is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf6a3f6ef.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getClaimingContractPerc(string _claimingContract) view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetClaimingContractPerc(claimingContract string) ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getClaimingContractPerc", claimingContract)
}

// UnpackGetClaimingContractPerc is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf6a3f6ef.
//
// Solidity: function getClaimingContractPerc(string _claimingContract) view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetClaimingContractPerc(data []byte) (*big.Int, error) {
	out, err := rocketRewardsPool.abi.Unpack("getClaimingContractPerc", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetClaimingContractsPerc is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcdfd4e1c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getClaimingContractsPerc(string[] _claimingContracts) view returns(uint256[])
func (rocketRewardsPool *RocketRewardsPool) PackGetClaimingContractsPerc(claimingContracts []string) []byte {
	enc, err := rocketRewardsPool.abi.Pack("getClaimingContractsPerc", claimingContracts)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetClaimingContractsPerc is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcdfd4e1c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getClaimingContractsPerc(string[] _claimingContracts) view returns(uint256[])
func (rocketRewardsPool *RocketRewardsPool) TryPackGetClaimingContractsPerc(claimingContracts []string) ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getClaimingContractsPerc", claimingContracts)
}

// UnpackGetClaimingContractsPerc is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xcdfd4e1c.
//
// Solidity: function getClaimingContractsPerc(string[] _claimingContracts) view returns(uint256[])
func (rocketRewardsPool *RocketRewardsPool) UnpackGetClaimingContractsPerc(data []byte) ([]*big.Int, error) {
	out, err := rocketRewardsPool.abi.Unpack("getClaimingContractsPerc", data)
	if err != nil {
		return *new([]*big.Int), err
	}
	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)
	return out0, nil
}

// PackGetEthBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70ed0ada.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getEthBalance() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) PackGetEthBalance() []byte {
	enc, err := rocketRewardsPool.abi.Pack("getEthBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetEthBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70ed0ada.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getEthBalance() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetEthBalance() ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getEthBalance")
}

// UnpackGetEthBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70ed0ada.
//
// Solidity: function getEthBalance() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetEthBalance(data []byte) (*big.Int, error) {
	out, err := rocketRewardsPool.abi.Unpack("getEthBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPendingETHRewards is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb81bda51.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPendingETHRewards() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) PackGetPendingETHRewards() []byte {
	enc, err := rocketRewardsPool.abi.Pack("getPendingETHRewards")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPendingETHRewards is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb81bda51.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPendingETHRewards() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetPendingETHRewards() ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getPendingETHRewards")
}

// UnpackGetPendingETHRewards is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb81bda51.
//
// Solidity: function getPendingETHRewards() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetPendingETHRewards(data []byte) (*big.Int, error) {
	out, err := rocketRewardsPool.abi.Unpack("getPendingETHRewards", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPendingRPLRewards is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7425f1e7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPendingRPLRewards() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) PackGetPendingRPLRewards() []byte {
	enc, err := rocketRewardsPool.abi.Pack("getPendingRPLRewards")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPendingRPLRewards is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7425f1e7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPendingRPLRewards() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetPendingRPLRewards() ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getPendingRPLRewards")
}

// UnpackGetPendingRPLRewards is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7425f1e7.
//
// Solidity: function getPendingRPLRewards() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetPendingRPLRewards(data []byte) (*big.Int, error) {
	out, err := rocketRewardsPool.abi.Unpack("getPendingRPLRewards", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPendingVoterShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf96fef66.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPendingVoterShare() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) PackGetPendingVoterShare() []byte {
	enc, err := rocketRewardsPool.abi.Pack("getPendingVoterShare")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPendingVoterShare is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf96fef66.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPendingVoterShare() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetPendingVoterShare() ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getPendingVoterShare")
}

// UnpackGetPendingVoterShare is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf96fef66.
//
// Solidity: function getPendingVoterShare() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetPendingVoterShare(data []byte) (*big.Int, error) {
	out, err := rocketRewardsPool.abi.Unpack("getPendingVoterShare", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRPLBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2198e62c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRPLBalance() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) PackGetRPLBalance() []byte {
	enc, err := rocketRewardsPool.abi.Pack("getRPLBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRPLBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2198e62c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRPLBalance() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetRPLBalance() ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getRPLBalance")
}

// UnpackGetRPLBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2198e62c.
//
// Solidity: function getRPLBalance() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetRPLBalance(data []byte) (*big.Int, error) {
	out, err := rocketRewardsPool.abi.Unpack("getRPLBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRewardIndex is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf21c150c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRewardIndex() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) PackGetRewardIndex() []byte {
	enc, err := rocketRewardsPool.abi.Pack("getRewardIndex")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRewardIndex is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf21c150c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRewardIndex() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetRewardIndex() ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getRewardIndex")
}

// UnpackGetRewardIndex is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf21c150c.
//
// Solidity: function getRewardIndex() view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetRewardIndex(data []byte) (*big.Int, error) {
	out, err := rocketRewardsPool.abi.Unpack("getRewardIndex", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetSubmissionCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5f3c56f7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSubmissionCount((uint256,uint256,uint256,bytes32,uint256,uint256,uint256,uint256,uint256,uint256[],uint256[],uint256[]) _submission) view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) PackGetSubmissionCount(submission RewardSubmission) []byte {
	enc, err := rocketRewardsPool.abi.Pack("getSubmissionCount", submission)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSubmissionCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5f3c56f7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSubmissionCount((uint256,uint256,uint256,bytes32,uint256,uint256,uint256,uint256,uint256,uint256[],uint256[],uint256[]) _submission) view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetSubmissionCount(submission RewardSubmission) ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getSubmissionCount", submission)
}

// UnpackGetSubmissionCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5f3c56f7.
//
// Solidity: function getSubmissionCount((uint256,uint256,uint256,bytes32,uint256,uint256,uint256,uint256,uint256,uint256[],uint256[],uint256[]) _submission) view returns(uint256)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetSubmissionCount(data []byte) (*big.Int, error) {
	out, err := rocketRewardsPool.abi.Unpack("getSubmissionCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetSubmissionFromNodeExists is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0febabeb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getSubmissionFromNodeExists(address _trustedNodeAddress, (uint256,uint256,uint256,bytes32,uint256,uint256,uint256,uint256,uint256,uint256[],uint256[],uint256[]) _submission) view returns(bool)
func (rocketRewardsPool *RocketRewardsPool) PackGetSubmissionFromNodeExists(trustedNodeAddress common.Address, submission RewardSubmission) []byte {
	enc, err := rocketRewardsPool.abi.Pack("getSubmissionFromNodeExists", trustedNodeAddress, submission)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetSubmissionFromNodeExists is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0febabeb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getSubmissionFromNodeExists(address _trustedNodeAddress, (uint256,uint256,uint256,bytes32,uint256,uint256,uint256,uint256,uint256,uint256[],uint256[],uint256[]) _submission) view returns(bool)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetSubmissionFromNodeExists(trustedNodeAddress common.Address, submission RewardSubmission) ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getSubmissionFromNodeExists", trustedNodeAddress, submission)
}

// UnpackGetSubmissionFromNodeExists is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0febabeb.
//
// Solidity: function getSubmissionFromNodeExists(address _trustedNodeAddress, (uint256,uint256,uint256,bytes32,uint256,uint256,uint256,uint256,uint256,uint256[],uint256[],uint256[]) _submission) view returns(bool)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetSubmissionFromNodeExists(data []byte) (bool, error) {
	out, err := rocketRewardsPool.abi.Unpack("getSubmissionFromNodeExists", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetTrustedNodeSubmitted is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x204e2a0a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTrustedNodeSubmitted(address _trustedNodeAddress, uint256 _rewardIndex) view returns(bool)
func (rocketRewardsPool *RocketRewardsPool) PackGetTrustedNodeSubmitted(trustedNodeAddress common.Address, rewardIndex *big.Int) []byte {
	enc, err := rocketRewardsPool.abi.Pack("getTrustedNodeSubmitted", trustedNodeAddress, rewardIndex)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTrustedNodeSubmitted is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x204e2a0a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTrustedNodeSubmitted(address _trustedNodeAddress, uint256 _rewardIndex) view returns(bool)
func (rocketRewardsPool *RocketRewardsPool) TryPackGetTrustedNodeSubmitted(trustedNodeAddress common.Address, rewardIndex *big.Int) ([]byte, error) {
	return rocketRewardsPool.abi.Pack("getTrustedNodeSubmitted", trustedNodeAddress, rewardIndex)
}

// UnpackGetTrustedNodeSubmitted is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x204e2a0a.
//
// Solidity: function getTrustedNodeSubmitted(address _trustedNodeAddress, uint256 _rewardIndex) view returns(bool)
func (rocketRewardsPool *RocketRewardsPool) UnpackGetTrustedNodeSubmitted(data []byte) (bool, error) {
	out, err := rocketRewardsPool.abi.Unpack("getTrustedNodeSubmitted", data)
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
func (rocketRewardsPool *RocketRewardsPool) PackReceiveVaultWithdrawalETH() []byte {
	enc, err := rocketRewardsPool.abi.Pack("receiveVaultWithdrawalETH")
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
func (rocketRewardsPool *RocketRewardsPool) TryPackReceiveVaultWithdrawalETH() ([]byte, error) {
	return rocketRewardsPool.abi.Pack("receiveVaultWithdrawalETH")
}

// PackSubmitRewardSnapshot is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5af3ad5d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function submitRewardSnapshot((uint256,uint256,uint256,bytes32,uint256,uint256,uint256,uint256,uint256,uint256[],uint256[],uint256[]) _submission) returns()
func (rocketRewardsPool *RocketRewardsPool) PackSubmitRewardSnapshot(submission RewardSubmission) []byte {
	enc, err := rocketRewardsPool.abi.Pack("submitRewardSnapshot", submission)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSubmitRewardSnapshot is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5af3ad5d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function submitRewardSnapshot((uint256,uint256,uint256,bytes32,uint256,uint256,uint256,uint256,uint256,uint256[],uint256[],uint256[]) _submission) returns()
func (rocketRewardsPool *RocketRewardsPool) TryPackSubmitRewardSnapshot(submission RewardSubmission) ([]byte, error) {
	return rocketRewardsPool.abi.Pack("submitRewardSnapshot", submission)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketRewardsPool *RocketRewardsPool) PackVersion() []byte {
	enc, err := rocketRewardsPool.abi.Pack("version")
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
func (rocketRewardsPool *RocketRewardsPool) TryPackVersion() ([]byte, error) {
	return rocketRewardsPool.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketRewardsPool *RocketRewardsPool) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketRewardsPool.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketRewardsPoolRewardSnapshot represents a RewardSnapshot event raised by the RocketRewardsPool contract.
type RocketRewardsPoolRewardSnapshot struct {
	RewardIndex       *big.Int
	Submission        RewardSubmission
	IntervalStartTime *big.Int
	IntervalEndTime   *big.Int
	Time              *big.Int
	Raw               *types.Log // Blockchain specific contextual infos
}

const RocketRewardsPoolRewardSnapshotEventName = "RewardSnapshot"

// ContractEventName returns the user-defined event name.
func (RocketRewardsPoolRewardSnapshot) ContractEventName() string {
	return RocketRewardsPoolRewardSnapshotEventName
}

// UnpackRewardSnapshotEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RewardSnapshot(uint256 indexed rewardIndex, (uint256,uint256,uint256,bytes32,uint256,uint256,uint256,uint256,uint256,uint256[],uint256[],uint256[]) submission, uint256 intervalStartTime, uint256 intervalEndTime, uint256 time)
func (rocketRewardsPool *RocketRewardsPool) UnpackRewardSnapshotEvent(log *types.Log) (*RocketRewardsPoolRewardSnapshot, error) {
	event := "RewardSnapshot"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketRewardsPool.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketRewardsPoolRewardSnapshot)
	if len(log.Data) > 0 {
		if err := rocketRewardsPool.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketRewardsPool.abi.Events[event].Inputs {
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

// RocketRewardsPoolRewardSnapshotSubmitted represents a RewardSnapshotSubmitted event raised by the RocketRewardsPool contract.
type RocketRewardsPoolRewardSnapshotSubmitted struct {
	From        common.Address
	RewardIndex *big.Int
	Submission  RewardSubmission
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketRewardsPoolRewardSnapshotSubmittedEventName = "RewardSnapshotSubmitted"

// ContractEventName returns the user-defined event name.
func (RocketRewardsPoolRewardSnapshotSubmitted) ContractEventName() string {
	return RocketRewardsPoolRewardSnapshotSubmittedEventName
}

// UnpackRewardSnapshotSubmittedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RewardSnapshotSubmitted(address indexed from, uint256 indexed rewardIndex, (uint256,uint256,uint256,bytes32,uint256,uint256,uint256,uint256,uint256,uint256[],uint256[],uint256[]) submission, uint256 time)
func (rocketRewardsPool *RocketRewardsPool) UnpackRewardSnapshotSubmittedEvent(log *types.Log) (*RocketRewardsPoolRewardSnapshotSubmitted, error) {
	event := "RewardSnapshotSubmitted"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketRewardsPool.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketRewardsPoolRewardSnapshotSubmitted)
	if len(log.Data) > 0 {
		if err := rocketRewardsPool.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketRewardsPool.abi.Events[event].Inputs {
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
