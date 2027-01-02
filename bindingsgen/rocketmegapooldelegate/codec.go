// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketmegapooldelegate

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

// RocketMegapoolStorageLayoutValidatorInfo is an auto generated low-level Go binding around an user-defined struct.
type RocketMegapoolStorageLayoutValidatorInfo struct {
	LastAssignmentTime uint32
	LastRequestedValue uint32
	LastRequestedBond  uint32
	DepositValue       uint32
	Staked             bool
	Exited             bool
	InQueue            bool
	InPrestake         bool
	ExpressUsed        bool
	Dissolved          bool
	Exiting            bool
	Locked             bool
	ExitBalance        uint64
	LockedTime         uint64
}

// RocketMegapoolDelegateMetaData contains all meta data concerning the RocketMegapoolDelegate contract.
var RocketMegapoolDelegateMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MegapoolBondReduced\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MegapoolDebtIncreased\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MegapoolDebtReduced\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MegapoolPenaltyApplied\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"validatorId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MegapoolValidatorAssigned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"validatorId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MegapoolValidatorDequeued\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"validatorId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MegapoolValidatorDissolved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"validatorId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MegapoolValidatorEnqueued\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"validatorId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MegapoolValidatorExited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"validatorId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MegapoolValidatorExiting\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"validatorId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MegapoolValidatorLocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"validatorId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MegapoolValidatorStaked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"validatorId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MegapoolValidatorUnlocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RewardsClaimed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nodeAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"voterAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rethAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"protocolDaoAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RewardsDistributed\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"applyPenalty\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"}],\"name\":\"assignFunds\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"calculatePendingRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"nodeRewards\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"voterRewards\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolDAORewards\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rethRewards\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"calculateRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"nodeRewards\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"voterRewards\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolDAORewards\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rethRewards\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"}],\"name\":\"challengeExit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"claim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deprecate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"}],\"name\":\"dequeue\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"}],\"name\":\"dissolveValidator\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"distribute\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getActiveValidatorCount\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAssignedValue\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDebt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getExitingValidatorCount\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getExpirationTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLastDistributionTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLockedValidatorCount\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNewValidatorBondRequirement\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeBond\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNodeQueuedBond\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPendingRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRefundValue\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUserCapital\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getUserQueuedCapital\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getValidatorCount\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"}],\"name\":\"getValidatorInfo\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"lastAssignmentTime\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lastRequestedValue\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lastRequestedBond\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"depositValue\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"staked\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"exited\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"inQueue\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"inPrestake\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"expressUsed\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"dissolved\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"exiting\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"locked\",\"type\":\"bool\"},{\"internalType\":\"uint64\",\"name\":\"exitBalance\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"lockedTime\",\"type\":\"uint64\"}],\"internalType\":\"structRocketMegapoolStorageLayout.ValidatorInfo\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"}],\"name\":\"getValidatorInfoAndPubkey\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"lastAssignmentTime\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lastRequestedValue\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lastRequestedBond\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"depositValue\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"staked\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"exited\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"inQueue\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"inPrestake\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"expressUsed\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"dissolved\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"exiting\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"locked\",\"type\":\"bool\"},{\"internalType\":\"uint64\",\"name\":\"exitBalance\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"lockedTime\",\"type\":\"uint64\"}],\"internalType\":\"structRocketMegapoolStorageLayout.ValidatorInfo\",\"name\":\"info\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"pubkey\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"}],\"name\":\"getValidatorPubkey\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getWithdrawalCredentials\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_bondAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"_useExpressTicket\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"_validatorPubkey\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"_validatorSignature\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"_depositDataRoot\",\"type\":\"bytes32\"}],\"name\":\"newValidator\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"_withdrawableEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"_recentEpoch\",\"type\":\"uint64\"}],\"name\":\"notifyExit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"_amountInGwei\",\"type\":\"uint64\"},{\"internalType\":\"address\",\"name\":\"_caller\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"_withdrawalEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"_recentEpoch\",\"type\":\"uint64\"}],\"name\":\"notifyFinalBalance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"_slotTimestamp\",\"type\":\"uint64\"}],\"name\":\"notifyNotExit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"reduceBond\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"repayDebt\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"}],\"name\":\"stake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketMegapoolDelegate",
}

// RocketMegapoolDelegate is an auto generated Go binding around an Ethereum contract.
type RocketMegapoolDelegate struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketMegapoolDelegate) GetABI() abi.ABI {
	return c.abi
}

