// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketnodedeposit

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

// RocketNodeDepositInterfaceNodeDeposit is an auto generated low-level Go binding around an user-defined struct.
type RocketNodeDepositInterfaceNodeDeposit struct {
	BondAmount         *big.Int
	UseExpressTicket   bool
	ValidatorPubkey    []byte
	ValidatorSignature []byte
	DepositDataRoot    [32]byte
}

// RocketNodeDepositMetaData contains all meta data concerning the RocketNodeDeposit contract.
var RocketNodeDepositMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"DepositFor\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"DepositReceived\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"numberOfValidators\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalBond\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"MultiDepositReceived\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"nodeAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"Withdrawal\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_bondAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"_useExpressTicket\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"_validatorPubkey\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"_validatorSignature\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"_depositDataRoot\",\"type\":\"bytes32\"}],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"depositEthFor\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"bondAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"useExpressTicket\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"validatorPubkey\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"validatorSignature\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"depositDataRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structRocketNodeDepositInterface.NodeDeposit[]\",\"name\":\"_deposits\",\"type\":\"tuple[]\"}],\"name\":\"depositMulti\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_bondAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"_useExpressTicket\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"_validatorPubkey\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"_validatorSignature\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"_depositDataRoot\",\"type\":\"bytes32\"}],\"name\":\"depositWithCredit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_numValidators\",\"type\":\"uint256\"}],\"name\":\"getBondRequirement\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeCreditAndBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeDepositCredit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeEthBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeUsableCredit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"}],\"name\":\"getNodeUsableCreditAndBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"increaseDepositCreditBalance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"receiveVaultWithdrawalETH\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"withdrawEth\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "RocketNodeDeposit",
}

// RocketNodeDeposit is an auto generated Go binding around an Ethereum contract.
type RocketNodeDeposit struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketNodeDeposit) GetABI() abi.ABI {
	return c.abi
}

// NewRocketNodeDeposit creates a new instance of RocketNodeDeposit.
func NewRocketNodeDeposit() *RocketNodeDeposit {
	parsed, err := RocketNodeDepositMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketNodeDeposit{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketNodeDeposit) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketNodeDeposit *RocketNodeDeposit) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketNodeDeposit.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2cb47306.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function deposit(uint256 _bondAmount, bool _useExpressTicket, bytes _validatorPubkey, bytes _validatorSignature, bytes32 _depositDataRoot) payable returns()
