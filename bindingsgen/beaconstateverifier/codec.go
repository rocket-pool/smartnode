// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package beaconstateverifier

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

// BeaconStateVerifierMetaData contains all meta data concerning the BeaconStateVerifier contract.
var BeaconStateVerifierMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_slotsPerHistoricalRoot\",\"type\":\"uint256\"},{\"internalType\":\"uint64[5]\",\"name\":\"_forkSlots\",\"type\":\"uint64[5]\"},{\"internalType\":\"address\",\"name\":\"_beaconRoots\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_genesisTime\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"_genesisValidatorRoot\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"_slotTimestamp\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"uint64\",\"name\":\"slot\",\"type\":\"uint64\"},{\"internalType\":\"bytes32[]\",\"name\":\"witnesses\",\"type\":\"bytes32[]\"}],\"internalType\":\"structSlotProof\",\"name\":\"_proof\",\"type\":\"tuple\"}],\"name\":\"verifySlot\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"_slotTimestamp\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"_slot\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"uint40\",\"name\":\"validatorIndex\",\"type\":\"uint40\"},{\"components\":[{\"internalType\":\"bytes\",\"name\":\"pubkey\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"withdrawalCredentials\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"effectiveBalance\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"slashed\",\"type\":\"bool\"},{\"internalType\":\"uint64\",\"name\":\"activationEligibilityEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"activationEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"exitEpoch\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"withdrawableEpoch\",\"type\":\"uint64\"}],\"internalType\":\"structValidator\",\"name\":\"validator\",\"type\":\"tuple\"},{\"internalType\":\"bytes32[]\",\"name\":\"witnesses\",\"type\":\"bytes32[]\"}],\"internalType\":\"structValidatorProof\",\"name\":\"_proof\",\"type\":\"tuple\"}],\"name\":\"verifyValidator\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"_slotTimestamp\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"_slot\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"uint64\",\"name\":\"withdrawalSlot\",\"type\":\"uint64\"},{\"internalType\":\"uint16\",\"name\":\"withdrawalNum\",\"type\":\"uint16\"},{\"components\":[{\"internalType\":\"uint64\",\"name\":\"index\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"validatorIndex\",\"type\":\"uint64\"},{\"internalType\":\"bytes20\",\"name\":\"withdrawalCredentials\",\"type\":\"bytes20\"},{\"internalType\":\"uint64\",\"name\":\"amountInGwei\",\"type\":\"uint64\"}],\"internalType\":\"structWithdrawal\",\"name\":\"withdrawal\",\"type\":\"tuple\"},{\"internalType\":\"bytes32[]\",\"name\":\"witnesses\",\"type\":\"bytes32[]\"}],\"internalType\":\"structWithdrawalProof\",\"name\":\"_proof\",\"type\":\"tuple\"}],\"name\":\"verifyWithdrawal\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "BeaconStateVerifier",
}

// BeaconStateVerifier is an auto generated Go binding around an Ethereum contract.
type BeaconStateVerifier struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *BeaconStateVerifier) GetABI() abi.ABI {
	return c.abi
}

// NewBeaconStateVerifier creates a new instance of BeaconStateVerifier.
func NewBeaconStateVerifier() *BeaconStateVerifier {
	parsed, err := BeaconStateVerifierMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &BeaconStateVerifier{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *BeaconStateVerifier) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress, uint256 _slotsPerHistoricalRoot, uint64[5] _forkSlots, address _beaconRoots, uint256 _genesisTime, bytes32 _genesisValidatorRoot) returns()