// NewRocketMegapoolDelegate creates a new instance of RocketMegapoolDelegate.
func NewRocketMegapoolDelegate() *RocketMegapoolDelegate {
	parsed, err := RocketMegapoolDelegateMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketMegapoolDelegate{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketMegapoolDelegate) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackApplyPenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0a5d264a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function applyPenalty(uint256 _amount) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackApplyPenalty(amount *big.Int) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("applyPenalty", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackApplyPenalty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0a5d264a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function applyPenalty(uint256 _amount) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackApplyPenalty(amount *big.Int) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("applyPenalty", amount)
}

// PackAssignFunds is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7685e80b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function assignFunds(uint32 _validatorId) payable returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackAssignFunds(validatorId uint32) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("assignFunds", validatorId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAssignFunds is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7685e80b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function assignFunds(uint32 _validatorId) payable returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackAssignFunds(validatorId uint32) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("assignFunds", validatorId)
}

// PackCalculatePendingRewards is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7c777ec9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function calculatePendingRewards() view returns(uint256 nodeRewards, uint256 voterRewards, uint256 protocolDAORewards, uint256 rethRewards)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackCalculatePendingRewards() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("calculatePendingRewards")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCalculatePendingRewards is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7c777ec9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function calculatePendingRewards() view returns(uint256 nodeRewards, uint256 voterRewards, uint256 protocolDAORewards, uint256 rethRewards)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackCalculatePendingRewards() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("calculatePendingRewards")
}

// CalculatePendingRewardsOutput serves as a container for the return parameters of contract
// method CalculatePendingRewards.
type CalculatePendingRewardsOutput struct {
	NodeRewards        *big.Int
	VoterRewards       *big.Int
	ProtocolDAORewards *big.Int
	RethRewards        *big.Int
}

// UnpackCalculatePendingRewards is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7c777ec9.
//
// Solidity: function calculatePendingRewards() view returns(uint256 nodeRewards, uint256 voterRewards, uint256 protocolDAORewards, uint256 rethRewards)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackCalculatePendingRewards(data []byte) (CalculatePendingRewardsOutput, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("calculatePendingRewards", data)
	outstruct := new(CalculatePendingRewardsOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.NodeRewards = abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	outstruct.VoterRewards = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	outstruct.ProtocolDAORewards = abi.ConvertType(out[2], new(big.Int)).(*big.Int)
	outstruct.RethRewards = abi.ConvertType(out[3], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackCalculateRewards is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd3ea4350.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function calculateRewards(uint256 _amount) view returns(uint256 nodeRewards, uint256 voterRewards, uint256 protocolDAORewards, uint256 rethRewards)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackCalculateRewards(amount *big.Int) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("calculateRewards", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCalculateRewards is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd3ea4350.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function calculateRewards(uint256 _amount) view returns(uint256 nodeRewards, uint256 voterRewards, uint256 protocolDAORewards, uint256 rethRewards)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackCalculateRewards(amount *big.Int) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("calculateRewards", amount)
}

// CalculateRewardsOutput serves as a container for the return parameters of contract
// method CalculateRewards.
type CalculateRewardsOutput struct {
	NodeRewards        *big.Int
	VoterRewards       *big.Int
	ProtocolDAORewards *big.Int
	RethRewards        *big.Int
}

// UnpackCalculateRewards is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd3ea4350.
//
// Solidity: function calculateRewards(uint256 _amount) view returns(uint256 nodeRewards, uint256 voterRewards, uint256 protocolDAORewards, uint256 rethRewards)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackCalculateRewards(data []byte) (CalculateRewardsOutput, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("calculateRewards", data)
	outstruct := new(CalculateRewardsOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.NodeRewards = abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	outstruct.VoterRewards = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	outstruct.ProtocolDAORewards = abi.ConvertType(out[2], new(big.Int)).(*big.Int)
	outstruct.RethRewards = abi.ConvertType(out[3], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackChallengeExit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3e19d8b3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function challengeExit(uint32 _validatorId) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackChallengeExit(validatorId uint32) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("challengeExit", validatorId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackChallengeExit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3e19d8b3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function challengeExit(uint32 _validatorId) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackChallengeExit(validatorId uint32) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("challengeExit", validatorId)
}

// PackClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e71d92d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function claim() returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackClaim() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("claim")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e71d92d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function claim() returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackClaim() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("claim")
}

// PackDeprecate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0fcc0c28.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function deprecate() returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackDeprecate() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("deprecate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDeprecate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0fcc0c28.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function deprecate() returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackDeprecate() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("deprecate")
}

// PackDequeue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc310ee63.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function dequeue(uint32 _validatorId) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackDequeue(validatorId uint32) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("dequeue", validatorId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDequeue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc310ee63.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function dequeue(uint32 _validatorId) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackDequeue(validatorId uint32) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("dequeue", validatorId)
}

// PackDissolveValidator is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x687fe439.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function dissolveValidator(uint32 _validatorId) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackDissolveValidator(validatorId uint32) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("dissolveValidator", validatorId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDissolveValidator is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x687fe439.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function dissolveValidator(uint32 _validatorId) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackDissolveValidator(validatorId uint32) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("dissolveValidator", validatorId)
}

