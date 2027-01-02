package main

import (
	"fmt"
	"go/format"
	"maps"
	"slices"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
)

// The package that holds the registry
const registryPackage = "network"

// generateRegistry generates a struct with all contracts, and a function that looks up their addresses
// in the one that has a getAddress(bytes32) method, which is RocketStorage
func generateRegistry(contracts map[string]*contractInfo) ([]byte, error) {
	var registries []string
	for _, name := range slices.Sorted(maps.Keys(contracts)) {
		lookup, err := contracts[name].method("getAddress")
		if err == nil && lookup.view && lookup.result == "common.Address" && len(lookup.params) == 1 && lookup.params[0].goType == "[32]byte" {
			registries = append(registries, name)
		}
	}
	if len(registries) != 1 {
		return nil, fmt.Errorf("one contract must have a getAddress(bytes32) view to look up addresses with, found %d: %v", len(registries), registries)
	}
	registry := registries[0]
	storage := contracts[registry]
	names := slices.Sorted(maps.Keys(contracts))

	var out strings.Builder
	out.WriteString(generatedHeader)
	fmt.Fprintf(&out, `package %s

import (
	"context"
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"%s"
`, registryPackage, evmPackage)
	for _, name := range names {
		fmt.Fprintf(&out, "\t%q\n", contracts[name].importPath)
	}
	out.WriteString(")\n\n// Contracts holds all contracts of the network. Those that aren't in the registry have no address.\ntype Contracts struct {\n")
	for _, name := range names {
		fmt.Fprintf(&out, "\t%s %s.Contract\n", abi.ToCamelCase(name), contracts[name].pkg)
	}
	fmt.Fprintf(&out, `}

// Load looks up the address of every contract in %[1]s. Contracts that aren't
// deployed have no address, and calling them is an error.
func Load(ctx context.Context, client bind.ContractCaller, multicall common.Address, storage common.Address, opts *bind.CallOpts) (*Contracts, error) {
	contracts := &Contracts{%[2]s: %[3]s.At(storage)}
	lookups := []struct {
		name    string
		address *common.Address
	}{
`, registry, abi.ToCamelCase(registry), storage.pkg)
	for _, name := range names {
		if name != registry {
			fmt.Fprintf(&out, "\t\t{%s.Name, &contracts.%s.Address},\n", contracts[name].pkg, abi.ToCamelCase(name))
		}
	}
	fmt.Fprintf(&out, `	}

	batch := evm.NewBatch(client, multicall)
	for _, lookup := range lookups {
		key := crypto.Keccak256Hash([]byte("contract.address"), []byte(lookup.name))
		evm.Add(batch, lookup.address, contracts.%s.GetAddress(key))
	}
	if err := batch.Execute(ctx, opts); err != nil {
		return nil, fmt.Errorf("error getting contract addresses: %%w", err)
	}
	return contracts, nil
}
`, abi.ToCamelCase(registry))
	return format.Source([]byte(out.String()))
}
