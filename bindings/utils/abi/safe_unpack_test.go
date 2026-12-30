package abi

import (
	"encoding/binary"
	"math/big"
	"reflect"
	"strings"
	"testing"

	ethabi "github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

func setWord(buf []byte, wordIdx int, val uint64) {
	binary.BigEndian.PutUint64(buf[wordIdx*32+24:wordIdx*32+32], val)
}

func TestSafeUnpackValues_MatchesUnpackValues(t *testing.T) {
	const testABI = `[
		{
			"name": "complexCall",
			"type": "function",
			"inputs": [
				{"name": "names", "type": "string[]"},
				{"name": "blobs", "type": "bytes[]"},
				{"name": "matrix", "type": "uint256[2][2]"},
				{"name": "fixedStrings", "type": "string[2]"},
				{
					"name": "staticTuple",
					"type": "tuple",
					"components": [
						{"name": "a", "type": "uint256"},
						{"name": "b", "type": "address"},
						{"name": "c", "type": "bool"}
					]
				},
				{
					"name": "dynTuple",
					"type": "tuple",
					"components": [
						{"name": "label", "type": "string"},
						{"name": "nums", "type": "uint8[]"}
					]
				}
			],
			"outputs": []
		}
	]`

	parsed, err := ethabi.JSON(strings.NewReader(testABI))
	if err != nil {
		t.Fatalf("parse ABI: %v", err)
	}

	type staticTuple struct {
		A *big.Int
		B common.Address
		C bool
	}
	type dynTuple struct {
		Label string
		Nums  []uint8
	}

	packed, err := parsed.Pack(
		"complexCall",
		[]string{"alpha", "beta"},
		[][]byte{{0x01, 0x02}, {0x03, 0x04, 0x05}},
		[2][2]*big.Int{
			{big.NewInt(1), big.NewInt(2)},
			{big.NewInt(3), big.NewInt(4)},
		},
		[2]string{"left", "right"},
		staticTuple{
			A: big.NewInt(42),
			B: common.HexToAddress("0x1234567890123456789012345678901234567890"),
			C: true,
		},
		dynTuple{
			Label: "hello",
			Nums:  []uint8{1, 2, 3},
		},
	)
	if err != nil {
		t.Fatalf("pack: %v", err)
	}

	method := parsed.Methods["complexCall"]
	want, err := method.Inputs.UnpackValues(packed[4:])
	if err != nil {
		t.Fatalf("UnpackValues: %v", err)
	}
	got, err := SafeUnpackValues(method.Inputs, packed[4:], UnpackLimits{})
	if err != nil {
		t.Fatalf("SafeUnpackValues: %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SafeUnpackValues mismatch:\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestSafeUnpackValues_RejectsOverlappingStringSliceBomb(t *testing.T) {
	const sliceABI = `[{
		"name": "multi",
		"type": "function",
		"inputs": [
			{"name": "a", "type": "string[]"},
			{"name": "b", "type": "string[]"}
		],
		"outputs": []
	}]`

	parsed, err := ethabi.JSON(strings.NewReader(sliceABI))
	if err != nil {
		t.Fatalf("parse ABI: %v", err)
	}
	method := parsed.Methods["multi"]

	// Construct a ~32 KiB payload whose overlapping offsets would expand to >60 MiB
	// in go-ethereum's UnpackValues.
	const totalWords = 1024
	const nElems = totalWords - 4
	buf := make([]byte, totalWords*32)
	setWord(buf, 0, 2*32) // arg0 -> word 2
	setWord(buf, 1, 2*32) // arg1 -> word 2 (aliases arg0)
	setWord(buf, 2, uint64(nElems))
	strLen := uint64((totalWords - 4) * 32)
	setWord(buf, 3, strLen) // elem 0 points to last word (0 = empty string); elem 1..N-1 have offset 0 -> read strLen

	_, err = SafeUnpackValues(method.Inputs, buf, UnpackLimits{
		MaxDecodedBytes: 128 * 1024,
		MaxElements:     4096,
	})
	if err == nil {
		t.Fatal("expected overlapping string[] bomb to be rejected")
	}
}

func TestSafeUnpackValues_RejectsOverlappingBytesSliceBomb(t *testing.T) {
	const sliceABI = `[{
		"name": "blobs",
		"type": "function",
		"inputs": [{"name": "data", "type": "bytes[]"}],
		"outputs": []
	}]`

	parsed, err := ethabi.JSON(strings.NewReader(sliceABI))
	if err != nil {
		t.Fatalf("parse ABI: %v", err)
	}
	method := parsed.Methods["blobs"]

	const totalWords = 1024
	const nElems = totalWords - 3
	buf := make([]byte, totalWords*32)
	setWord(buf, 0, 1*32)
	setWord(buf, 1, uint64(nElems))
	strLen := uint64((totalWords - 3) * 32)
	setWord(buf, 2, strLen)

	_, err = SafeUnpackValues(method.Inputs, buf, UnpackLimits{
		MaxDecodedBytes: 128 * 1024,
		MaxElements:     4096,
	})
	if err == nil {
		t.Fatal("expected overlapping bytes[] bomb to be rejected")
	}
}

func TestSafeUnpackValues_RejectsNestedSliceBomb(t *testing.T) {
	const nestedABI = `[{
		"name": "nested",
		"type": "function",
		"inputs": [{"name": "grid", "type": "string[][]"}],
		"outputs": []
	}]`

	parsed, err := ethabi.JSON(strings.NewReader(nestedABI))
	if err != nil {
		t.Fatalf("parse ABI: %v", err)
	}
	method := parsed.Methods["nested"]

	// Outer slice has 64 elements all pointing to the same inner slice of 64 strings
	// (64 * 64 = 4096 strings from ~4 KiB input).
	const outerN = 64
	const innerN = 64
	buf := make([]byte, (1+1+outerN+1+innerN+1+8)*32)
	setWord(buf, 0, 1*32) // outer string[][] at word 1
	setWord(buf, 1, outerN)
	innerRelOffset := uint64(outerN * 32) // word 2 + outerN, relative to word 2
	for i := 0; i < outerN; i++ {
		setWord(buf, 2+i, innerRelOffset)
	}
	innerStartWord := 2 + outerN
	setWord(buf, innerStartWord, innerN)
	strRelOffset := uint64(innerN * 32) // word innerStartWord+1+innerN, relative to innerStartWord+1
	for i := 0; i < innerN; i++ {
		setWord(buf, innerStartWord+1+i, strRelOffset)
	}
	setWord(buf, innerStartWord+1+innerN, 256) // 256-byte string

	_, err = SafeUnpackValues(method.Inputs, buf, UnpackLimits{
		MaxDecodedBytes: 64 * 1024,
		MaxElements:     4096,
	})
	if err == nil {
		t.Fatal("expected nested string[][] amplification bomb to be rejected")
	}
}

func TestSafeUnpackValues_RejectsElementCountFlood(t *testing.T) {
	const sliceABI = `[{
		"name": "many",
		"type": "function",
		"inputs": [{"name": "a", "type": "string[]"}],
		"outputs": []
	}]`

	parsed, err := ethabi.JSON(strings.NewReader(sliceABI))
	if err != nil {
		t.Fatalf("parse ABI: %v", err)
	}
	method := parsed.Methods["many"]

	// 100 empty strings -> 101 elements (1 slice + 100 strings) exceeds limit of 50.
	const nElems = 100
	buf := make([]byte, (2+nElems+1)*32)
	setWord(buf, 0, 32)
	setWord(buf, 1, nElems)
	emptyOffset := uint64(nElems * 32)
	for i := 0; i < nElems; i++ {
		setWord(buf, 2+i, emptyOffset)
	}

	_, err = SafeUnpackValues(method.Inputs, buf, UnpackLimits{
		MaxDecodedBytes: 1024 * 1024,
		MaxElements:     50,
	})
	if err == nil {
		t.Fatal("expected element count flood to be rejected")
	}
}

func TestSafeUnpackValues_RejectsMalformedOffsets(t *testing.T) {
	const strABI = `[{
		"name": "echo",
		"type": "function",
		"inputs": [{"name": "s", "type": "string"}],
		"outputs": []
	}]`

	parsed, err := ethabi.JSON(strings.NewReader(strABI))
	if err != nil {
		t.Fatalf("parse ABI: %v", err)
	}
	method := parsed.Methods["echo"]

	t.Run("high bytes set in offset", func(t *testing.T) {
		buf := make([]byte, 64)
		buf[0] = 0x01 // offset >= 2^248
		if _, err := SafeUnpackValues(method.Inputs, buf, UnpackLimits{}); err == nil {
			t.Fatal("expected error for huge offset")
		}
	})

	t.Run("offset past end", func(t *testing.T) {
		buf := make([]byte, 64)
		setWord(buf, 0, 96)
		if _, err := SafeUnpackValues(method.Inputs, buf, UnpackLimits{}); err == nil {
			t.Fatal("expected error for out-of-bounds offset")
		}
	})

	t.Run("length past end", func(t *testing.T) {
		buf := make([]byte, 64)
		setWord(buf, 0, 32)
		setWord(buf, 1, 64)
		if _, err := SafeUnpackValues(method.Inputs, buf, UnpackLimits{}); err == nil {
			t.Fatal("expected error for out-of-bounds length")
		}
	})

	t.Run("truncated input", func(t *testing.T) {
		if _, err := SafeUnpackValues(method.Inputs, []byte{1, 2, 3}, UnpackLimits{}); err == nil {
			t.Fatal("expected error for truncated input")
		}
	})
}