// PackDistribute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe4fc6b6d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function distribute() returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackDistribute() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("distribute")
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
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackDistribute() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("distribute")
}

// PackGetActiveValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x37deea70.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getActiveValidatorCount() view returns(uint32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetActiveValidatorCount() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getActiveValidatorCount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetActiveValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x37deea70.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getActiveValidatorCount() view returns(uint32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetActiveValidatorCount() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getActiveValidatorCount")
}

// UnpackGetActiveValidatorCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x37deea70.
//
// Solidity: function getActiveValidatorCount() view returns(uint32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetActiveValidatorCount(data []byte) (uint32, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getActiveValidatorCount", data)
	if err != nil {
		return *new(uint32), err
	}
	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)
	return out0, nil
}

// PackGetAssignedValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb1af06af.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getAssignedValue() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetAssignedValue() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getAssignedValue")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetAssignedValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb1af06af.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getAssignedValue() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetAssignedValue() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getAssignedValue")
}

// UnpackGetAssignedValue is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb1af06af.
//
// Solidity: function getAssignedValue() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetAssignedValue(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getAssignedValue", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetDebt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x14a6bf0f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getDebt() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetDebt() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getDebt")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetDebt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x14a6bf0f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getDebt() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetDebt() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getDebt")
}

// UnpackGetDebt is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x14a6bf0f.
//
// Solidity: function getDebt() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetDebt(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getDebt", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetExitingValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe8b0fa5e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getExitingValidatorCount() view returns(uint32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetExitingValidatorCount() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getExitingValidatorCount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetExitingValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe8b0fa5e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getExitingValidatorCount() view returns(uint32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetExitingValidatorCount() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getExitingValidatorCount")
}

// UnpackGetExitingValidatorCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe8b0fa5e.
//
// Solidity: function getExitingValidatorCount() view returns(uint32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetExitingValidatorCount(data []byte) (uint32, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getExitingValidatorCount", data)
	if err != nil {
		return *new(uint32), err
	}
	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)
	return out0, nil
}

// PackGetExpirationTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe23a845a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getExpirationTime() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetExpirationTime() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getExpirationTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetExpirationTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe23a845a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getExpirationTime() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetExpirationTime() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getExpirationTime")
}

// UnpackGetExpirationTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe23a845a.
//
// Solidity: function getExpirationTime() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetExpirationTime(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getExpirationTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLastDistributionTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4dc3a390.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLastDistributionTime() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetLastDistributionTime() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getLastDistributionTime")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLastDistributionTime is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4dc3a390.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLastDistributionTime() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetLastDistributionTime() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getLastDistributionTime")
}

// UnpackGetLastDistributionTime is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4dc3a390.
//
// Solidity: function getLastDistributionTime() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetLastDistributionTime(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getLastDistributionTime", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLockedValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeb5bc65d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLockedValidatorCount() view returns(uint32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetLockedValidatorCount() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getLockedValidatorCount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLockedValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeb5bc65d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLockedValidatorCount() view returns(uint32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetLockedValidatorCount() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getLockedValidatorCount")
}

// UnpackGetLockedValidatorCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xeb5bc65d.
//
// Solidity: function getLockedValidatorCount() view returns(uint32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetLockedValidatorCount(data []byte) (uint32, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getLockedValidatorCount", data)
	if err != nil {
		return *new(uint32), err
	}
	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)
	return out0, nil
}

// PackGetNewValidatorBondRequirement is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x07a61f95.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNewValidatorBondRequirement() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetNewValidatorBondRequirement() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getNewValidatorBondRequirement")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNewValidatorBondRequirement is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x07a61f95.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNewValidatorBondRequirement() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetNewValidatorBondRequirement() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getNewValidatorBondRequirement")
}

// UnpackGetNewValidatorBondRequirement is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x07a61f95.
//
// Solidity: function getNewValidatorBondRequirement() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetNewValidatorBondRequirement(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getNewValidatorBondRequirement", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70dabc9e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeAddress() view returns(address)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetNodeAddress() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getNodeAddress")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeAddress is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70dabc9e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeAddress() view returns(address)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetNodeAddress() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getNodeAddress")
}

