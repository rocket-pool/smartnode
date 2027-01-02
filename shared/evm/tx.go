package evm

import (
	"context"
	"encoding/hex"
	"fmt"
	"regexp"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
)

// Transaction settings
const (
	gasLimitMultiplier    float64 = 1.5
	MaxGasLimit           uint64  = 16777216 // Defined by EIP-7825
	nethermindRevertRegex string  = "Reverted 0x(?P<message>[0-9a-fA-F]+).*"
)

var nethermindRevert = regexp.MustCompile(nethermindRevertRegex)

// Tx describes a state-changing contract call
type Tx struct {
	to       common.Address
	method   string
	calldata Calldata
}

// NewTx is used by generated code to describe a state-changing call
func NewTx(to common.Address, method string, calldata Calldata) Tx {
	return Tx{to: to, method: method, calldata: calldata}
}

// EstimateGas estimates the gas limit of a transaction
func EstimateGas(client ethereum.GasEstimator, tx Tx, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	if err := checkCall(tx.to, tx.method, tx.calldata); err != nil {
		return gaslimit.Limits{}, err
	}
	limits, err := estimateGasLimit(client, tx.to, tx.calldata.data, opts)
	if err != nil {
		return gaslimit.Limits{}, fmt.Errorf("error estimating gas limit of %s: %w", tx.method, err)
	}
	return limits, nil
}

// Send signs and submits a transaction. If opts.GasLimit is 0, the safe estimate is used.
func Send(client bind.ContractBackend, tx Tx, opts *bind.TransactOpts) (*types.Transaction, error) {
	if err := checkCall(tx.to, tx.method, tx.calldata); err != nil {
		return nil, err
	}
	if opts.GasLimit == 0 {
		limits, err := EstimateGas(client, tx, opts)
		if err != nil {
			return nil, err
		}
		// Don't change the caller's options, or the next transaction sent with them would have the same limit
		withLimit := *opts
		withLimit.GasLimit = limits.Safe
		opts = &withLimit
	}
	contract := bind.NewBoundContract(tx.to, abi.ABI{}, client, client, client)
	sent, err := bind.Transact(contract, opts, tx.calldata.data)
	if err != nil {
		return nil, fmt.Errorf("error sending %s: %w", tx.method, normalizeRevert(err))
	}
	return sent, nil
}

// estimateGasLimit estimates the gas limit of raw calldata, and pads it to get a safe limit
func estimateGasLimit(client ethereum.GasEstimator, to common.Address, data []byte, opts *bind.TransactOpts) (gaslimit.Limits, error) {
	estimate, err := client.EstimateGas(context.Background(), ethereum.CallMsg{
		From:  opts.From,
		To:    &to,
		Value: opts.Value,
		Data:  data,
	})
	if err != nil {
		return gaslimit.Limits{}, fmt.Errorf("error estimating gas needed: %w", normalizeRevert(err))
	}
	return gaslimit.Limits{
		Estimated: min(estimate, MaxGasLimit),
		Safe:      min(uint64(float64(estimate)*gasLimitMultiplier), MaxGasLimit),
	}, nil
}

// normalizeRevert converts Nethermind's hex-encoded revert messages to ASCII
func normalizeRevert(err error) error {
	if err == nil {
		return nil
	}
	matches := nethermindRevert.FindStringSubmatch(err.Error())
	if matches == nil {
		return err
	}
	message, decodeErr := hex.DecodeString(matches[nethermindRevert.SubexpIndex("message")])
	if decodeErr != nil {
		return err // Return the original error if decoding failed somehow
	}
	return fmt.Errorf("Reverted: %s", string(message))
}
