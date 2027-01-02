// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketclaimdao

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

// RocketClaimDAOInterfacePaymentContract is an auto generated low-level Go binding around an user-defined struct.
type RocketClaimDAOInterfacePaymentContract struct {
	Recipient       common.Address
	AmountPerPeriod *big.Int
	PeriodLength    *big.Int
	LastPaymentTime *big.Int
	NumPeriods      *big.Int
	PeriodsPaid     *big.Int
}

// RocketClaimDAOMetaData contains all meta data concerning the RocketClaimDAO contract.
var RocketClaimDAOMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"string\",\"name\":\"invoiceID\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLTokensSentByDAOProtocol\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLTreasuryContractClaimed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"string\",\"name\":\"contractName\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountPerPeriod\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"startTime\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"periodLength\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"numPeriods\",\"type\":\"uint256\"}],\"name\":\"RPLTreasuryContractCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"string\",\"name\":\"contractName\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLTreasuryContractPayment\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"string\",\"name\":\"contractName\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountPerPeriod\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"periodLength\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"numPeriods\",\"type\":\"uint256\"}],\"name\":\"RPLTreasuryContractUpdated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_recipientAddress\",\"type\":\"address\"}],\"name\":\"getBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_contractName\",\"type\":\"string\"}],\"name\":\"getContract\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountPerPeriod\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"periodLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lastPaymentTime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"numPeriods\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"periodsPaid\",\"type\":\"uint256\"}],\"internalType\":\"structRocketClaimDAOInterface.PaymentContract\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_contractName\",\"type\":\"string\"}],\"name\":\"getContractExists\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_contractName\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_recipientAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amountPerPeriod\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_periodLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_startTime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_numPeriods\",\"type\":\"uint256\"}],\"name\":\"newContract\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string[]\",\"name\":\"_contractNames\",\"type\":\"string[]\"}],\"name\":\"payOutContracts\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string[]\",\"name\":\"_contractNames\",\"type\":\"string[]\"}],\"name\":\"payOutContractsAndWithdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_invoiceID\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_recipientAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"spend\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_contractName\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_recipientAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amountPerPeriod\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_periodLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_numPeriods\",\"type\":\"uint256\"}],\"name\":\"updateContract\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_recipientAddress\",\"type\":\"address\"}],\"name\":\"withdrawBalance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "RocketClaimDAO",
}

// RocketClaimDAO is an auto generated Go binding around an Ethereum contract.
type RocketClaimDAO struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketClaimDAO) GetABI() abi.ABI {
	return c.abi
}

// NewRocketClaimDAO creates a new instance of RocketClaimDAO.
func NewRocketClaimDAO() *RocketClaimDAO {
	parsed, err := RocketClaimDAOMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketClaimDAO{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketClaimDAO) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketClaimDAO *RocketClaimDAO) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketClaimDAO.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackGetBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf8b2cb4f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getBalance(address _recipientAddress) view returns(uint256)
