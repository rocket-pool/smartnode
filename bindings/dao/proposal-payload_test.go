package dao

import (
	"encoding/binary"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

func setTestWord(buf []byte, wordIdx int, val uint64) {
	binary.BigEndian.PutUint64(buf[wordIdx*32+24:wordIdx*32+32], val)
}

func TestFormatProposalPayloadWithABI_Valid(t *testing.T) {
	const testABI = `[{
		"name": "proposalUpgrade",
		"type": "function",
		"inputs": [
			{"name": "_type", "type": "string"},
			{"name": "_name", "type": "string"},
			{"name": "_contractAbi", "type": "string"},
			{"name": "_contractAddress", "type": "address"}
		],
		"outputs": []
	}]`

	parsed, err := abi.JSON(strings.NewReader(testABI))
	if err != nil {
		t.Fatalf("parse ABI: %v", err)
	}

	addr := common.HexToAddress("0x1234567890123456789012345678901234567890")
	payload, err := parsed.Pack("proposalUpgrade", "upgradeContract", "rocketNodeManager", "eJz...", addr)
	if err != nil {
		t.Fatalf("pack: %v", err)
	}

	got, err := formatProposalPayloadWithABI(&parsed, payload)
	if err != nil {
		t.Fatalf("formatProposalPayloadWithABI: %v", err)
	}
	want := "proposalUpgrade(upgradeContract,rocketNodeManager,eJz...," + addr.Hex() + ")"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFormatProposalPayloadWithABI_RejectsOversizedPayload(t *testing.T) {
	const testABI = `[{
		"name": "proposalSettingUint",
		"type": "function",
		"inputs": [
			{"name": "_settingContractName", "type": "string"},
			{"name": "_settingPath", "type": "string"},
			{"name": "_value", "type": "uint256"}
		],
		"outputs": []
	}]`

	parsed, err := abi.JSON(strings.NewReader(testABI))
	if err != nil {
		t.Fatalf("parse ABI: %v", err)
	}

	oversized := make([]byte, MaxProposalPayloadSize+1)
	copy(oversized[:4], parsed.Methods["proposalSettingUint"].ID)

	if _, err := formatProposalPayloadWithABI(&parsed, oversized); err == nil {
		t.Fatal("expected oversized payload to be rejected")
	}
}

func TestFormatProposalPayloadWithABI_RejectsOverlappingOffsetsBomb(t *testing.T) {
	const testABI = `[{
		"name": "proposalMulti",
		"type": "function",
		"inputs": [
			{"name": "a", "type": "string[]"},
			{"name": "b", "type": "string[]"}
		],
		"outputs": []
	}]`

	parsed, err := abi.JSON(strings.NewReader(testABI))
	if err != nil {
		t.Fatalf("parse ABI: %v", err)
	}
	method := parsed.Methods["proposalMulti"]

	// ~60 KiB payload (below MaxProposalPayloadSize), but overlapping offsets
	// would expand to >200 MiB if unpacked without budget validation.
	const totalWords = 1900
	const nElems = totalWords - 4
	buf := make([]byte, totalWords*32)
	setTestWord(buf, 0, 2*32)
	setTestWord(buf, 1, 2*32)
	setTestWord(buf, 2, uint64(nElems))
	setTestWord(buf, 3, uint64((totalWords-4)*32))

	payload := append(append([]byte{}, method.ID...), buf...)
	if _, err := formatProposalPayloadWithABI(&parsed, payload); err == nil {
		t.Fatal("expected overlapping-offset payload bomb to be rejected")
	}
}
