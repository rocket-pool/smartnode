package erc20

import (
	"fmt"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/shared/units"
)

const (
	Erc20AbiString string = `[
		{
			"constant": true,
			"inputs": [],
			"name": "name",
			"outputs": [
			{
				"name": "",
				"type": "string"
			}
			],
			"payable": false,
			"type": "function"
		},
		{
			"constant": true,
			"inputs": [],
			"name": "decimals",
			"outputs": [
			{
				"name": "",
				"type": "uint8"
			}
			],
			"payable": false,
			"type": "function"
		},
		{
			"constant": true,
			"inputs": [
			{
				"name": "_owner",
				"type": "address"
			}
			],
			"name": "balanceOf",
			"outputs": [
			{
				"name": "balance",
				"type": "uint256"
			}
			],
			"payable": false,
			"type": "function"
		},
		{
			"constant": true,
			"inputs": [],
			"name": "symbol",
			"outputs": [
			{
				"name": "",
				"type": "string"
			}
			],
			"payable": false,
			"type": "function"
		},
		{
			"constant": false,
			"inputs": [
			{
				"name": "_to",
				"type": "address"
			},
			{
				"name": "_value",
				"type": "uint256"
			}
			],
			"name": "transfer",
			"outputs": [
			{
				"name": "success",
				"type": "bool"
			}
			],
			"payable": false,
			"type": "function"
		}
	]`
)

// Global container for the parsed ABI above
var (
	erc20AbiOnce sync.Once
	erc20Abi     *abi.ABI
	erc20AbiErr  error
)

func getErc20Abi() (*abi.ABI, error) {
	erc20AbiOnce.Do(func() {
		abiParsed, err := abi.JSON(strings.NewReader(Erc20AbiString))
		if err != nil {
			erc20AbiErr = fmt.Errorf("error parsing ERC20 ABI: %w", err)
			return
		}
		erc20Abi = &abiParsed
	})
	return erc20Abi, erc20AbiErr
}

type Erc20Contract struct {
	Name     string
	Symbol   string
	Decimals uint8
	contract *rocketpool.Contract
}

// Creates a contract wrapper for the ERC20 at the given address
func NewErc20Contract(address common.Address, client rocketpool.ExecutionClient, opts *bind.CallOpts) (*Erc20Contract, error) {
	// Parse the ABI
	parsedAbi, err := getErc20Abi()
	if err != nil {
		return nil, err
	}

	// Create contract
	contract := &rocketpool.Contract{
		Contract: bind.NewBoundContract(address, *parsedAbi, client, client, client),
		Address:  &address,
		ABI:      parsedAbi,
		Client:   client,
	}

	// Create the wrapper
	wrapper := &Erc20Contract{
		contract: contract,
	}

	// Get the details
	name, err := wrapper.GetName(opts)
	if err != nil {
		return nil, err
	}
	wrapper.Name = name
	symbol, err := wrapper.GetSymbol(opts)
	if err != nil {
		return nil, err
	}
	wrapper.Symbol = symbol
	decimals, err := wrapper.GetDecimals(opts)
	if err != nil {
		return nil, err
	}
	wrapper.Decimals = decimals

	return wrapper, nil
}

// Get the token name
func (c *Erc20Contract) GetName(opts *bind.CallOpts) (string, error) {
	name := new(string)
	err := c.contract.Call(opts, name, "name")
	if err != nil {
		return "", fmt.Errorf("could not get ERC20 name: %w", err)
	}
	return *name, nil
}

// Get the token symbol
func (c *Erc20Contract) GetSymbol(opts *bind.CallOpts) (string, error) {
	symbol := new(string)
	err := c.contract.Call(opts, symbol, "symbol")
	if err != nil {
		return "", fmt.Errorf("could not get ERC20 symbol: %w", err)
	}
	return *symbol, nil
}

// Get the token decimals
func (c *Erc20Contract) GetDecimals(opts *bind.CallOpts) (uint8, error) {
	decimals := new(uint8)
	err := c.contract.Call(opts, decimals, "decimals")
	if err != nil {
		return 0, fmt.Errorf("could not get ERC20 decimals: %w", err)
	}
	return *decimals, nil
}

// Get the token balance for an address
func (c *Erc20Contract) BalanceOf(address common.Address, opts *bind.CallOpts) (units.Wei, error) {
	balance := units.Wei{}
	err := c.contract.Call(opts, &balance, "balanceOf", address)
	if err != nil {
		return units.Wei{}, fmt.Errorf("could not get ERC20 balance for address %s: %w", address.Hex(), err)
	}
	return balance, nil
}

// Estimate the gas for transferring an ERC20 to another address
func (c *Erc20Contract) EstimateTransferGas(to common.Address, amount units.Wei, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	return c.contract.GetTransactionGasInfo(opts, "transfer", to, amount)
}

// Transfer an ERC20 to another address
func (c *Erc20Contract) Transfer(to common.Address, amount units.Wei, opts *bind.TransactOpts) (*types.Transaction, error) {
	tx, err := c.contract.Transact(opts, "transfer", to, amount)
	if err != nil {
		return nil, fmt.Errorf("could not transfer ERC20 to %s: %w", to.Hex(), err)
	}
	return tx, nil
}
