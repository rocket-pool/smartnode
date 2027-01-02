// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketvault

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

// RocketVaultMetaData contains all meta data concerning the RocketVault contract.
var RocketVaultMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"string\",\"name\":\"by\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"EtherDeposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"string\",\"name\":\"by\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"EtherWithdrawn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"by\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"TokenBurned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"by\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"TokenDeposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"by\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"to\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"TokenTransfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"by\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"TokenWithdrawn\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_networkContractName\",\"type\":\"string\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_networkContractName\",\"type\":\"string\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenAddress\",\"type\":\"address\"}],\"name\":\"balanceOfToken\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20Burnable\",\"name\":\"_tokenAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"burnToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"depositEther\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_networkContractName\",\"type\":\"string\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenContract\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"depositToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_networkContractName\",\"type\":\"string\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transferToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"withdrawEther\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_withdrawalAddress\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"withdrawToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "RocketVault",
}

// RocketVault is an auto generated Go binding around an Ethereum contract.
type RocketVault struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketVault) GetABI() abi.ABI {
	return c.abi
}

// NewRocketVault creates a new instance of RocketVault.
func NewRocketVault() *RocketVault {
	parsed, err := RocketVaultMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketVault{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketVault) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketVault *RocketVault) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketVault.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x35ee5f87.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOf(string _networkContractName) view returns(uint256)