// UnpackGetNodeAddress is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70dabc9e.
//
// Solidity: function getNodeAddress() view returns(address)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetNodeAddress(data []byte) (common.Address, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getNodeAddress", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetNodeBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x81d3674a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeBond() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetNodeBond() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getNodeBond")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x81d3674a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeBond() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetNodeBond() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getNodeBond")
}

// UnpackGetNodeBond is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x81d3674a.
//
// Solidity: function getNodeBond() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetNodeBond(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getNodeBond", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeQueuedBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf008a99a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeQueuedBond() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetNodeQueuedBond() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getNodeQueuedBond")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeQueuedBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf008a99a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeQueuedBond() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetNodeQueuedBond() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getNodeQueuedBond")
}

// UnpackGetNodeQueuedBond is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf008a99a.
//
// Solidity: function getNodeQueuedBond() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetNodeQueuedBond(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getNodeQueuedBond", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetPendingRewards is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd9621f9e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getPendingRewards() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetPendingRewards() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getPendingRewards")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetPendingRewards is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd9621f9e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getPendingRewards() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetPendingRewards() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getPendingRewards")
}

// UnpackGetPendingRewards is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd9621f9e.
//
// Solidity: function getPendingRewards() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetPendingRewards(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getPendingRewards", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRefundValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x59e54095.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRefundValue() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetRefundValue() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getRefundValue")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRefundValue is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x59e54095.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRefundValue() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetRefundValue() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getRefundValue")
}

// UnpackGetRefundValue is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x59e54095.
//
// Solidity: function getRefundValue() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetRefundValue(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getRefundValue", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetUserCapital is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x71d49120.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUserCapital() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetUserCapital() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getUserCapital")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUserCapital is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x71d49120.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUserCapital() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetUserCapital() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getUserCapital")
}

// UnpackGetUserCapital is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x71d49120.
//
// Solidity: function getUserCapital() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetUserCapital(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getUserCapital", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetUserQueuedCapital is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8fc828e4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUserQueuedCapital() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetUserQueuedCapital() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getUserQueuedCapital")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUserQueuedCapital is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8fc828e4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUserQueuedCapital() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetUserQueuedCapital() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getUserQueuedCapital")
}

// UnpackGetUserQueuedCapital is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8fc828e4.
//
// Solidity: function getUserQueuedCapital() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetUserQueuedCapital(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getUserQueuedCapital", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7071688a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getValidatorCount() view returns(uint32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetValidatorCount() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getValidatorCount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7071688a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getValidatorCount() view returns(uint32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetValidatorCount() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getValidatorCount")
}

// UnpackGetValidatorCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7071688a.
//
// Solidity: function getValidatorCount() view returns(uint32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetValidatorCount(data []byte) (uint32, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getValidatorCount", data)
	if err != nil {
		return *new(uint32), err
	}
	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)
	return out0, nil
}

// PackGetValidatorInfo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x81c1381b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getValidatorInfo(uint32 _validatorId) view returns((uint32,uint32,uint32,uint32,bool,bool,bool,bool,bool,bool,bool,bool,uint64,uint64))
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetValidatorInfo(validatorId uint32) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getValidatorInfo", validatorId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetValidatorInfo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x81c1381b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getValidatorInfo(uint32 _validatorId) view returns((uint32,uint32,uint32,uint32,bool,bool,bool,bool,bool,bool,bool,bool,uint64,uint64))
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetValidatorInfo(validatorId uint32) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getValidatorInfo", validatorId)
}

// UnpackGetValidatorInfo is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x81c1381b.
//
// Solidity: function getValidatorInfo(uint32 _validatorId) view returns((uint32,uint32,uint32,uint32,bool,bool,bool,bool,bool,bool,bool,bool,uint64,uint64))
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetValidatorInfo(data []byte) (RocketMegapoolStorageLayoutValidatorInfo, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getValidatorInfo", data)
	if err != nil {
		return *new(RocketMegapoolStorageLayoutValidatorInfo), err
	}
	out0 := *abi.ConvertType(out[0], new(RocketMegapoolStorageLayoutValidatorInfo)).(*RocketMegapoolStorageLayoutValidatorInfo)
	return out0, nil
}

// PackGetValidatorInfoAndPubkey is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa73f23b6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getValidatorInfoAndPubkey(uint32 _validatorId) view returns((uint32,uint32,uint32,uint32,bool,bool,bool,bool,bool,bool,bool,bool,uint64,uint64) info, bytes pubkey)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetValidatorInfoAndPubkey(validatorId uint32) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getValidatorInfoAndPubkey", validatorId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetValidatorInfoAndPubkey is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa73f23b6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getValidatorInfoAndPubkey(uint32 _validatorId) view returns((uint32,uint32,uint32,uint32,bool,bool,bool,bool,bool,bool,bool,bool,uint64,uint64) info, bytes pubkey)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetValidatorInfoAndPubkey(validatorId uint32) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getValidatorInfoAndPubkey", validatorId)
}