func (rocketNodeDeposit *RocketNodeDeposit) PackDeposit(bondAmount *big.Int, useExpressTicket bool, validatorPubkey []byte, validatorSignature []byte, depositDataRoot [32]byte) []byte {
	enc, err := rocketNodeDeposit.abi.Pack("deposit", bondAmount, useExpressTicket, validatorPubkey, validatorSignature, depositDataRoot)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2cb47306.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function deposit(uint256 _bondAmount, bool _useExpressTicket, bytes _validatorPubkey, bytes _validatorSignature, bytes32 _depositDataRoot) payable returns()
func (rocketNodeDeposit *RocketNodeDeposit) TryPackDeposit(bondAmount *big.Int, useExpressTicket bool, validatorPubkey []byte, validatorSignature []byte, depositDataRoot [32]byte) ([]byte, error) {
	return rocketNodeDeposit.abi.Pack("deposit", bondAmount, useExpressTicket, validatorPubkey, validatorSignature, depositDataRoot)
}

// PackDepositEthFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeee3f07a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function depositEthFor(address _nodeAddress) payable returns()
func (rocketNodeDeposit *RocketNodeDeposit) PackDepositEthFor(nodeAddress common.Address) []byte {
	enc, err := rocketNodeDeposit.abi.Pack("depositEthFor", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDepositEthFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeee3f07a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function depositEthFor(address _nodeAddress) payable returns()
func (rocketNodeDeposit *RocketNodeDeposit) TryPackDepositEthFor(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeDeposit.abi.Pack("depositEthFor", nodeAddress)
}

// PackDepositMulti is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xea7b2bec.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function depositMulti((uint256,bool,bytes,bytes,bytes32)[] _deposits) payable returns()
func (rocketNodeDeposit *RocketNodeDeposit) PackDepositMulti(deposits []RocketNodeDepositInterfaceNodeDeposit) []byte {
	enc, err := rocketNodeDeposit.abi.Pack("depositMulti", deposits)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDepositMulti is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xea7b2bec.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function depositMulti((uint256,bool,bytes,bytes,bytes32)[] _deposits) payable returns()
func (rocketNodeDeposit *RocketNodeDeposit) TryPackDepositMulti(deposits []RocketNodeDepositInterfaceNodeDeposit) ([]byte, error) {
	return rocketNodeDeposit.abi.Pack("depositMulti", deposits)
}

// PackDepositWithCredit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe75574d6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function depositWithCredit(uint256 _bondAmount, bool _useExpressTicket, bytes _validatorPubkey, bytes _validatorSignature, bytes32 _depositDataRoot) payable returns()
func (rocketNodeDeposit *RocketNodeDeposit) PackDepositWithCredit(bondAmount *big.Int, useExpressTicket bool, validatorPubkey []byte, validatorSignature []byte, depositDataRoot [32]byte) []byte {
	enc, err := rocketNodeDeposit.abi.Pack("depositWithCredit", bondAmount, useExpressTicket, validatorPubkey, validatorSignature, depositDataRoot)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDepositWithCredit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe75574d6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function depositWithCredit(uint256 _bondAmount, bool _useExpressTicket, bytes _validatorPubkey, bytes _validatorSignature, bytes32 _depositDataRoot) payable returns()
func (rocketNodeDeposit *RocketNodeDeposit) TryPackDepositWithCredit(bondAmount *big.Int, useExpressTicket bool, validatorPubkey []byte, validatorSignature []byte, depositDataRoot [32]byte) ([]byte, error) {
	return rocketNodeDeposit.abi.Pack("depositWithCredit", bondAmount, useExpressTicket, validatorPubkey, validatorSignature, depositDataRoot)
}

// PackGetBondRequirement is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdd2a6244.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getBondRequirement(uint256 _numValidators) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) PackGetBondRequirement(numValidators *big.Int) []byte {
	enc, err := rocketNodeDeposit.abi.Pack("getBondRequirement", numValidators)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetBondRequirement is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdd2a6244.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getBondRequirement(uint256 _numValidators) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) TryPackGetBondRequirement(numValidators *big.Int) ([]byte, error) {
	return rocketNodeDeposit.abi.Pack("getBondRequirement", numValidators)
}

// UnpackGetBondRequirement is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdd2a6244.
//
// Solidity: function getBondRequirement(uint256 _numValidators) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) UnpackGetBondRequirement(data []byte) (*big.Int, error) {
	out, err := rocketNodeDeposit.abi.Unpack("getBondRequirement", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeCreditAndBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x206b4271.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeCreditAndBalance(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) PackGetNodeCreditAndBalance(nodeAddress common.Address) []byte {
	enc, err := rocketNodeDeposit.abi.Pack("getNodeCreditAndBalance", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeCreditAndBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x206b4271.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeCreditAndBalance(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) TryPackGetNodeCreditAndBalance(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeDeposit.abi.Pack("getNodeCreditAndBalance", nodeAddress)
}

// UnpackGetNodeCreditAndBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x206b4271.
//
// Solidity: function getNodeCreditAndBalance(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) UnpackGetNodeCreditAndBalance(data []byte) (*big.Int, error) {
	out, err := rocketNodeDeposit.abi.Unpack("getNodeCreditAndBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeDepositCredit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x493c9467.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeDepositCredit(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) PackGetNodeDepositCredit(nodeAddress common.Address) []byte {
	enc, err := rocketNodeDeposit.abi.Pack("getNodeDepositCredit", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeDepositCredit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x493c9467.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeDepositCredit(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) TryPackGetNodeDepositCredit(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeDeposit.abi.Pack("getNodeDepositCredit", nodeAddress)
}

// UnpackGetNodeDepositCredit is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x493c9467.
//
// Solidity: function getNodeDepositCredit(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) UnpackGetNodeDepositCredit(data []byte) (*big.Int, error) {
	out, err := rocketNodeDeposit.abi.Unpack("getNodeDepositCredit", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeEthBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6637714e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeEthBalance(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) PackGetNodeEthBalance(nodeAddress common.Address) []byte {
	enc, err := rocketNodeDeposit.abi.Pack("getNodeEthBalance", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeEthBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6637714e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeEthBalance(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) TryPackGetNodeEthBalance(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeDeposit.abi.Pack("getNodeEthBalance", nodeAddress)
}

// UnpackGetNodeEthBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6637714e.
//
// Solidity: function getNodeEthBalance(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) UnpackGetNodeEthBalance(data []byte) (*big.Int, error) {
	out, err := rocketNodeDeposit.abi.Unpack("getNodeEthBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeUsableCredit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x94082906.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeUsableCredit(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) PackGetNodeUsableCredit(nodeAddress common.Address) []byte {
	enc, err := rocketNodeDeposit.abi.Pack("getNodeUsableCredit", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeUsableCredit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x94082906.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeUsableCredit(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) TryPackGetNodeUsableCredit(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeDeposit.abi.Pack("getNodeUsableCredit", nodeAddress)
}

// UnpackGetNodeUsableCredit is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x94082906.
//
// Solidity: function getNodeUsableCredit(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) UnpackGetNodeUsableCredit(data []byte) (*big.Int, error) {
	out, err := rocketNodeDeposit.abi.Unpack("getNodeUsableCredit", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNodeUsableCreditAndBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3ee36db4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNodeUsableCreditAndBalance(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) PackGetNodeUsableCreditAndBalance(nodeAddress common.Address) []byte {
	enc, err := rocketNodeDeposit.abi.Pack("getNodeUsableCreditAndBalance", nodeAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNodeUsableCreditAndBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3ee36db4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNodeUsableCreditAndBalance(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) TryPackGetNodeUsableCreditAndBalance(nodeAddress common.Address) ([]byte, error) {
	return rocketNodeDeposit.abi.Pack("getNodeUsableCreditAndBalance", nodeAddress)
}

// UnpackGetNodeUsableCreditAndBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3ee36db4.
//
// Solidity: function getNodeUsableCreditAndBalance(address _nodeAddress) view returns(uint256)
func (rocketNodeDeposit *RocketNodeDeposit) UnpackGetNodeUsableCreditAndBalance(data []byte) (*big.Int, error) {
	out, err := rocketNodeDeposit.abi.Unpack("getNodeUsableCreditAndBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackIncreaseDepositCreditBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x643ff9fe.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function increaseDepositCreditBalance(address _nodeAddress, uint256 _amount) returns()
func (rocketNodeDeposit *RocketNodeDeposit) PackIncreaseDepositCreditBalance(nodeAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketNodeDeposit.abi.Pack("increaseDepositCreditBalance", nodeAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIncreaseDepositCreditBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x643ff9fe.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function increaseDepositCreditBalance(address _nodeAddress, uint256 _amount) returns()
func (rocketNodeDeposit *RocketNodeDeposit) TryPackIncreaseDepositCreditBalance(nodeAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketNodeDeposit.abi.Pack("increaseDepositCreditBalance", nodeAddress, amount)
}

// PackReceiveVaultWithdrawalETH is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc095415d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function receiveVaultWithdrawalETH() payable returns()
func (rocketNodeDeposit *RocketNodeDeposit) PackReceiveVaultWithdrawalETH() []byte {
	enc, err := rocketNodeDeposit.abi.Pack("receiveVaultWithdrawalETH")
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
func (rocketNodeDeposit *RocketNodeDeposit) TryPackReceiveVaultWithdrawalETH() ([]byte, error) {
	return rocketNodeDeposit.abi.Pack("receiveVaultWithdrawalETH")
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketNodeDeposit *RocketNodeDeposit) PackVersion() []byte {
	enc, err := rocketNodeDeposit.abi.Pack("version")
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
func (rocketNodeDeposit *RocketNodeDeposit) TryPackVersion() ([]byte, error) {
	return rocketNodeDeposit.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketNodeDeposit *RocketNodeDeposit) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketNodeDeposit.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackWithdrawEth is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1b9a91a4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdrawEth(address _nodeAddress, uint256 _amount) returns()
func (rocketNodeDeposit *RocketNodeDeposit) PackWithdrawEth(nodeAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketNodeDeposit.abi.Pack("withdrawEth", nodeAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdrawEth is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1b9a91a4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdrawEth(address _nodeAddress, uint256 _amount) returns()
func (rocketNodeDeposit *RocketNodeDeposit) TryPackWithdrawEth(nodeAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketNodeDeposit.abi.Pack("withdrawEth", nodeAddress, amount)
}

// RocketNodeDepositDepositFor represents a DepositFor event raised by the RocketNodeDeposit contract.
type RocketNodeDepositDepositFor struct {
	NodeAddress common.Address
	From        common.Address
	Amount      *big.Int
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketNodeDepositDepositForEventName = "DepositFor"

// ContractEventName returns the user-defined event name.
func (RocketNodeDepositDepositFor) ContractEventName() string {
	return RocketNodeDepositDepositForEventName
}

// UnpackDepositForEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event DepositFor(address indexed nodeAddress, address indexed from, uint256 amount, uint256 time)
func (rocketNodeDeposit *RocketNodeDeposit) UnpackDepositForEvent(log *types.Log) (*RocketNodeDepositDepositFor, error) {
	event := "DepositFor"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeDeposit.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeDepositDepositFor)
	if len(log.Data) > 0 {
		if err := rocketNodeDeposit.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeDeposit.abi.Events[event].Inputs {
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

// RocketNodeDepositDepositReceived represents a DepositReceived event raised by the RocketNodeDeposit contract.
type RocketNodeDepositDepositReceived struct {
	From   common.Address
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketNodeDepositDepositReceivedEventName = "DepositReceived"

// ContractEventName returns the user-defined event name.
func (RocketNodeDepositDepositReceived) ContractEventName() string {
	return RocketNodeDepositDepositReceivedEventName
}

// UnpackDepositReceivedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event DepositReceived(address indexed from, uint256 amount, uint256 time)
func (rocketNodeDeposit *RocketNodeDeposit) UnpackDepositReceivedEvent(log *types.Log) (*RocketNodeDepositDepositReceived, error) {
	event := "DepositReceived"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeDeposit.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeDepositDepositReceived)
	if len(log.Data) > 0 {
		if err := rocketNodeDeposit.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeDeposit.abi.Events[event].Inputs {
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

// RocketNodeDepositMultiDepositReceived represents a MultiDepositReceived event raised by the RocketNodeDeposit contract.
type RocketNodeDepositMultiDepositReceived struct {
	From               common.Address
	NumberOfValidators *big.Int
	TotalBond          *big.Int
	Time               *big.Int
	Raw                *types.Log // Blockchain specific contextual infos
}

const RocketNodeDepositMultiDepositReceivedEventName = "MultiDepositReceived"

// ContractEventName returns the user-defined event name.
func (RocketNodeDepositMultiDepositReceived) ContractEventName() string {
	return RocketNodeDepositMultiDepositReceivedEventName
}

// UnpackMultiDepositReceivedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event MultiDepositReceived(address indexed from, uint256 numberOfValidators, uint256 totalBond, uint256 time)
func (rocketNodeDeposit *RocketNodeDeposit) UnpackMultiDepositReceivedEvent(log *types.Log) (*RocketNodeDepositMultiDepositReceived, error) {
	event := "MultiDepositReceived"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeDeposit.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeDepositMultiDepositReceived)
	if len(log.Data) > 0 {
		if err := rocketNodeDeposit.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeDeposit.abi.Events[event].Inputs {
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

// RocketNodeDepositWithdrawal represents a Withdrawal event raised by the RocketNodeDeposit contract.
type RocketNodeDepositWithdrawal struct {
	NodeAddress common.Address
	To          common.Address
	Amount      *big.Int
	Time        *big.Int
	Raw         *types.Log // Blockchain specific contextual infos
}

const RocketNodeDepositWithdrawalEventName = "Withdrawal"

// ContractEventName returns the user-defined event name.
func (RocketNodeDepositWithdrawal) ContractEventName() string {
	return RocketNodeDepositWithdrawalEventName
}

// UnpackWithdrawalEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Withdrawal(address indexed nodeAddress, address indexed to, uint256 amount, uint256 time)
func (rocketNodeDeposit *RocketNodeDeposit) UnpackWithdrawalEvent(log *types.Log) (*RocketNodeDepositWithdrawal, error) {
	event := "Withdrawal"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketNodeDeposit.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketNodeDepositWithdrawal)
	if len(log.Data) > 0 {
		if err := rocketNodeDeposit.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketNodeDeposit.abi.Events[event].Inputs {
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