func (rocketVault *RocketVault) PackBalanceOf(networkContractName string) []byte {
	enc, err := rocketVault.abi.Pack("balanceOf", networkContractName)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x35ee5f87.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function balanceOf(string _networkContractName) view returns(uint256)
func (rocketVault *RocketVault) TryPackBalanceOf(networkContractName string) ([]byte, error) {
	return rocketVault.abi.Pack("balanceOf", networkContractName)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x35ee5f87.
//
// Solidity: function balanceOf(string _networkContractName) view returns(uint256)
func (rocketVault *RocketVault) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := rocketVault.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackBalanceOfToken is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeccefff6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOfToken(string _networkContractName, address _tokenAddress) view returns(uint256)
func (rocketVault *RocketVault) PackBalanceOfToken(networkContractName string, tokenAddress common.Address) []byte {
	enc, err := rocketVault.abi.Pack("balanceOfToken", networkContractName, tokenAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBalanceOfToken is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeccefff6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function balanceOfToken(string _networkContractName, address _tokenAddress) view returns(uint256)
func (rocketVault *RocketVault) TryPackBalanceOfToken(networkContractName string, tokenAddress common.Address) ([]byte, error) {
	return rocketVault.abi.Pack("balanceOfToken", networkContractName, tokenAddress)
}

// UnpackBalanceOfToken is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xeccefff6.
//
// Solidity: function balanceOfToken(string _networkContractName, address _tokenAddress) view returns(uint256)
func (rocketVault *RocketVault) UnpackBalanceOfToken(data []byte) (*big.Int, error) {
	out, err := rocketVault.abi.Unpack("balanceOfToken", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackBurnToken is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd1df306c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function burnToken(address _tokenAddress, uint256 _amount) returns()
func (rocketVault *RocketVault) PackBurnToken(tokenAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketVault.abi.Pack("burnToken", tokenAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBurnToken is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd1df306c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function burnToken(address _tokenAddress, uint256 _amount) returns()
func (rocketVault *RocketVault) TryPackBurnToken(tokenAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketVault.abi.Pack("burnToken", tokenAddress, amount)
}

// PackDepositEther is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x98ea5fca.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function depositEther() payable returns()
func (rocketVault *RocketVault) PackDepositEther() []byte {
	enc, err := rocketVault.abi.Pack("depositEther")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDepositEther is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x98ea5fca.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function depositEther() payable returns()
func (rocketVault *RocketVault) TryPackDepositEther() ([]byte, error) {
	return rocketVault.abi.Pack("depositEther")
}

// PackDepositToken is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf4442958.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function depositToken(string _networkContractName, address _tokenContract, uint256 _amount) returns()
func (rocketVault *RocketVault) PackDepositToken(networkContractName string, tokenContract common.Address, amount *big.Int) []byte {
	enc, err := rocketVault.abi.Pack("depositToken", networkContractName, tokenContract, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDepositToken is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf4442958.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function depositToken(string _networkContractName, address _tokenContract, uint256 _amount) returns()
func (rocketVault *RocketVault) TryPackDepositToken(networkContractName string, tokenContract common.Address, amount *big.Int) ([]byte, error) {
	return rocketVault.abi.Pack("depositToken", networkContractName, tokenContract, amount)
}

// PackTransferToken is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xee91035e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transferToken(string _networkContractName, address _tokenAddress, uint256 _amount) returns()
func (rocketVault *RocketVault) PackTransferToken(networkContractName string, tokenAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketVault.abi.Pack("transferToken", networkContractName, tokenAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransferToken is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xee91035e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transferToken(string _networkContractName, address _tokenAddress, uint256 _amount) returns()
func (rocketVault *RocketVault) TryPackTransferToken(networkContractName string, tokenAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketVault.abi.Pack("transferToken", networkContractName, tokenAddress, amount)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketVault *RocketVault) PackVersion() []byte {
	enc, err := rocketVault.abi.Pack("version")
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
func (rocketVault *RocketVault) TryPackVersion() ([]byte, error) {
	return rocketVault.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketVault *RocketVault) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketVault.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// PackWithdrawEther is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3bed33ce.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdrawEther(uint256 _amount) returns()
func (rocketVault *RocketVault) PackWithdrawEther(amount *big.Int) []byte {
	enc, err := rocketVault.abi.Pack("withdrawEther", amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdrawEther is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3bed33ce.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdrawEther(uint256 _amount) returns()
func (rocketVault *RocketVault) TryPackWithdrawEther(amount *big.Int) ([]byte, error) {
	return rocketVault.abi.Pack("withdrawEther", amount)
}

// PackWithdrawToken is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x01e33667.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdrawToken(address _withdrawalAddress, address _tokenAddress, uint256 _amount) returns()
func (rocketVault *RocketVault) PackWithdrawToken(withdrawalAddress common.Address, tokenAddress common.Address, amount *big.Int) []byte {
	enc, err := rocketVault.abi.Pack("withdrawToken", withdrawalAddress, tokenAddress, amount)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdrawToken is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x01e33667.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdrawToken(address _withdrawalAddress, address _tokenAddress, uint256 _amount) returns()
func (rocketVault *RocketVault) TryPackWithdrawToken(withdrawalAddress common.Address, tokenAddress common.Address, amount *big.Int) ([]byte, error) {
	return rocketVault.abi.Pack("withdrawToken", withdrawalAddress, tokenAddress, amount)
}

// RocketVaultEtherDeposited represents a EtherDeposited event raised by the RocketVault contract.
type RocketVaultEtherDeposited struct {
	By     common.Hash
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketVaultEtherDepositedEventName = "EtherDeposited"

// ContractEventName returns the user-defined event name.
func (RocketVaultEtherDeposited) ContractEventName() string {
	return RocketVaultEtherDepositedEventName
}

// UnpackEtherDepositedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event EtherDeposited(string indexed by, uint256 amount, uint256 time)
func (rocketVault *RocketVault) UnpackEtherDepositedEvent(log *types.Log) (*RocketVaultEtherDeposited, error) {
	event := "EtherDeposited"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketVault.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketVaultEtherDeposited)
	if len(log.Data) > 0 {
		if err := rocketVault.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketVault.abi.Events[event].Inputs {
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

// RocketVaultEtherWithdrawn represents a EtherWithdrawn event raised by the RocketVault contract.
type RocketVaultEtherWithdrawn struct {
	By     common.Hash
	Amount *big.Int
	Time   *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const RocketVaultEtherWithdrawnEventName = "EtherWithdrawn"

// ContractEventName returns the user-defined event name.
func (RocketVaultEtherWithdrawn) ContractEventName() string {
	return RocketVaultEtherWithdrawnEventName
}

// UnpackEtherWithdrawnEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event EtherWithdrawn(string indexed by, uint256 amount, uint256 time)
func (rocketVault *RocketVault) UnpackEtherWithdrawnEvent(log *types.Log) (*RocketVaultEtherWithdrawn, error) {
	event := "EtherWithdrawn"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketVault.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketVaultEtherWithdrawn)
	if len(log.Data) > 0 {
		if err := rocketVault.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketVault.abi.Events[event].Inputs {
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

// RocketVaultTokenBurned represents a TokenBurned event raised by the RocketVault contract.
type RocketVaultTokenBurned struct {
	By           [32]byte
	TokenAddress common.Address
	Amount       *big.Int
	Time         *big.Int
	Raw          *types.Log // Blockchain specific contextual infos
}

const RocketVaultTokenBurnedEventName = "TokenBurned"

// ContractEventName returns the user-defined event name.
func (RocketVaultTokenBurned) ContractEventName() string {
	return RocketVaultTokenBurnedEventName
}

// UnpackTokenBurnedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event TokenBurned(bytes32 indexed by, address indexed tokenAddress, uint256 amount, uint256 time)
func (rocketVault *RocketVault) UnpackTokenBurnedEvent(log *types.Log) (*RocketVaultTokenBurned, error) {
	event := "TokenBurned"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketVault.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketVaultTokenBurned)
	if len(log.Data) > 0 {
		if err := rocketVault.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketVault.abi.Events[event].Inputs {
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

// RocketVaultTokenDeposited represents a TokenDeposited event raised by the RocketVault contract.
type RocketVaultTokenDeposited struct {
	By           [32]byte
	TokenAddress common.Address
	Amount       *big.Int
	Time         *big.Int
	Raw          *types.Log // Blockchain specific contextual infos
}

const RocketVaultTokenDepositedEventName = "TokenDeposited"

// ContractEventName returns the user-defined event name.
func (RocketVaultTokenDeposited) ContractEventName() string {
	return RocketVaultTokenDepositedEventName
}

// UnpackTokenDepositedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event TokenDeposited(bytes32 indexed by, address indexed tokenAddress, uint256 amount, uint256 time)
func (rocketVault *RocketVault) UnpackTokenDepositedEvent(log *types.Log) (*RocketVaultTokenDeposited, error) {
	event := "TokenDeposited"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketVault.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketVaultTokenDeposited)
	if len(log.Data) > 0 {
		if err := rocketVault.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketVault.abi.Events[event].Inputs {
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

// RocketVaultTokenTransfer represents a TokenTransfer event raised by the RocketVault contract.
type RocketVaultTokenTransfer struct {
	By           [32]byte
	To           [32]byte
	TokenAddress common.Address
	Amount       *big.Int
	Time         *big.Int
	Raw          *types.Log // Blockchain specific contextual infos
}

const RocketVaultTokenTransferEventName = "TokenTransfer"

// ContractEventName returns the user-defined event name.
func (RocketVaultTokenTransfer) ContractEventName() string {
	return RocketVaultTokenTransferEventName
}

// UnpackTokenTransferEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event TokenTransfer(bytes32 indexed by, bytes32 indexed to, address indexed tokenAddress, uint256 amount, uint256 time)
func (rocketVault *RocketVault) UnpackTokenTransferEvent(log *types.Log) (*RocketVaultTokenTransfer, error) {
	event := "TokenTransfer"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketVault.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketVaultTokenTransfer)
	if len(log.Data) > 0 {
		if err := rocketVault.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketVault.abi.Events[event].Inputs {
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

// RocketVaultTokenWithdrawn represents a TokenWithdrawn event raised by the RocketVault contract.
type RocketVaultTokenWithdrawn struct {
	By           [32]byte
	TokenAddress common.Address
	Amount       *big.Int
	Time         *big.Int
	Raw          *types.Log // Blockchain specific contextual infos
}

const RocketVaultTokenWithdrawnEventName = "TokenWithdrawn"

// ContractEventName returns the user-defined event name.
func (RocketVaultTokenWithdrawn) ContractEventName() string {
	return RocketVaultTokenWithdrawnEventName
}

// UnpackTokenWithdrawnEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event TokenWithdrawn(bytes32 indexed by, address indexed tokenAddress, uint256 amount, uint256 time)
func (rocketVault *RocketVault) UnpackTokenWithdrawnEvent(log *types.Log) (*RocketVaultTokenWithdrawn, error) {
	event := "TokenWithdrawn"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketVault.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketVaultTokenWithdrawn)
	if len(log.Data) > 0 {
		if err := rocketVault.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketVault.abi.Events[event].Inputs {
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