// GetValidatorInfoAndPubkeyOutput serves as a container for the return parameters of contract
// method GetValidatorInfoAndPubkey.
type GetValidatorInfoAndPubkeyOutput struct {
	Info   RocketMegapoolStorageLayoutValidatorInfo
	Pubkey []byte
}

// UnpackGetValidatorInfoAndPubkey is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa73f23b6.
//
// Solidity: function getValidatorInfoAndPubkey(uint32 _validatorId) view returns((uint32,uint32,uint32,uint32,bool,bool,bool,bool,bool,bool,bool,bool,uint64,uint64) info, bytes pubkey)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetValidatorInfoAndPubkey(data []byte) (GetValidatorInfoAndPubkeyOutput, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getValidatorInfoAndPubkey", data)
	outstruct := new(GetValidatorInfoAndPubkeyOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Info = *abi.ConvertType(out[0], new(RocketMegapoolStorageLayoutValidatorInfo)).(*RocketMegapoolStorageLayoutValidatorInfo)
	outstruct.Pubkey = *abi.ConvertType(out[1], new([]byte)).(*[]byte)
	return *outstruct, nil
}

// PackGetValidatorPubkey is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0e335206.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getValidatorPubkey(uint32 _validatorId) view returns(bytes)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetValidatorPubkey(validatorId uint32) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getValidatorPubkey", validatorId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetValidatorPubkey is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0e335206.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getValidatorPubkey(uint32 _validatorId) view returns(bytes)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetValidatorPubkey(validatorId uint32) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getValidatorPubkey", validatorId)
}

// UnpackGetValidatorPubkey is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0e335206.
//
// Solidity: function getValidatorPubkey(uint32 _validatorId) view returns(bytes)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetValidatorPubkey(data []byte) ([]byte, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getValidatorPubkey", data)
	if err != nil {
		return *new([]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)
	return out0, nil
}

// PackGetWithdrawalCredentials is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x56396715.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getWithdrawalCredentials() view returns(bytes32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackGetWithdrawalCredentials() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("getWithdrawalCredentials")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetWithdrawalCredentials is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x56396715.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getWithdrawalCredentials() view returns(bytes32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackGetWithdrawalCredentials() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("getWithdrawalCredentials")
}

// UnpackGetWithdrawalCredentials is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x56396715.
//
// Solidity: function getWithdrawalCredentials() view returns(bytes32)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackGetWithdrawalCredentials(data []byte) ([32]byte, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("getWithdrawalCredentials", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackNewValidator is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x94a67ef9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function newValidator(uint256 _bondAmount, bool _useExpressTicket, bytes _validatorPubkey, bytes _validatorSignature, bytes32 _depositDataRoot) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackNewValidator(bondAmount *big.Int, useExpressTicket bool, validatorPubkey []byte, validatorSignature []byte, depositDataRoot [32]byte) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("newValidator", bondAmount, useExpressTicket, validatorPubkey, validatorSignature, depositDataRoot)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackNewValidator is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x94a67ef9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function newValidator(uint256 _bondAmount, bool _useExpressTicket, bytes _validatorPubkey, bytes _validatorSignature, bytes32 _depositDataRoot) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackNewValidator(bondAmount *big.Int, useExpressTicket bool, validatorPubkey []byte, validatorSignature []byte, depositDataRoot [32]byte) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("newValidator", bondAmount, useExpressTicket, validatorPubkey, validatorSignature, depositDataRoot)
}

// PackNotifyExit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9b6a77e8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function notifyExit(uint32 _validatorId, uint64 _withdrawableEpoch, uint64 _recentEpoch) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackNotifyExit(validatorId uint32, withdrawableEpoch uint64, recentEpoch uint64) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("notifyExit", validatorId, withdrawableEpoch, recentEpoch)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackNotifyExit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9b6a77e8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function notifyExit(uint32 _validatorId, uint64 _withdrawableEpoch, uint64 _recentEpoch) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackNotifyExit(validatorId uint32, withdrawableEpoch uint64, recentEpoch uint64) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("notifyExit", validatorId, withdrawableEpoch, recentEpoch)
}

// PackNotifyFinalBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe5858f27.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function notifyFinalBalance(uint32 _validatorId, uint64 _amountInGwei, address _caller, uint64 _withdrawalEpoch, uint64 _recentEpoch) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackNotifyFinalBalance(validatorId uint32, amountInGwei uint64, caller common.Address, withdrawalEpoch uint64, recentEpoch uint64) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("notifyFinalBalance", validatorId, amountInGwei, caller, withdrawalEpoch, recentEpoch)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackNotifyFinalBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe5858f27.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function notifyFinalBalance(uint32 _validatorId, uint64 _amountInGwei, address _caller, uint64 _withdrawalEpoch, uint64 _recentEpoch) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackNotifyFinalBalance(validatorId uint32, amountInGwei uint64, caller common.Address, withdrawalEpoch uint64, recentEpoch uint64) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("notifyFinalBalance", validatorId, amountInGwei, caller, withdrawalEpoch, recentEpoch)
}

// PackNotifyNotExit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcf6b8d07.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function notifyNotExit(uint32 _validatorId, uint64 _slotTimestamp) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackNotifyNotExit(validatorId uint32, slotTimestamp uint64) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("notifyNotExit", validatorId, slotTimestamp)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackNotifyNotExit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xcf6b8d07.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function notifyNotExit(uint32 _validatorId, uint64 _slotTimestamp) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackNotifyNotExit(validatorId uint32, slotTimestamp uint64) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("notifyNotExit", validatorId, slotTimestamp)
}

// PackReduceBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x96c212e8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function reduceBond(uint256 _amount) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackReduceBond(amount *big.Int) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("reduceBond", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackReduceBond is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x96c212e8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function reduceBond(uint256 _amount) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackReduceBond(amount *big.Int) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("reduceBond", amount)
}

// PackRepayDebt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1b99d9d6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function repayDebt() payable returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackRepayDebt() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("repayDebt")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRepayDebt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1b99d9d6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function repayDebt() payable returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackRepayDebt() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("repayDebt")
}

// PackStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7fcfb7c2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function stake(uint32 _validatorId) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackStake(validatorId uint32) []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("stake", validatorId)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7fcfb7c2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function stake(uint32 _validatorId) returns()
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackStake(validatorId uint32) ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("stake", validatorId)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) PackVersion() []byte {
	enc, err := rocketMegapoolDelegate.abi.Pack("version")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function version() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) TryPackVersion() ([]byte, error) {
	return rocketMegapoolDelegate.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint256)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackVersion(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolDelegate.abi.Unpack("version", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// RocketMegapoolDelegateMegapoolBondReduced represents a MegapoolBondReduced event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateMegapoolBondReduced struct {
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateMegapoolBondReducedEventName = "MegapoolBondReduced"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateMegapoolBondReduced) ContractEventName() string {
	return RocketMegapoolDelegateMegapoolBondReducedEventName
}

// UnpackMegapoolBondReducedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MegapoolBondReduced(uint256 amount, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackMegapoolBondReducedEvent(log *types.Log) (*RocketMegapoolDelegateMegapoolBondReduced, error) {
	event := "MegapoolBondReduced"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateMegapoolBondReduced)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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

// RocketMegapoolDelegateMegapoolDebtIncreased represents a MegapoolDebtIncreased event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateMegapoolDebtIncreased struct {
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateMegapoolDebtIncreasedEventName = "MegapoolDebtIncreased"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateMegapoolDebtIncreased) ContractEventName() string {
	return RocketMegapoolDelegateMegapoolDebtIncreasedEventName
}

// UnpackMegapoolDebtIncreasedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MegapoolDebtIncreased(uint256 amount, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackMegapoolDebtIncreasedEvent(log *types.Log) (*RocketMegapoolDelegateMegapoolDebtIncreased, error) {
	event := "MegapoolDebtIncreased"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateMegapoolDebtIncreased)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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

// RocketMegapoolDelegateMegapoolDebtReduced represents a MegapoolDebtReduced event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateMegapoolDebtReduced struct {
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateMegapoolDebtReducedEventName = "MegapoolDebtReduced"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateMegapoolDebtReduced) ContractEventName() string {
	return RocketMegapoolDelegateMegapoolDebtReducedEventName
}

// UnpackMegapoolDebtReducedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MegapoolDebtReduced(uint256 amount, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackMegapoolDebtReducedEvent(log *types.Log) (*RocketMegapoolDelegateMegapoolDebtReduced, error) {
	event := "MegapoolDebtReduced"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateMegapoolDebtReduced)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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

// RocketMegapoolDelegateMegapoolPenaltyApplied represents a MegapoolPenaltyApplied event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateMegapoolPenaltyApplied struct {
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateMegapoolPenaltyAppliedEventName = "MegapoolPenaltyApplied"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateMegapoolPenaltyApplied) ContractEventName() string {
	return RocketMegapoolDelegateMegapoolPenaltyAppliedEventName
}

// UnpackMegapoolPenaltyAppliedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MegapoolPenaltyApplied(uint256 amount, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackMegapoolPenaltyAppliedEvent(log *types.Log) (*RocketMegapoolDelegateMegapoolPenaltyApplied, error) {
	event := "MegapoolPenaltyApplied"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateMegapoolPenaltyApplied)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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

// RocketMegapoolDelegateMegapoolValidatorAssigned represents a MegapoolValidatorAssigned event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateMegapoolValidatorAssigned struct {
	ValidatorId *big.Int
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateMegapoolValidatorAssignedEventName = "MegapoolValidatorAssigned"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateMegapoolValidatorAssigned) ContractEventName() string {
	return RocketMegapoolDelegateMegapoolValidatorAssignedEventName
}

// UnpackMegapoolValidatorAssignedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MegapoolValidatorAssigned(uint256 indexed validatorId, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackMegapoolValidatorAssignedEvent(log *types.Log) (*RocketMegapoolDelegateMegapoolValidatorAssigned, error) {
	event := "MegapoolValidatorAssigned"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateMegapoolValidatorAssigned)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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

// RocketMegapoolDelegateMegapoolValidatorDequeued represents a MegapoolValidatorDequeued event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateMegapoolValidatorDequeued struct {
	ValidatorId *big.Int
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateMegapoolValidatorDequeuedEventName = "MegapoolValidatorDequeued"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateMegapoolValidatorDequeued) ContractEventName() string {
	return RocketMegapoolDelegateMegapoolValidatorDequeuedEventName
}

// UnpackMegapoolValidatorDequeuedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MegapoolValidatorDequeued(uint256 indexed validatorId, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackMegapoolValidatorDequeuedEvent(log *types.Log) (*RocketMegapoolDelegateMegapoolValidatorDequeued, error) {
	event := "MegapoolValidatorDequeued"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateMegapoolValidatorDequeued)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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

// RocketMegapoolDelegateMegapoolValidatorDissolved represents a MegapoolValidatorDissolved event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateMegapoolValidatorDissolved struct {
	ValidatorId *big.Int
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateMegapoolValidatorDissolvedEventName = "MegapoolValidatorDissolved"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateMegapoolValidatorDissolved) ContractEventName() string {
	return RocketMegapoolDelegateMegapoolValidatorDissolvedEventName
}

// UnpackMegapoolValidatorDissolvedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MegapoolValidatorDissolved(uint256 indexed validatorId, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackMegapoolValidatorDissolvedEvent(log *types.Log) (*RocketMegapoolDelegateMegapoolValidatorDissolved, error) {
	event := "MegapoolValidatorDissolved"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateMegapoolValidatorDissolved)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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

// RocketMegapoolDelegateMegapoolValidatorEnqueued represents a MegapoolValidatorEnqueued event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateMegapoolValidatorEnqueued struct {
	ValidatorId *big.Int
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateMegapoolValidatorEnqueuedEventName = "MegapoolValidatorEnqueued"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateMegapoolValidatorEnqueued) ContractEventName() string {
	return RocketMegapoolDelegateMegapoolValidatorEnqueuedEventName
}

// UnpackMegapoolValidatorEnqueuedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MegapoolValidatorEnqueued(uint256 indexed validatorId, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackMegapoolValidatorEnqueuedEvent(log *types.Log) (*RocketMegapoolDelegateMegapoolValidatorEnqueued, error) {
	event := "MegapoolValidatorEnqueued"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateMegapoolValidatorEnqueued)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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

// RocketMegapoolDelegateMegapoolValidatorExited represents a MegapoolValidatorExited event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateMegapoolValidatorExited struct {
	ValidatorId uint32
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateMegapoolValidatorExitedEventName = "MegapoolValidatorExited"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateMegapoolValidatorExited) ContractEventName() string {
	return RocketMegapoolDelegateMegapoolValidatorExitedEventName
}

// UnpackMegapoolValidatorExitedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MegapoolValidatorExited(uint32 indexed validatorId, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackMegapoolValidatorExitedEvent(log *types.Log) (*RocketMegapoolDelegateMegapoolValidatorExited, error) {
	event := "MegapoolValidatorExited"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateMegapoolValidatorExited)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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

// RocketMegapoolDelegateMegapoolValidatorExiting represents a MegapoolValidatorExiting event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateMegapoolValidatorExiting struct {
	ValidatorId *big.Int
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateMegapoolValidatorExitingEventName = "MegapoolValidatorExiting"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateMegapoolValidatorExiting) ContractEventName() string {
	return RocketMegapoolDelegateMegapoolValidatorExitingEventName
}

// UnpackMegapoolValidatorExitingEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MegapoolValidatorExiting(uint256 indexed validatorId, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackMegapoolValidatorExitingEvent(log *types.Log) (*RocketMegapoolDelegateMegapoolValidatorExiting, error) {
	event := "MegapoolValidatorExiting"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateMegapoolValidatorExiting)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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

// RocketMegapoolDelegateMegapoolValidatorLocked represents a MegapoolValidatorLocked event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateMegapoolValidatorLocked struct {
	ValidatorId *big.Int
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateMegapoolValidatorLockedEventName = "MegapoolValidatorLocked"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateMegapoolValidatorLocked) ContractEventName() string {
	return RocketMegapoolDelegateMegapoolValidatorLockedEventName
}

// UnpackMegapoolValidatorLockedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MegapoolValidatorLocked(uint256 indexed validatorId, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackMegapoolValidatorLockedEvent(log *types.Log) (*RocketMegapoolDelegateMegapoolValidatorLocked, error) {
	event := "MegapoolValidatorLocked"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateMegapoolValidatorLocked)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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

// RocketMegapoolDelegateMegapoolValidatorStaked represents a MegapoolValidatorStaked event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateMegapoolValidatorStaked struct {
	ValidatorId *big.Int
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateMegapoolValidatorStakedEventName = "MegapoolValidatorStaked"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateMegapoolValidatorStaked) ContractEventName() string {
	return RocketMegapoolDelegateMegapoolValidatorStakedEventName
}

// UnpackMegapoolValidatorStakedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MegapoolValidatorStaked(uint256 indexed validatorId, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackMegapoolValidatorStakedEvent(log *types.Log) (*RocketMegapoolDelegateMegapoolValidatorStaked, error) {
	event := "MegapoolValidatorStaked"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateMegapoolValidatorStaked)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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

// RocketMegapoolDelegateMegapoolValidatorUnlocked represents a MegapoolValidatorUnlocked event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateMegapoolValidatorUnlocked struct {
	ValidatorId *big.Int
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateMegapoolValidatorUnlockedEventName = "MegapoolValidatorUnlocked"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateMegapoolValidatorUnlocked) ContractEventName() string {
	return RocketMegapoolDelegateMegapoolValidatorUnlockedEventName
}

// UnpackMegapoolValidatorUnlockedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MegapoolValidatorUnlocked(uint256 indexed validatorId, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackMegapoolValidatorUnlockedEvent(log *types.Log) (*RocketMegapoolDelegateMegapoolValidatorUnlocked, error) {
	event := "MegapoolValidatorUnlocked"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateMegapoolValidatorUnlocked)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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

// RocketMegapoolDelegateRewardsClaimed represents a RewardsClaimed event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateRewardsClaimed struct {
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateRewardsClaimedEventName = "RewardsClaimed"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateRewardsClaimed) ContractEventName() string {
	return RocketMegapoolDelegateRewardsClaimedEventName
}

// UnpackRewardsClaimedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RewardsClaimed(uint256 amount, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackRewardsClaimedEvent(log *types.Log) (*RocketMegapoolDelegateRewardsClaimed, error) {
	event := "RewardsClaimed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateRewardsClaimed)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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

// RocketMegapoolDelegateRewardsDistributed represents a RewardsDistributed event raised by the RocketMegapoolDelegate contract.
type RocketMegapoolDelegateRewardsDistributed struct {
	NodeAmount        *big.Int
	VoterAmount       *big.Int
	RethAmount        *big.Int
	ProtocolDaoAmount *big.Int
	Time              *big.Int
	Raw               *types.Log // Blockchain specific contextual infos
}

const RocketMegapoolDelegateRewardsDistributedEventName = "RewardsDistributed"

// ContractEventName returns the user-defined event name.
func (RocketMegapoolDelegateRewardsDistributed) ContractEventName() string {
	return RocketMegapoolDelegateRewardsDistributedEventName
}

// UnpackRewardsDistributedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RewardsDistributed(uint256 nodeAmount, uint256 voterAmount, uint256 rethAmount, uint256 protocolDaoAmount, uint256 time)
func (rocketMegapoolDelegate *RocketMegapoolDelegate) UnpackRewardsDistributedEvent(log *types.Log) (*RocketMegapoolDelegateRewardsDistributed, error) {
	event := "RewardsDistributed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketMegapoolDelegate.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketMegapoolDelegateRewardsDistributed)
	if len(log.Data) > 0 {
		if err := rocketMegapoolDelegate.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketMegapoolDelegate.abi.Events[event].Inputs {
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
