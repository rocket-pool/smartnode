// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketmegapoolmanager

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

// RocketMegapoolManagerInterfaceExitChallenge is an auto generated low-level Go binding around an user-defined struct.
type RocketMegapoolManagerInterfaceExitChallenge struct {
	Megapool     common.Address
	ValidatorIds []uint32
}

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

// SlotProof is an auto generated low-level Go binding around an user-defined struct.
type SlotProof struct {
	Slot      uint64
	Witnesses [][32]byte
}

// Validator is an auto generated low-level Go binding around an user-defined struct.
type Validator struct {
	Pubkey                     []byte
	WithdrawalCredentials      [32]byte
	EffectiveBalance           uint64
	Slashed                    bool
	ActivationEligibilityEpoch uint64
	ActivationEpoch            uint64
	ExitEpoch                  uint64
	WithdrawableEpoch          uint64
}

// ValidatorProof is an auto generated low-level Go binding around an user-defined struct.
type ValidatorProof struct {
	ValidatorIndex *big.Int
	Validator      Validator
	Witnesses      [][32]byte
}

// Withdrawal is an auto generated low-level Go binding around an user-defined struct.
type Withdrawal struct {
	Index                 uint64
	ValidatorIndex        uint64
	WithdrawalCredentials [20]byte
	AmountInGwei          uint64
}

// WithdrawalProof is an auto generated low-level Go binding around an user-defined struct.
type WithdrawalProof struct {
	WithdrawalSlot uint64
	WithdrawalNum  uint16
	Withdrawal     Withdrawal
	Witnesses      [][32]byte
}

