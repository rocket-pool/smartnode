package pdao

import (
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/dao/protocol"
	"github.com/rocket-pool/smartnode/bindings/types"
)

// A challenge made hours after the target block, while the proposal is still
// Pending, must be found.
func TestCollectProposalChallengesScansWholePendingPhase(t *testing.T) {
	created := time.Unix(1_800_000_000, 0)
	prop := protocol.ProtocolDaoProposalDetails{
		ID:              7,
		TargetBlock:     1000,
		CreatedTime:     created,
		ChallengeWindow: 30 * time.Minute,
		VotingStartTime: created.Add(7 * 24 * time.Hour),
		State:           types.ProtocolDaoProposalState_Destroyed,
	}
	node := common.HexToAddress("0x1234")
	// Created 100 blocks after the target block; a later-round challenge
	// two days later
	challengeBlock := uint64(1100 + 2*24*3600/12)

	var gotEnd uint64
	scan := func(p *protocol.ProtocolDaoProposalDetails, startBlock, endBlock *big.Int) ([]protocol.ChallengeSubmitted, error) {
		gotEnd = endBlock.Uint64()
		if startBlock.Uint64() <= challengeBlock && challengeBlock <= gotEnd {
			return []protocol.ChallengeSubmitted{{ProposalID: big.NewInt(7), Challenger: node, Index: big.NewInt(64)}}, nil
		}
		return nil, nil
	}

	infos, _, _, err := collectProposalChallenges([]protocol.ProtocolDaoProposalDetails{prop}, node, 12, 1024, 100_000_000, scan)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := infos[7].Challenges[64]; !ok {
		t.Fatalf("challenge at block %d not found; scan ended at block %d", challengeBlock, gotEnd)
	}
	if want := uint64(1000 + 1024 + 7*24*3600/12 + 1); gotEnd != want {
		t.Fatalf("scan ended at block %d, want %d", gotEnd, want)
	}

	// The scan never goes past the head
	if _, _, _, err := collectProposalChallenges([]protocol.ProtocolDaoProposalDetails{prop}, node, 12, 1024, 5000, scan); err != nil {
		t.Fatal(err)
	}
	if gotEnd != 5000 {
		t.Fatalf("scan ended at block %d, want the head block 5000", gotEnd)
	}
}
