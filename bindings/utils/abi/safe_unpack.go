package abi

import (
	"encoding/binary"
	"fmt"

	ethabi "github.com/ethereum/go-ethereum/accounts/abi"
)

const (
	// DefaultMaxDecodedBytes bounds the total decoded memory footprint of a single
	// ABI payload unpack (including duplicated data referenced by overlapping offsets).
	DefaultMaxDecodedBytes = 128 * 1024

	// DefaultMaxElements bounds the total number of ABI values/elements traversed
	// while unpacking a single payload.
	DefaultMaxElements = 4096

	// defaultMaxDepth bounds ABI type nesting depth during pre-validation.
	defaultMaxDepth = 32

	// wordSize is the EVM ABI word size in bytes.
	wordSize = 32
)

// UnpackLimits configures resource bounds for SafeUnpackValues.
type UnpackLimits struct {
	MaxDecodedBytes int
	MaxElements     int
	MaxDepth        int
}

// SafeUnpackValues validates that unpacking data with inputs stays within the
// given decoded byte and element limits before delegating to inputs.UnpackValues.
//
// go-ethereum's ABI decoder permits overlapping offsets in dynamic arrays/slices
// (e.g. string[] / bytes[]), allowing a small payload to expand quadratically
// or exponentially in memory. Pre-validating the ABI structure without
// allocating prevents OOM amplification attacks.
func SafeUnpackValues(inputs ethabi.Arguments, data []byte, limits UnpackLimits) ([]any, error) {
	if err := ValidateUnpackBudget(inputs, data, limits); err != nil {
		return nil, err
	}
	return inputs.UnpackValues(data)
}

// ValidateUnpackBudget walks ABI-encoded data according to inputs without
// allocating decoded Go values and returns an error if the decoded output would
// exceed the configured limits or if the encoding is malformed.
func ValidateUnpackBudget(inputs ethabi.Arguments, data []byte, limits UnpackLimits) error {
	if limits.MaxDecodedBytes <= 0 {
		limits.MaxDecodedBytes = DefaultMaxDecodedBytes
	}
	if limits.MaxElements <= 0 {
		limits.MaxElements = DefaultMaxElements
	}
	if limits.MaxDepth <= 0 {
		limits.MaxDepth = defaultMaxDepth
	}

	b := &unpackBudget{
		maxBytes:    limits.MaxDecodedBytes,
		maxElements: limits.MaxElements,
		maxDepth:    limits.MaxDepth,
	}

	virtualArgs := 0
	index := 0
	for _, arg := range inputs {
		if arg.Indexed {
			continue
		}
		if err := validateType((index+virtualArgs)*wordSize, arg.Type, data, b, 0); err != nil {
			return err
		}
		if arg.Type.T == ethabi.ArrayTy && !isDynamicType(arg.Type) {
			virtualArgs += getTypeSize(arg.Type)/wordSize - 1
		} else if arg.Type.T == ethabi.TupleTy && !isDynamicType(arg.Type) {
			virtualArgs += getTypeSize(arg.Type)/wordSize - 1
		}
		index++
	}

	return nil
}

type unpackBudget struct {
	usedBytes    int
	maxBytes     int
	usedElements int
	maxElements  int
	maxDepth     int
}

func (b *unpackBudget) chargeElements(n int) error {
	if n < 0 || n > b.maxElements-b.usedElements {
		return fmt.Errorf("abi payload exceeds maximum element limit (%d)", b.maxElements)
	}
	b.usedElements += n
	return nil
}

func (b *unpackBudget) chargeBytes(n int) error {
	if n < 0 || n > b.maxBytes-b.usedBytes {
		return fmt.Errorf("abi payload exceeds maximum decoded size (%d bytes)", b.maxBytes)
	}
	b.usedBytes += n
	return nil
}

func validateType(index int, t ethabi.Type, output []byte, b *unpackBudget, depth int) error {
	if depth > b.maxDepth {
		return fmt.Errorf("abi payload exceeds maximum nesting depth (%d)", b.maxDepth)
	}
	if err := b.chargeElements(1); err != nil {
		return err
	}
	if index < 0 || index > len(output) || len(output)-index < wordSize {
		return fmt.Errorf("abi: cannot marshal in to go type: length insufficient %d require %d", len(output), index+wordSize)
	}

	var begin, length int
	var err error
	if requiresLengthPrefix(t) {
		begin, length, err = lengthPrefixPointsTo(index, output)
		if err != nil {
			return err
		}
	}

	switch t.T {
	case ethabi.TupleTy:
		if err := b.chargeBytes(wordSize); err != nil {
			return err
		}
		sub := output[index:]
		if isDynamicType(t) {
			offset, err := readOffset(index, output)
			if err != nil {
				return err
			}
			sub = output[offset:]
		}
		return validateTuple(t, sub, b, depth+1)

	case ethabi.SliceTy:
		if err := b.chargeBytes(wordSize); err != nil {
			return err
		}
		return validateSequence(t, output[begin:], length, b, depth+1)

	case ethabi.ArrayTy:
		if err := b.chargeBytes(wordSize); err != nil {
			return err
		}
		sub := output[index:]
		if isDynamicType(*t.Elem) {
			offset, err := readOffset(index, output)
			if err != nil {
				return err
			}
			sub = output[offset:]
		}
		return validateSequence(t, sub, t.Size, b, depth+1)

	case ethabi.StringTy, ethabi.BytesTy:
		if err := b.chargeBytes(wordSize); err != nil {
			return err
		}
		return b.chargeBytes(length)

	case ethabi.IntTy, ethabi.UintTy, ethabi.BoolTy, ethabi.AddressTy, ethabi.HashTy, ethabi.FixedBytesTy, ethabi.FunctionTy:
		return b.chargeBytes(wordSize)

	default:
		return fmt.Errorf("abi: unknown type %v", t.T)
	}
}

