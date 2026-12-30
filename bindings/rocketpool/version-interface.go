package rocketpool

import (
	"fmt"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
)

const (
	rocketVersionInterfaceAbiString string = `[
		{
		  "inputs": [],
		  "name": "version",
		  "outputs": [
			{
			  "internalType": "uint8",
			  "name": "",
			  "type": "uint8"
			}
		  ],
		  "stateMutability": "view",
		  "type": "function"
		}
	]`
)

// The parsed version interface ABI, shared by all callers. It is parsed once:
// the network state loader creates version contracts from several goroutines.
var (
	versionAbiOnce sync.Once
	versionAbi     *abi.ABI
	versionAbiErr  error
)

func getVersionAbi() (*abi.ABI, error) {
	versionAbiOnce.Do(func() {
		abiParsed, err := abi.JSON(strings.NewReader(rocketVersionInterfaceAbiString))
		if err != nil {
			versionAbiErr = fmt.Errorf("error parsing version interface JSON: %w", err)
			return
		}
		versionAbi = &abiParsed
	})
	return versionAbi, versionAbiErr
}

// Get the version of the given contract
func GetContractVersion(rp *RocketPool, contractAddress common.Address, opts *bind.CallOpts) (uint8, error) {
	versionAbi, err := getVersionAbi()
	if err != nil {
		return 0, err
	}

	// Create contract
	contract := &Contract{
		Contract: bind.NewBoundContract(contractAddress, *versionAbi, rp.Client, rp.Client, rp.Client),
		Address:  &contractAddress,
		ABI:      versionAbi,
		Client:   rp.Client,
	}

	// Get the contract version
	version := new(uint8)
	if err := contract.Call(opts, version, "version"); err != nil {
		return 0, fmt.Errorf("error getting contract version: %w", err)
	}

	return *version, nil
}

// Get the rocketVersion contract binding at the given address
func GetRocketVersionContractForAddress(rp *RocketPool, address common.Address) (*Contract, error) {
	versionAbi, err := getVersionAbi()
	if err != nil {
		return nil, err
	}

	return &Contract{
		Contract: bind.NewBoundContract(address, *versionAbi, rp.Client, rp.Client, rp.Client),
		Address:  &address,
		ABI:      versionAbi,
		Client:   rp.Client,
	}, nil
}