func (beaconStateVerifier *BeaconStateVerifier) PackConstructor(_rocketStorageAddress common.Address, _slotsPerHistoricalRoot *big.Int, _forkSlots [5]uint64, _beaconRoots common.Address, _genesisTime *big.Int, _genesisValidatorRoot [32]byte) []byte {
	enc, err := beaconStateVerifier.abi.Pack("", _rocketStorageAddress, _slotsPerHistoricalRoot, _forkSlots, _beaconRoots, _genesisTime, _genesisValidatorRoot)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackVerifySlot is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd223ff37.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function verifySlot(uint64 _slotTimestamp, (uint64,bytes32[]) _proof) view returns(bool)
func (beaconStateVerifier *BeaconStateVerifier) PackVerifySlot(slotTimestamp uint64, proof SlotProof) []byte {
	enc, err := beaconStateVerifier.abi.Pack("verifySlot", slotTimestamp, proof)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVerifySlot is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd223ff37.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function verifySlot(uint64 _slotTimestamp, (uint64,bytes32[]) _proof) view returns(bool)
func (beaconStateVerifier *BeaconStateVerifier) TryPackVerifySlot(slotTimestamp uint64, proof SlotProof) ([]byte, error) {
	return beaconStateVerifier.abi.Pack("verifySlot", slotTimestamp, proof)
}

// UnpackVerifySlot is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd223ff37.
//
// Solidity: function verifySlot(uint64 _slotTimestamp, (uint64,bytes32[]) _proof) view returns(bool)
func (beaconStateVerifier *BeaconStateVerifier) UnpackVerifySlot(data []byte) (bool, error) {
	out, err := beaconStateVerifier.abi.Unpack("verifySlot", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackVerifyValidator is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1067798d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function verifyValidator(uint64 _slotTimestamp, uint64 _slot, (uint40,(bytes,bytes32,uint64,bool,uint64,uint64,uint64,uint64),bytes32[]) _proof) view returns(bool)
func (beaconStateVerifier *BeaconStateVerifier) PackVerifyValidator(slotTimestamp uint64, slot uint64, proof ValidatorProof) []byte {
	enc, err := beaconStateVerifier.abi.Pack("verifyValidator", slotTimestamp, slot, proof)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVerifyValidator is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1067798d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function verifyValidator(uint64 _slotTimestamp, uint64 _slot, (uint40,(bytes,bytes32,uint64,bool,uint64,uint64,uint64,uint64),bytes32[]) _proof) view returns(bool)
func (beaconStateVerifier *BeaconStateVerifier) TryPackVerifyValidator(slotTimestamp uint64, slot uint64, proof ValidatorProof) ([]byte, error) {
	return beaconStateVerifier.abi.Pack("verifyValidator", slotTimestamp, slot, proof)
}

// UnpackVerifyValidator is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1067798d.
//
// Solidity: function verifyValidator(uint64 _slotTimestamp, uint64 _slot, (uint40,(bytes,bytes32,uint64,bool,uint64,uint64,uint64,uint64),bytes32[]) _proof) view returns(bool)
func (beaconStateVerifier *BeaconStateVerifier) UnpackVerifyValidator(data []byte) (bool, error) {
	out, err := beaconStateVerifier.abi.Unpack("verifyValidator", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackVerifyWithdrawal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1da2bed2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function verifyWithdrawal(uint64 _slotTimestamp, uint64 _slot, (uint64,uint16,(uint64,uint64,bytes20,uint64),bytes32[]) _proof) view returns(bool)
func (beaconStateVerifier *BeaconStateVerifier) PackVerifyWithdrawal(slotTimestamp uint64, slot uint64, proof WithdrawalProof) []byte {
	enc, err := beaconStateVerifier.abi.Pack("verifyWithdrawal", slotTimestamp, slot, proof)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVerifyWithdrawal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1da2bed2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function verifyWithdrawal(uint64 _slotTimestamp, uint64 _slot, (uint64,uint16,(uint64,uint64,bytes20,uint64),bytes32[]) _proof) view returns(bool)
func (beaconStateVerifier *BeaconStateVerifier) TryPackVerifyWithdrawal(slotTimestamp uint64, slot uint64, proof WithdrawalProof) ([]byte, error) {
	return beaconStateVerifier.abi.Pack("verifyWithdrawal", slotTimestamp, slot, proof)
}

// UnpackVerifyWithdrawal is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1da2bed2.
//
// Solidity: function verifyWithdrawal(uint64 _slotTimestamp, uint64 _slot, (uint64,uint16,(uint64,uint64,bytes20,uint64),bytes32[]) _proof) view returns(bool)
func (beaconStateVerifier *BeaconStateVerifier) UnpackVerifyWithdrawal(data []byte) (bool, error) {
	out, err := beaconStateVerifier.abi.Unpack("verifyWithdrawal", data)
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
func (beaconStateVerifier *BeaconStateVerifier) PackVersion() []byte {
	enc, err := beaconStateVerifier.abi.Pack("version")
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
func (beaconStateVerifier *BeaconStateVerifier) TryPackVersion() ([]byte, error) {
	return beaconStateVerifier.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (beaconStateVerifier *BeaconStateVerifier) UnpackVersion(data []byte) (uint8, error) {
	out, err := beaconStateVerifier.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}