// RocketMegapoolManagerMetaData contains all meta data concerning the RocketMegapoolManager contract.
var RocketMegapoolManagerMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_megapoolAddress\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"},{\"internalType\":\"bytes\",\"name\":\"_pubkey\",\"type\":\"bytes\"}],\"name\":\"addValidator\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"contractRocketMegapoolDelegateInterface\",\"name\":\"megapool\",\"type\":\"address\"},{\"internalType\":\"uint32[]\",\"name\":\"validatorIds\",\"type\":\"uint32[]\"}],\"internalType\":\"structRocketMegapoolManagerInterface.ExitChallenge[]\",\"name\":\"_challenges\",\"type\":\"tuple[]\"}],\"name\":\"challengeExit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractRocketMegapoolInterface\",\"name\":\"_megapool\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"_slotTimestamp\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"uint40\",\"name\":\"validatorIndex\",\"type\":\"uint40\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"pubkey\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"withdrawalCredentials\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"effectiveBalance\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"slashed\",\"type\":\"bool\"},{\"internalType\":\"uint64\",\"name\":\"activationEligibilityEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"activationEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"exitEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"withdrawableEpoch\",\"type\":\"uint64\"}],\"internalType\":\"structValidator\",\"name\":\"validator\",\"type\":\"tuple\"},{\"internalType\":\"bytes32[]\",\"name\":\"witnesses\",\"type\":\"bytes32[]\"}],\"internalType\":\"structValidatorProof\",\"name\":\"_validatorProof\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint64\",\"name\":\"slot\",\"type\":\"uint64\"},{\"internalType\":\"bytes32[]\",\"name\":\"witnesses\",\"type\":\"bytes32[]\"}],\"internalType\":\"structSlotProof\",\"name\":\"_slotProof\",\"type\":\"tuple\"}],\"name\":\"dissolve\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLastChallenger\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getValidatorCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getValidatorInfo\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"pubkey\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"lastAssignmentTime\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lastRequestedValue\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lastRequestedBond\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"depositValue\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"staked\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"exited\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"inQueue\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"inPrestake\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"expressUsed\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"dissolved\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"exiting\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"locked\",\"type\":\"bool\"},{\"internalType\":\"uint64\",\"name\":\"exitBalance\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"lockedTime\",\"type\":\"uint64\"}],\"internalType\":\"structRocketMegapoolStorageLayout.ValidatorInfo\",\"name\":\"validatorInfo\",\"type\":\"tuple\"},{\"internalType\":\"address\",\"name\":\"megapool\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"validatorId\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractRocketMegapoolInterface\",\"name\":\"_megapool\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"_slotTimestamp\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"uint40\",\"name\":\"validatorIndex\",\"type\":\"uint40\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"pubkey\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"withdrawalCredentials\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"effectiveBalance\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"slashed\",\"type\":\"bool\"},{\"internalType\":\"uint64\",\"name\":\"activationEligibilityEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"activationEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"exitEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"withdrawableEpoch\",\"type\":\"uint64\"}],\"internalType\":\"structValidator\",\"name\":\"validator\",\"type\":\"tuple\"},{\"internalType\":\"bytes32[]\",\"name\":\"witnesses\",\"type\":\"bytes32[]\"}],\"internalType\":\"structValidatorProof\",\"name\":\"_validatorProof\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint64\",\"name\":\"slot\",\"type\":\"uint64\"},{\"internalType\":\"bytes32[]\",\"name\":\"witnesses\",\"type\":\"bytes32[]\"}],\"internalType\":\"structSlotProof\",\"name\":\"_slotProof\",\"type\":\"tuple\"}],\"name\":\"notifyExit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractRocketMegapoolInterface\",\"name\":\"_megapool\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"_slotTimestamp\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"uint64\",\"name\":\"withdrawalSlot\",\"type\":\"uint64\"},{\"internalType\":\"uint16\",\"name\":\"withdrawalNum\",\"type\":\"uint16\"},{\"components\":[{\"internalType\":\"uint64\",\"name\":\"index\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"validatorIndex\",\"type\":\"uint64\"},{\"internalType\":\"bytes20\",\"name\":\"withdrawalCredentials\",\"type\":\"bytes20\"},{\"internalType\":\"uint64\",\"name\":\"amountInGwei\",\"type\":\"uint64\"}],\"internalType\":\"structWithdrawal\",\"name\":\"withdrawal\",\"type\":\"tuple\"},{\"internalType\":\"bytes32[]\",\"name\":\"witnesses\",\"type\":\"bytes32[]\"}],\"internalType\":\"structWithdrawalProof\",\"name\":\"_withdrawalProof\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint40\",\"name\":\"validatorIndex\",\"type\":\"uint40\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"pubkey\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"withdrawalCredentials\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"effectiveBalance\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"slashed\",\"type\":\"bool\"},{\"internalType\":\"uint64\",\"name\":\"activationEligibilityEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"activationEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"exitEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"withdrawableEpoch\",\"type\":\"uint64\"}],\"internalType\":\"structValidator\",\"name\":\"validator\",\"type\":\"tuple\"},{\"internalType\":\"bytes32[]\",\"name\":\"witnesses\",\"type\":\"bytes32[]\"}],\"internalType\":\"structValidatorProof\",\"name\":\"_validatorProof\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint64\",\"name\":\"slot\",\"type\":\"uint64\"},{\"internalType\":\"bytes32[]\",\"name\":\"witnesses\",\"type\":\"bytes32[]\"}],\"internalType\":\"structSlotProof\",\"name\":\"_slotProof\",\"type\":\"tuple\"}],\"name\":\"notifyFinalBalance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractRocketMegapoolInterface\",\"name\":\"_megapool\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"_slotTimestamp\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"uint40\",\"name\":\"validatorIndex\",\"type\":\"uint40\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"pubkey\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"withdrawalCredentials\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"effectiveBalance\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"slashed\",\"type\":\"bool\"},{\"internalType\":\"uint64\",\"name\":\"activationEligibilityEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"activationEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"exitEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"withdrawableEpoch\",\"type\":\"uint64\"}],\"internalType\":\"structValidator\",\"name\":\"validator\",\"type\":\"tuple\"},{\"internalType\":\"bytes32[]\",\"name\":\"witnesses\",\"type\":\"bytes32[]\"}],\"internalType\":\"structValidatorProof\",\"name\":\"_validatorProof\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint64\",\"name\":\"slot\",\"type\":\"uint64\"},{\"internalType\":\"bytes32[]\",\"name\":\"witnesses\",\"type\":\"bytes32[]\"}],\"internalType\":\"structSlotProof\",\"name\":\"_slotProof\",\"type\":\"tuple\"}],\"name\":\"notifyNotExit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractRocketMegapoolInterface\",\"name\":\"_megapool\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"_validatorId\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"_slotTimestamp\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"uint40\",\"name\":\"validatorIndex\",\"type\":\"uint40\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"pubkey\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"withdrawalCredentials\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"effectiveBalance\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"slashed\",\"type\":\"bool\"},{\"internalType\":\"uint64\",\"name\":\"activationEligibilityEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"activationEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"exitEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"withdrawableEpoch\",\"type\":\"uint64\"}],\"internalType\":\"structValidator\",\"name\":\"validator\",\"type\":\"tuple\"},{\"internalType\":\"bytes32[]\",\"name\":\"witnesses\",\"type\":\"bytes32[]\"}],\"internalType\":\"structValidatorProof\",\"name\":\"_validatorProof\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint64\",\"name\":\"slot\",\"type\":\"uint64\"},{\"internalType\":\"bytes32[]\",\"name\":\"witnesses\",\"type\":\"bytes32[]\"}],\"internalType\":\"structSlotProof\",\"name\":\"_slotProof\",\"type\":\"tuple\"}],\"name\":\"stake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketMegapoolManager",
}

