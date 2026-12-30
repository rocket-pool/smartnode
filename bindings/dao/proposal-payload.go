package dao

import (
	"encoding/hex"
	"fmt"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	abiutils "github.com/rocket-pool/smartnode/bindings/utils/abi"
	strutils "github.com/rocket-pool/smartnode/bindings/utils/strings"
)

const (
	// MaxProposalPayloadSize caps the raw byte size of a DAO proposal payload
	// that GetProposalPayloadString will attempt to decode.
	MaxProposalPayloadSize = 128 * 1024

	// MaxProposalDecodedBytes caps the total unpacked byte footprint across all
	// arguments and elements (protecting against overlapping-offset ABI bombs).
	MaxProposalDecodedBytes = 128 * 1024

	// MaxProposalDecodedElements caps the total ABI values/elements traversed
	// when decoding a DAO proposal payload.
	MaxProposalDecodedElements = 4096
)

// Get the string representation of a proposal payload
var getProposalPayloadStringLock sync.Mutex

func GetProposalPayloadString(rp *rocketpool.RocketPool, daoName string, payload []byte, opts *bind.CallOpts) (string, error) {
	if len(payload) > MaxProposalPayloadSize {
		return "", fmt.Errorf("proposal payload exceeds maximum size (%d > %d bytes)", len(payload), MaxProposalPayloadSize)
	}

	// Lock while getting proposal payload string
	getProposalPayloadStringLock.Lock()
	defer getProposalPayloadStringLock.Unlock()

	// Get proposal DAO contract ABI
	daoContractAbi, err := rp.GetABI(daoName, opts)
	if err != nil {
		return "", fmt.Errorf("error getting '%s' DAO contract ABI: %w", daoName, err)
	}

	return formatProposalPayloadWithABI(daoContractAbi, payload)
}

func formatProposalPayloadWithABI(daoContractAbi *abi.ABI, payload []byte) (string, error) {
	if len(payload) > MaxProposalPayloadSize {
		return "", fmt.Errorf("proposal payload exceeds maximum size (%d > %d bytes)", len(payload), MaxProposalPayloadSize)
	}

	// Get proposal payload method
	method, err := daoContractAbi.MethodById(payload)
	if err != nil {
		return "", fmt.Errorf("error getting proposal payload method: %w", err)
	}

	// Get proposal payload argument values with amplification protection
	args, err := abiutils.SafeUnpackValues(method.Inputs, payload[4:], abiutils.UnpackLimits{
		MaxDecodedBytes: MaxProposalDecodedBytes,
		MaxElements:     MaxProposalDecodedElements,
	})
	if err != nil {
		return "", fmt.Errorf("error getting proposal payload arguments: %w", err)
	}

	// Format argument values as strings
	argStrs := []string{}
	for ai, arg := range args {
		switch method.Inputs[ai].Type.T {
		case abi.AddressTy:
			argStrs = append(argStrs, arg.(common.Address).Hex())
		case abi.HashTy:
			argStrs = append(argStrs, arg.(common.Hash).Hex())
		case abi.FixedBytesTy:
			fallthrough
		case abi.BytesTy:
			argStrs = append(argStrs, hex.EncodeToString(arg.([]byte)))
		default:
			argStrs = append(argStrs, fmt.Sprintf("%v", arg))
		}
	}

	// Build & return payload string
	return strutils.Sanitize(fmt.Sprintf("%s(%s)", method.RawName, strings.Join(argStrs, ","))), nil
}