func (rocketClaimDAO *RocketClaimDAO) PackGetBalance(recipientAddress common.Address) []byte {
	enc, err := rocketClaimDAO.abi.Pack("getBalance", recipientAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf8b2cb4f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getBalance(address _recipientAddress) view returns(uint256)
func (rocketClaimDAO *RocketClaimDAO) TryPackGetBalance(recipientAddress common.Address) ([]byte, error) {
	return rocketClaimDAO.abi.Pack("getBalance", recipientAddress)
}

// UnpackGetBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf8b2cb4f.
//
// Solidity: function getBalance(address _recipientAddress) view returns(uint256)
func (rocketClaimDAO *RocketClaimDAO) UnpackGetBalance(data []byte) (*big.Int, error) {
	out, err := rocketClaimDAO.abi.Unpack("getBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x35817773.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getContract(string _contractName) view returns((address,uint256,uint256,uint256,uint256,uint256))
func (rocketClaimDAO *RocketClaimDAO) PackGetContract(contractName string) []byte {
	enc, err := rocketClaimDAO.abi.Pack("getContract", contractName)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x35817773.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getContract(string _contractName) view returns((address,uint256,uint256,uint256,uint256,uint256))
func (rocketClaimDAO *RocketClaimDAO) TryPackGetContract(contractName string) ([]byte, error) {
	return rocketClaimDAO.abi.Pack("getContract", contractName)
}

// UnpackGetContract is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x35817773.
//
// Solidity: function getContract(string _contractName) view returns((address,uint256,uint256,uint256,uint256,uint256))
func (rocketClaimDAO *RocketClaimDAO) UnpackGetContract(data []byte) (RocketClaimDAOInterfacePaymentContract, error) {
	out, err := rocketClaimDAO.abi.Unpack("getContract", data)
	if err != nil {
		return *new(RocketClaimDAOInterfacePaymentContract), err
	}
	out0 := *abi.ConvertType(out[0], new(RocketClaimDAOInterfacePaymentContract)).(*RocketClaimDAOInterfacePaymentContract)
	return out0, nil
}

// PackGetContractExists is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x22b5b367.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getContractExists(string _contractName) view returns(bool)
func (rocketClaimDAO *RocketClaimDAO) PackGetContractExists(contractName string) []byte {
	enc, err := rocketClaimDAO.abi.Pack("getContractExists", contractName)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetContractExists is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x22b5b367.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getContractExists(string _contractName) view returns(bool)
func (rocketClaimDAO *RocketClaimDAO) TryPackGetContractExists(contractName string) ([]byte, error) {
	return rocketClaimDAO.abi.Pack("getContractExists", contractName)
}

// UnpackGetContractExists is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x22b5b367.
//
// Solidity: function getContractExists(string _contractName) view returns(bool)
func (rocketClaimDAO *RocketClaimDAO) UnpackGetContractExists(data []byte) (bool, error) {
	out, err := rocketClaimDAO.abi.Unpack("getContractExists", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackNewContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb110221f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function newContract(string _contractName, address _recipientAddress, uint256 _amountPerPeriod, uint256 _periodLength, uint256 _startTime, uint256 _numPeriods) returns()
func (rocketClaimDAO *RocketClaimDAO) PackNewContract(contractName string, recipientAddress common.Address, amountPerPeriod *big.Int, periodLength *big.Int, startTime *big.Int, numPeriods *big.Int) []byte {
	enc, err := rocketClaimDAO.abi.Pack("newContract", contractName, recipientAddress, amountPerPeriod, periodLength, startTime, numPeriods)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackNewContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb110221f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function newContract(string _contractName, address _recipientAddress, uint256 _amountPerPeriod, uint256 _periodLength, uint256 _startTime, uint256 _numPeriods) returns()
func (rocketClaimDAO *RocketClaimDAO) TryPackNewContract(contractName string, recipientAddress common.Address, amountPerPeriod *big.Int, periodLength *big.Int, startTime *big.Int, numPeriods *big.Int) ([]byte, error) {
	return rocketClaimDAO.abi.Pack("newContract", contractName, recipientAddress, amountPerPeriod, periodLength, startTime, numPeriods)
}

// PackPayOutContracts is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1fe9dbc8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function payOutContracts(string[] _contractNames) returns()
func (rocketClaimDAO *RocketClaimDAO) PackPayOutContracts(contractNames []string) []byte {
	enc, err := rocketClaimDAO.abi.Pack("payOutContracts", contractNames)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPayOutContracts is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1fe9dbc8.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function payOutContracts(string[] _contractNames) returns()
func (rocketClaimDAO *RocketClaimDAO) TryPackPayOutContracts(contractNames []string) ([]byte, error) {
	return rocketClaimDAO.abi.Pack("payOutContracts", contractNames)
}

// PackPayOutContractsAndWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x79bfbbab.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function payOutContractsAndWithdraw(string[] _contractNames) returns()
func (rocketClaimDAO *RocketClaimDAO) PackPayOutContractsAndWithdraw(contractNames []string) []byte {
	enc, err := rocketClaimDAO.abi.Pack("payOutContractsAndWithdraw", contractNames)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPayOutContractsAndWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x79bfbbab.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function payOutContractsAndWithdraw(string[] _contractNames) returns()
func (rocketClaimDAO *RocketClaimDAO) TryPackPayOutContractsAndWithdraw(contractNames []string) ([]byte, error) {
	return rocketClaimDAO.abi.Pack("payOutContractsAndWithdraw", contractNames)
}

// PackSpend is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x082ef32b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function spend(string _invoiceID, address _recipientAddress, uint256 _amount) returns()
func (rocketClaimDAO *RocketClaimDAO) PackSpend(invoiceID string, recipientAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketClaimDAO.abi.Pack("spend", invoiceID, recipientAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSpend is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x082ef32b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function spend(string _invoiceID, address _recipientAddress, uint256 _amount) returns()
func (rocketClaimDAO *RocketClaimDAO) TryPackSpend(invoiceID string, recipientAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketClaimDAO.abi.Pack("spend", invoiceID, recipientAddress, amount)
}

// PackUpdateContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x283dee81.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function updateContract(string _contractName, address _recipientAddress, uint256 _amountPerPeriod, uint256 _periodLength, uint256 _numPeriods) returns()
func (rocketClaimDAO *RocketClaimDAO) PackUpdateContract(contractName string, recipientAddress common.Address, amountPerPeriod *big.Int, periodLength *big.Int, numPeriods *big.Int) []byte {
	enc, err := rocketClaimDAO.abi.Pack("updateContract", contractName, recipientAddress, amountPerPeriod, periodLength, numPeriods)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUpdateContract is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x283dee81.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function updateContract(string _contractName, address _recipientAddress, uint256 _amountPerPeriod, uint256 _periodLength, uint256 _numPeriods) returns()
func (rocketClaimDAO *RocketClaimDAO) TryPackUpdateContract(contractName string, recipientAddress common.Address, amountPerPeriod *big.Int, periodLength *big.Int, numPeriods *big.Int) ([]byte, error) {
	return rocketClaimDAO.abi.Pack("updateContract", contractName, recipientAddress, amountPerPeriod, periodLength, numPeriods)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketClaimDAO *RocketClaimDAO) PackVersion() []byte {
	enc, err := rocketClaimDAO.abi.Pack("version")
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
func (rocketClaimDAO *RocketClaimDAO) TryPackVersion() ([]byte, error) {
	return rocketClaimDAO.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketClaimDAO *RocketClaimDAO) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketClaimDAO.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackWithdrawBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x756af45f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdrawBalance(address _recipientAddress) returns()
func (rocketClaimDAO *RocketClaimDAO) PackWithdrawBalance(recipientAddress common.Address) []byte {
	enc, err := rocketClaimDAO.abi.Pack("withdrawBalance", recipientAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdrawBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x756af45f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdrawBalance(address _recipientAddress) returns()
func (rocketClaimDAO *RocketClaimDAO) TryPackWithdrawBalance(recipientAddress common.Address) ([]byte, error) {
	return rocketClaimDAO.abi.Pack("withdrawBalance", recipientAddress)
}

// RocketClaimDAORPLTokensSentByDAOProtocol represents a RPLTokensSentByDAOProtocol event raised by the RocketClaimDAO contract.
type RocketClaimDAORPLTokensSentByDAOProtocol struct {
	InvoiceID common.Hash
	From      common.Address
	To        common.Address
	Amount    *big.Int
	Time      *big.Int
	Raw       *types.Log // Blockchain specific contextual infos
}

const RocketClaimDAORPLTokensSentByDAOProtocolEventName = "RPLTokensSentByDAOProtocol"

// ContractEventName returns the user-defined event name.
func (RocketClaimDAORPLTokensSentByDAOProtocol) ContractEventName() string {
	return RocketClaimDAORPLTokensSentByDAOProtocolEventName
}

// UnpackRPLTokensSentByDAOProtocolEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLTokensSentByDAOProtocol(string indexed invoiceID, address indexed from, address indexed to, uint256 amount, uint256 time)
func (rocketClaimDAO *RocketClaimDAO) UnpackRPLTokensSentByDAOProtocolEvent(log *types.Log) (*RocketClaimDAORPLTokensSentByDAOProtocol, error) {
	event := "RPLTokensSentByDAOProtocol"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketClaimDAO.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketClaimDAORPLTokensSentByDAOProtocol)
	if len(log.Data) > 0 {
		if err := rocketClaimDAO.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketClaimDAO.abi.Events[event].Inputs {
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

// RocketClaimDAORPLTreasuryContractClaimed represents a RPLTreasuryContractClaimed event raised by the RocketClaimDAO contract.
type RocketClaimDAORPLTreasuryContractClaimed struct {
	Recipient common.Address
	Amount    *big.Int
	Time      *big.Int
	Raw       *types.Log // Blockchain specific contextual infos
}

const RocketClaimDAORPLTreasuryContractClaimedEventName = "RPLTreasuryContractClaimed"

// ContractEventName returns the user-defined event name.
func (RocketClaimDAORPLTreasuryContractClaimed) ContractEventName() string {
	return RocketClaimDAORPLTreasuryContractClaimedEventName
}

// UnpackRPLTreasuryContractClaimedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLTreasuryContractClaimed(address indexed recipient, uint256 amount, uint256 time)
func (rocketClaimDAO *RocketClaimDAO) UnpackRPLTreasuryContractClaimedEvent(log *types.Log) (*RocketClaimDAORPLTreasuryContractClaimed, error) {
	event := "RPLTreasuryContractClaimed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketClaimDAO.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketClaimDAORPLTreasuryContractClaimed)
	if len(log.Data) > 0 {
		if err := rocketClaimDAO.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketClaimDAO.abi.Events[event].Inputs {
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

// RocketClaimDAORPLTreasuryContractCreated represents a RPLTreasuryContractCreated event raised by the RocketClaimDAO contract.
type RocketClaimDAORPLTreasuryContractCreated struct {
	ContractName    common.Hash
	Recipient       common.Address
	AmountPerPeriod *big.Int
	StartTime       *big.Int
	PeriodLength    *big.Int
	NumPeriods      *big.Int
	Raw             *types.Log // Blockchain specific contextual infos
}

const RocketClaimDAORPLTreasuryContractCreatedEventName = "RPLTreasuryContractCreated"

// ContractEventName returns the user-defined event name.
func (RocketClaimDAORPLTreasuryContractCreated) ContractEventName() string {
	return RocketClaimDAORPLTreasuryContractCreatedEventName
}

// UnpackRPLTreasuryContractCreatedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLTreasuryContractCreated(string indexed contractName, address indexed recipient, uint256 amountPerPeriod, uint256 startTime, uint256 periodLength, uint256 numPeriods)
func (rocketClaimDAO *RocketClaimDAO) UnpackRPLTreasuryContractCreatedEvent(log *types.Log) (*RocketClaimDAORPLTreasuryContractCreated, error) {
	event := "RPLTreasuryContractCreated"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketClaimDAO.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketClaimDAORPLTreasuryContractCreated)
	if len(log.Data) > 0 {
		if err := rocketClaimDAO.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketClaimDAO.abi.Events[event].Inputs {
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

// RocketClaimDAORPLTreasuryContractPayment represents a RPLTreasuryContractPayment event raised by the RocketClaimDAO contract.
type RocketClaimDAORPLTreasuryContractPayment struct {
	ContractName common.Hash
	Recipient    common.Address
	Amount       *big.Int
	Time         *big.Int
	Raw          *types.Log // Blockchain specific contextual infos
}

const RocketClaimDAORPLTreasuryContractPaymentEventName = "RPLTreasuryContractPayment"

// ContractEventName returns the user-defined event name.
func (RocketClaimDAORPLTreasuryContractPayment) ContractEventName() string {
	return RocketClaimDAORPLTreasuryContractPaymentEventName
}

// UnpackRPLTreasuryContractPaymentEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLTreasuryContractPayment(string indexed contractName, address indexed recipient, uint256 amount, uint256 time)
func (rocketClaimDAO *RocketClaimDAO) UnpackRPLTreasuryContractPaymentEvent(log *types.Log) (*RocketClaimDAORPLTreasuryContractPayment, error) {
	event := "RPLTreasuryContractPayment"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketClaimDAO.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketClaimDAORPLTreasuryContractPayment)
	if len(log.Data) > 0 {
		if err := rocketClaimDAO.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketClaimDAO.abi.Events[event].Inputs {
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

// RocketClaimDAORPLTreasuryContractUpdated represents a RPLTreasuryContractUpdated event raised by the RocketClaimDAO contract.
type RocketClaimDAORPLTreasuryContractUpdated struct {
	ContractName    common.Hash
	Recipient       common.Address
	AmountPerPeriod *big.Int
	PeriodLength    *big.Int
	NumPeriods      *big.Int
	Raw             *types.Log // Blockchain specific contextual infos
}

const RocketClaimDAORPLTreasuryContractUpdatedEventName = "RPLTreasuryContractUpdated"

// ContractEventName returns the user-defined event name.
func (RocketClaimDAORPLTreasuryContractUpdated) ContractEventName() string {
	return RocketClaimDAORPLTreasuryContractUpdatedEventName
}

// UnpackRPLTreasuryContractUpdatedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLTreasuryContractUpdated(string indexed contractName, address indexed recipient, uint256 amountPerPeriod, uint256 periodLength, uint256 numPeriods)
func (rocketClaimDAO *RocketClaimDAO) UnpackRPLTreasuryContractUpdatedEvent(log *types.Log) (*RocketClaimDAORPLTreasuryContractUpdated, error) {
	event := "RPLTreasuryContractUpdated"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketClaimDAO.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketClaimDAORPLTreasuryContractUpdated)
	if len(log.Data) > 0 {
		if err := rocketClaimDAO.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketClaimDAO.abi.Events[event].Inputs {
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