// RocketMegapoolManager is an auto generated Go binding around an Ethereum contract.
type RocketMegapoolManager struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketMegapoolManager) GetABI() abi.ABI {
	return c.abi
}

// NewRocketMegapoolManager creates a new instance of RocketMegapoolManager.
func NewRocketMegapoolManager() *RocketMegapoolManager {
	parsed, err := RocketMegapoolManagerMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketMegapoolManager{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketMegapoolManager) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketMegapoolManager *RocketMegapoolManager) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketMegapoolManager.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackAddValidator is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7127adae.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function addValidator(address _megapoolAddress, uint32 _validatorId, bytes _pubkey) returns()
func (rocketMegapoolManager *RocketMegapoolManager) PackAddValidator(megapoolAddress common.Address, validatorId uint32, pubkey []byte) []byte {
	enc, err := rocketMegapoolManager.abi.Pack("addValidator", megapoolAddress, validatorId, pubkey)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAddValidator is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7127adae.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function addValidator(address _megapoolAddress, uint32 _validatorId, bytes _pubkey) returns()
func (rocketMegapoolManager *RocketMegapoolManager) TryPackAddValidator(megapoolAddress common.Address, validatorId uint32, pubkey []byte) ([]byte, error) {
	return rocketMegapoolManager.abi.Pack("addValidator", megapoolAddress, validatorId, pubkey)
}

// PackChallengeExit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x77b1c92d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function challengeExit((address,uint32[])[] _challenges) returns()
func (rocketMegapoolManager *RocketMegapoolManager) PackChallengeExit(challenges []RocketMegapoolManagerInterfaceExitChallenge) []byte {
	enc, err := rocketMegapoolManager.abi.Pack("challengeExit", challenges)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackChallengeExit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x77b1c92d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function challengeExit((address,uint32[])[] _challenges) returns()
func (rocketMegapoolManager *RocketMegapoolManager) TryPackChallengeExit(challenges []RocketMegapoolManagerInterfaceExitChallenge) ([]byte, error) {
	return rocketMegapoolManager.abi.Pack("challengeExit", challenges)
}

// PackDissolve is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa5255a0d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function dissolve(address _megapool, uint32 _validatorId, uint64 _slotTimestamp, (uint40,(bytes,bytes32,uint64,bool,uint64,uint64,uint64,uint64),bytes32[]) _validatorProof, (uint64,bytes32[]) _slotProof) returns()
func (rocketMegapoolManager *RocketMegapoolManager) PackDissolve(megapool common.Address, validatorId uint32, slotTimestamp uint64, validatorProof ValidatorProof, slotProof SlotProof) []byte {
	enc, err := rocketMegapoolManager.abi.Pack("dissolve", megapool, validatorId, slotTimestamp, validatorProof, slotProof)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDissolve is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa5255a0d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function dissolve(address _megapool, uint32 _validatorId, uint64 _slotTimestamp, (uint40,(bytes,bytes32,uint64,bool,uint64,uint64,uint64,uint64),bytes32[]) _validatorProof, (uint64,bytes32[]) _slotProof) returns()
func (rocketMegapoolManager *RocketMegapoolManager) TryPackDissolve(megapool common.Address, validatorId uint32, slotTimestamp uint64, validatorProof ValidatorProof, slotProof SlotProof) ([]byte, error) {
	return rocketMegapoolManager.abi.Pack("dissolve", megapool, validatorId, slotTimestamp, validatorProof, slotProof)
}

// PackGetLastChallenger is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x59a8a8bf.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLastChallenger() view returns(address)
func (rocketMegapoolManager *RocketMegapoolManager) PackGetLastChallenger() []byte {
	enc, err := rocketMegapoolManager.abi.Pack("getLastChallenger")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLastChallenger is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x59a8a8bf.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLastChallenger() view returns(address)
func (rocketMegapoolManager *RocketMegapoolManager) TryPackGetLastChallenger() ([]byte, error) {
	return rocketMegapoolManager.abi.Pack("getLastChallenger")
}

// UnpackGetLastChallenger is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x59a8a8bf.
//
// Solidity: function getLastChallenger() view returns(address)
func (rocketMegapoolManager *RocketMegapoolManager) UnpackGetLastChallenger(data []byte) (common.Address, error) {
	out, err := rocketMegapoolManager.abi.Unpack("getLastChallenger", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackGetValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7071688a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getValidatorCount() view returns(uint256)
func (rocketMegapoolManager *RocketMegapoolManager) PackGetValidatorCount() []byte {
	enc, err := rocketMegapoolManager.abi.Pack("getValidatorCount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetValidatorCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7071688a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getValidatorCount() view returns(uint256)
func (rocketMegapoolManager *RocketMegapoolManager) TryPackGetValidatorCount() ([]byte, error) {
	return rocketMegapoolManager.abi.Pack("getValidatorCount")
}

// UnpackGetValidatorCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7071688a.
//
// Solidity: function getValidatorCount() view returns(uint256)
func (rocketMegapoolManager *RocketMegapoolManager) UnpackGetValidatorCount(data []byte) (*big.Int, error) {
	out, err := rocketMegapoolManager.abi.Unpack("getValidatorCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetValidatorInfo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb7797537.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getValidatorInfo(uint256 _index) view returns(bytes pubkey, (uint32,uint32,uint32,uint32,bool,bool,bool,bool,bool,bool,bool,bool,uint64,uint64) validatorInfo, address megapool, uint32 validatorId)
func (rocketMegapoolManager *RocketMegapoolManager) PackGetValidatorInfo(index *big.Int) []byte {
	enc, err := rocketMegapoolManager.abi.Pack("getValidatorInfo", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetValidatorInfo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb7797537.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getValidatorInfo(uint256 _index) view returns(bytes pubkey, (uint32,uint32,uint32,uint32,bool,bool,bool,bool,bool,bool,bool,bool,uint64,uint64) validatorInfo, address megapool, uint32 validatorId)
func (rocketMegapoolManager *RocketMegapoolManager) TryPackGetValidatorInfo(index *big.Int) ([]byte, error) {
	return rocketMegapoolManager.abi.Pack("getValidatorInfo", index)
}

// GetValidatorInfoOutput serves as a container for the return parameters of contract
// method GetValidatorInfo.
type GetValidatorInfoOutput struct {
	Pubkey        []byte
	ValidatorInfo RocketMegapoolStorageLayoutValidatorInfo
	Megapool      common.Address
	ValidatorId   uint32
}

// UnpackGetValidatorInfo is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb7797537.
//
// Solidity: function getValidatorInfo(uint256 _index) view returns(bytes pubkey, (uint32,uint32,uint32,uint32,bool,bool,bool,bool,bool,bool,bool,bool,uint64,uint64) validatorInfo, address megapool, uint32 validatorId)
func (rocketMegapoolManager *RocketMegapoolManager) UnpackGetValidatorInfo(data []byte) (GetValidatorInfoOutput, error) {
	out, err := rocketMegapoolManager.abi.Unpack("getValidatorInfo", data)
	outstruct := new(GetValidatorInfoOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Pubkey = *abi.ConvertType(out[0], new([]byte)).(*[]byte)
	outstruct.ValidatorInfo = *abi.ConvertType(out[1], new(RocketMegapoolStorageLayoutValidatorInfo)).(*RocketMegapoolStorageLayoutValidatorInfo)
	outstruct.Megapool = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)
	outstruct.ValidatorId = *abi.ConvertType(out[3], new(uint32)).(*uint32)
	return *outstruct, nil
}

// PackNotifyExit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xed5f4ee2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function notifyExit(address _megapool, uint32 _validatorId, uint64 _slotTimestamp, (uint40,(bytes,bytes32,uint64,bool,uint64,uint64,uint64,uint64),bytes32[]) _validatorProof, (uint64,bytes32[]) _slotProof) returns()
func (rocketMegapoolManager *RocketMegapoolManager) PackNotifyExit(megapool common.Address, validatorId uint32, slotTimestamp uint64, validatorProof ValidatorProof, slotProof SlotProof) []byte {
	enc, err := rocketMegapoolManager.abi.Pack("notifyExit", megapool, validatorId, slotTimestamp, validatorProof, slotProof)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackNotifyExit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xed5f4ee2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function notifyExit(address _megapool, uint32 _validatorId, uint64 _slotTimestamp, (uint40,(bytes,bytes32,uint64,bool,uint64,uint64,uint64,uint64),bytes32[]) _validatorProof, (uint64,bytes32[]) _slotProof) returns()
func (rocketMegapoolManager *RocketMegapoolManager) TryPackNotifyExit(megapool common.Address, validatorId uint32, slotTimestamp uint64, validatorProof ValidatorProof, slotProof SlotProof) ([]byte, error) {
	return rocketMegapoolManager.abi.Pack("notifyExit", megapool, validatorId, slotTimestamp, validatorProof, slotProof)
}

// PackNotifyFinalBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1972e5fe.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function notifyFinalBalance(address _megapool, uint32 _validatorId, uint64 _slotTimestamp, (uint64,uint16,(uint64,uint64,bytes20,uint64),bytes32[]) _withdrawalProof, (uint40,(bytes,bytes32,uint64,bool,uint64,uint64,uint64,uint64),bytes32[]) _validatorProof, (uint64,bytes32[]) _slotProof) returns()
func (rocketMegapoolManager *RocketMegapoolManager) PackNotifyFinalBalance(megapool common.Address, validatorId uint32, slotTimestamp uint64, withdrawalProof WithdrawalProof, validatorProof ValidatorProof, slotProof SlotProof) []byte {
	enc, err := rocketMegapoolManager.abi.Pack("notifyFinalBalance", megapool, validatorId, slotTimestamp, withdrawalProof, validatorProof, slotProof)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackNotifyFinalBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1972e5fe.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function notifyFinalBalance(address _megapool, uint32 _validatorId, uint64 _slotTimestamp, (uint64,uint16,(uint64,uint64,bytes20,uint64),bytes32[]) _withdrawalProof, (uint40,(bytes,bytes32,uint64,bool,uint64,uint64,uint64,uint64),bytes32[]) _validatorProof, (uint64,bytes32[]) _slotProof) returns()
func (rocketMegapoolManager *RocketMegapoolManager) TryPackNotifyFinalBalance(megapool common.Address, validatorId uint32, slotTimestamp uint64, withdrawalProof WithdrawalProof, validatorProof ValidatorProof, slotProof SlotProof) ([]byte, error) {
	return rocketMegapoolManager.abi.Pack("notifyFinalBalance", megapool, validatorId, slotTimestamp, withdrawalProof, validatorProof, slotProof)
}

// PackNotifyNotExit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9188e19e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function notifyNotExit(address _megapool, uint32 _validatorId, uint64 _slotTimestamp, (uint40,(bytes,bytes32,uint64,bool,uint64,uint64,uint64,uint64),bytes32[]) _validatorProof, (uint64,bytes32[]) _slotProof) returns()
func (rocketMegapoolManager *RocketMegapoolManager) PackNotifyNotExit(megapool common.Address, validatorId uint32, slotTimestamp uint64, validatorProof ValidatorProof, slotProof SlotProof) []byte {
	enc, err := rocketMegapoolManager.abi.Pack("notifyNotExit", megapool, validatorId, slotTimestamp, validatorProof, slotProof)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackNotifyNotExit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9188e19e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function notifyNotExit(address _megapool, uint32 _validatorId, uint64 _slotTimestamp, (uint40,(bytes,bytes32,uint64,bool,uint64,uint64,uint64,uint64),bytes32[]) _validatorProof, (uint64,bytes32[]) _slotProof) returns()
func (rocketMegapoolManager *RocketMegapoolManager) TryPackNotifyNotExit(megapool common.Address, validatorId uint32, slotTimestamp uint64, validatorProof ValidatorProof, slotProof SlotProof) ([]byte, error) {
	return rocketMegapoolManager.abi.Pack("notifyNotExit", megapool, validatorId, slotTimestamp, validatorProof, slotProof)
}

// PackStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc4a8494b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function stake(address _megapool, uint32 _validatorId, uint64 _slotTimestamp, (uint40,(bytes,bytes32,uint64,bool,uint64,uint64,uint64,uint64),bytes32[]) _validatorProof, (uint64,bytes32[]) _slotProof) returns()
func (rocketMegapoolManager *RocketMegapoolManager) PackStake(megapool common.Address, validatorId uint32, slotTimestamp uint64, validatorProof ValidatorProof, slotProof SlotProof) []byte {
	enc, err := rocketMegapoolManager.abi.Pack("stake", megapool, validatorId, slotTimestamp, validatorProof, slotProof)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackStake is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc4a8494b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function stake(address _megapool, uint32 _validatorId, uint64 _slotTimestamp, (uint40,(bytes,bytes32,uint64,bool,uint64,uint64,uint64,uint64),bytes32[]) _validatorProof, (uint64,bytes32[]) _slotProof) returns()
func (rocketMegapoolManager *RocketMegapoolManager) TryPackStake(megapool common.Address, validatorId uint32, slotTimestamp uint64, validatorProof ValidatorProof, slotProof SlotProof) ([]byte, error) {
	return rocketMegapoolManager.abi.Pack("stake", megapool, validatorId, slotTimestamp, validatorProof, slotProof)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketMegapoolManager *RocketMegapoolManager) PackVersion() []byte {
	enc, err := rocketMegapoolManager.abi.Pack("version")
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
func (rocketMegapoolManager *RocketMegapoolManager) TryPackVersion() ([]byte, error) {
	return rocketMegapoolManager.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketMegapoolManager *RocketMegapoolManager) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketMegapoolManager.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