func validateSequence(t ethabi.Type, output []byte, size int, b *unpackBudget, depth int) error {
	if size < 0 {
		return fmt.Errorf("cannot marshal input to array, size is negative (%d)", size)
	}
	if uint64(size) > uint64(len(output))/wordSize {
		return fmt.Errorf("abi: cannot marshal into go array: length %d exceeds slice boundary (len=%d)", size, len(output))
	}

	elemSize := getTypeSize(*t.Elem)
	if elemSize > 0 && uint64(size) > uint64(len(output))/uint64(elemSize) {
		return fmt.Errorf("abi: cannot marshal into go array: length %d exceeds slice boundary (len=%d)", size, len(output))
	}

	for i, j := 0, 0; j < size; i, j = i+elemSize, j+1 {
		if err := validateType(i, *t.Elem, output, b, depth); err != nil {
			return err
		}
	}
	return nil
}

func validateTuple(t ethabi.Type, output []byte, b *unpackBudget, depth int) error {
	virtualArgs := 0
	for index, elem := range t.TupleElems {
		if err := validateType((index+virtualArgs)*wordSize, *elem, output, b, depth); err != nil {
			return err
		}
		if elem.T == ethabi.ArrayTy && !isDynamicType(*elem) {
			virtualArgs += getTypeSize(*elem)/wordSize - 1
		} else if elem.T == ethabi.TupleTy && !isDynamicType(*elem) {
			virtualArgs += getTypeSize(*elem)/wordSize - 1
		}
	}
	return nil
}

// readUint64Word parses a 32-byte big-endian ABI word as uint64 without allocating.
func readUint64Word(word []byte) (uint64, error) {
	for _, b := range word[:24] {
		if b != 0 {
			return 0, fmt.Errorf("abi offset/length larger than uint64")
		}
	}
	return binary.BigEndian.Uint64(word[24:32]), nil
}

func readOffset(index int, output []byte) (int, error) {
	offset, err := readUint64Word(output[index : index+wordSize])
	if err != nil {
		return 0, err
	}
	if offset > uint64(len(output)) {
		return 0, fmt.Errorf("abi: offset %d would go over slice boundary (len=%d)", offset, len(output))
	}
	return int(offset), nil
}

func lengthPrefixPointsTo(index int, output []byte) (int, int, error) {
	offset, err := readUint64Word(output[index : index+wordSize])
	if err != nil {
		return 0, 0, err
	}
	if offset > uint64(len(output)) || uint64(len(output))-offset < wordSize {
		return 0, 0, fmt.Errorf("abi: offset %d would go over slice boundary (len=%d)", offset, len(output))
	}
	offsetEnd := int(offset) + wordSize

	length, err := readUint64Word(output[offsetEnd-wordSize : offsetEnd])
	if err != nil {
		return 0, 0, err
	}
	if length > uint64(len(output)-offsetEnd) {
		return 0, 0, fmt.Errorf("abi: length insufficient %d require %d", len(output), uint64(offsetEnd)+length)
	}
	return offsetEnd, int(length), nil
}

func requiresLengthPrefix(t ethabi.Type) bool {
	return t.T == ethabi.StringTy || t.T == ethabi.BytesTy || t.T == ethabi.SliceTy
}

func isDynamicType(t ethabi.Type) bool {
	if t.T == ethabi.TupleTy {
		for _, elem := range t.TupleElems {
			if isDynamicType(*elem) {
				return true
			}
		}
		return false
	}
	return t.T == ethabi.StringTy || t.T == ethabi.BytesTy || t.T == ethabi.SliceTy || (t.T == ethabi.ArrayTy && isDynamicType(*t.Elem))
}

func getTypeSize(t ethabi.Type) int {
	if t.T == ethabi.ArrayTy && !isDynamicType(*t.Elem) {
		if t.Elem.T == ethabi.ArrayTy || t.Elem.T == ethabi.TupleTy {
			return t.Size * getTypeSize(*t.Elem)
		}
		return t.Size * wordSize
	} else if t.T == ethabi.TupleTy && !isDynamicType(t) {
		total := 0
		for _, elem := range t.TupleElems {
			total += getTypeSize(*elem)
		}
		return total
	}
	return wordSize
}
