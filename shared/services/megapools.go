package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"net/http"
	"strconv"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/network"
	"github.com/rocket-pool/smartnode/bindings/node"
	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/settings/protocol"
	"github.com/rocket-pool/smartnode/bindings/storage"
	"github.com/rocket-pool/smartnode/bindings/tokens"
	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/bindings/utils/multicall"
	rpstate "github.com/rocket-pool/smartnode/bindings/utils/state"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/performance"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	"github.com/rocket-pool/smartnode/shared/types/api"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
	"github.com/rocket-pool/smartnode/shared/types/eth2"
	"github.com/rocket-pool/smartnode/shared/types/eth2/fork/electra"
	"github.com/rocket-pool/smartnode/shared/types/eth2/fork/fulu"
	"github.com/rocket-pool/smartnode/shared/types/eth2/fork/gloas"
	"github.com/rocket-pool/smartnode/shared/types/eth2/generic"
	"github.com/rocket-pool/smartnode/shared/units"
)

const MAX_WITHDRAWAL_SLOT_DISTANCE = 144000 // 20 days.

// API URL for the withdrawal proofs (base URL + network + withdrawal slot + validator index)
const apiURL = "https://api.rocketpool.net/%s/withdrawals/proofs/%d/%d/%d"

type Withdrawal struct {
	Index                 uint64         `json:"index"`
	ValidatorIndex        uint64         `json:"validatorIndex"`
	WithdrawalCredentials common.Address `json:"withdrawalCredentials"`
	AmountInGwei          uint64         `json:"amountInGwei"`
}
type WithdrawalProofResponse struct {
	Slot           uint64        `json:"slot"`
	WithdrawalSlot uint64        `json:"withdrawalSlot"`
	WithdrawalNum  uint16        `json:"withdrawalNum"`
	Withdrawal     Withdrawal    `json:"withdrawal"`
	Witnesses      []common.Hash `json:"witnesses"`
}

func GetValidatorProof(c *cli.Command, slot uint64, wallet wallet.Wallet, eth2Config beacon.Eth2Config, validatorPubkey types.ValidatorPubkey, beaconState eth2.BeaconState) (megapool.ValidatorProof, uint64, megapool.SlotProof, error) {

	bc, err := GetBeaconClient(c)
	if err != nil {
		return megapool.ValidatorProof{}, 0, megapool.SlotProof{}, err
	}

	if beaconState == nil {
		beaconState, err = GetBeaconState(bc)
		if err != nil {
			return megapool.ValidatorProof{}, 0, megapool.SlotProof{}, err
		}
	}
	validatorProof, slotProof, err := GetValidatorProofFromState(bc, validatorPubkey, beaconState)
	if err != nil {
		return megapool.ValidatorProof{}, 0, megapool.SlotProof{}, err
	}
	slotTimestamp, err := GetChildBlockTimestampForSlot(c, beaconState.GetSlot())
	if err != nil {
		return megapool.ValidatorProof{}, 0, megapool.SlotProof{}, fmt.Errorf("Error getting the slotTimestamp: %w", err)
	}
	return validatorProof, slotTimestamp, slotProof, nil
}

// GetValidatorProofFromState builds validator and slot proofs from an explicit beacon state.
func GetValidatorProofFromState(bc beacon.Client, validatorPubkey types.ValidatorPubkey, beaconState eth2.BeaconState) (megapool.ValidatorProof, megapool.SlotProof, error) {
	// Get the validator index on the beacon chain
	validatorIndex, err := bc.GetValidatorIndex(validatorPubkey)
	if err != nil {
		return megapool.ValidatorProof{}, megapool.SlotProof{}, err
	}

	validatorIndex64, err := strconv.ParseUint(validatorIndex, 10, 64)
	if err != nil {
		return megapool.ValidatorProof{}, megapool.SlotProof{}, err
	}
	if beaconState == nil {
		return megapool.ValidatorProof{}, megapool.SlotProof{}, fmt.Errorf("beacon state is required")
	}
	validators := beaconState.GetValidators()
	if validatorIndex64 >= uint64(len(validators)) {
		return megapool.ValidatorProof{}, megapool.SlotProof{}, fmt.Errorf("validator index not found in proof beacon state")
	}
	if !bytes.Equal(validators[validatorIndex64].Pubkey, validatorPubkey[:]) {
		return megapool.ValidatorProof{}, megapool.SlotProof{}, fmt.Errorf("validator pubkey does not match proof beacon state")
	}
	// Build the validator and slot proofs from a single state proof tree
	proofBytes, slotProofBytes, err := beaconState.ValidatorAndSlotProof(validatorIndex64)
	if err != nil {
		return megapool.ValidatorProof{}, megapool.SlotProof{}, err
	}

	// Convert [][]byte to [][32]byte
	proofWithFixedSize := ConvertToFixedSize(proofBytes)

	withdrawalCredentials := validators[validatorIndex64].WithdrawalCredentials
	// Convert the WithdrawalCredentials to the fixed size [32]byte
	var withdrawalCredentialsFixed [32]byte
	copy(withdrawalCredentialsFixed[:], withdrawalCredentials[:])

	val := megapool.ProvedValidator{
		Pubkey:                     validatorPubkey[:],
		WithdrawalCredentials:      withdrawalCredentialsFixed,
		EffectiveBalance:           validators[validatorIndex64].EffectiveBalance,
		Slashed:                    validators[validatorIndex64].Slashed,
		ActivationEligibilityEpoch: validators[validatorIndex64].ActivationEligibilityEpoch,
		ActivationEpoch:            validators[validatorIndex64].ActivationEpoch,
		ExitEpoch:                  validators[validatorIndex64].ExitEpoch,
		WithdrawableEpoch:          validators[validatorIndex64].WithdrawableEpoch,
	}
	proof := megapool.ValidatorProof{
		ValidatorIndex: big.NewInt(int64(validatorIndex64)),
		Validator:      val,
		Witnesses:      proofWithFixedSize,
	}

	slotProof := megapool.SlotProof{
		Slot:      beaconState.GetSlot(),
		Witnesses: ConvertToFixedSize(slotProofBytes),
	}

	return proof, slotProof, nil
}

// PendingDepositProofsFromState builds version-1 pending deposit proofs for the
// given indices. StateSlot matches the anchor slot
func PendingDepositProofsFromState(beaconState eth2.BeaconState, indices []uint64) ([]megapool.PendingDepositProof, megapool.SlotProof, error) {
	if beaconState == nil {
		return nil, megapool.SlotProof{}, fmt.Errorf("beacon state is required")
	}
	deposits := beaconState.GetPendingDeposits()
	proofBytes, slotProofBytes, err := beaconState.PendingDepositProofs(indices)
	if err != nil {
		return nil, megapool.SlotProof{}, err
	}
	if len(proofBytes) != len(indices) {
		return nil, megapool.SlotProof{}, fmt.Errorf("pending deposit proof count %d does not match %d indices", len(proofBytes), len(indices))
	}
	slot := beaconState.GetSlot()
	proofs := make([]megapool.PendingDepositProof, len(indices))
	for i, index := range indices {
		if index >= uint64(len(deposits)) || deposits[index] == nil {
			return nil, megapool.SlotProof{}, fmt.Errorf("pending deposit %d is not in the beacon state", index)
		}
		deposit := deposits[index]
		if len(deposit.WithdrawalCredentials) != 32 {
			return nil, megapool.SlotProof{}, fmt.Errorf("pending deposit %d has withdrawal credentials of length %d", index, len(deposit.WithdrawalCredentials))
		}
		var credentials [32]byte
		copy(credentials[:], deposit.WithdrawalCredentials)
		proofs[i] = megapool.PendingDepositProof{
			StateSlot:    slot,
			DepositIndex: index,
			Deposit: megapool.ProvedPendingDeposit{
				Pubkey:                deposit.Pubkey,
				WithdrawalCredentials: credentials,
				AmountInGwei:          deposit.Amount,
				Signature:             deposit.Signature,
				Slot:                  deposit.Slot,
			},
			Witnesses: ConvertToFixedSize(proofBytes[i]),
		}
	}
	return proofs, megapool.SlotProof{
		Slot:      slot,
		Witnesses: ConvertToFixedSize(slotProofBytes),
	}, nil
}

// PerformanceDefenseProofs bundles everything the RespondWithParticipation
// call of a megapool performance challenge needs.
type PerformanceDefenseProofs struct {
	// Offset is the epoch offset of the disproven epoch from the challenge's
	// start epoch (challengedEpoch = startEpoch + Offset)
	Offset uint64
	// ChallengeLeaf is the word of the challenge participation bitmap that
	// contains the Offset bit (LSB-first: bit Offset % 256 must be set,
	// meaning the epoch was challenged as missed)
	ChallengeLeaf *big.Int
	// ChallengeWitness is the sha256 merkle branch proving ChallengeLeaf is
	// part of the challenge bitmap root stored on-chain
	ChallengeWitness []common.Hash
	SlotTimestamp    uint64
	// Validator ties the beacon validator index to the challenged validator's
	// pubkey, anchored to the same slot as the participation proof
	Validator megapool.ValidatorProof
	// Participation carries the participation metadata
	Participation megapool.ParticipationProof
	Slot          megapool.SlotProof
}

// Number of epochs encoded per challenge participation bitmap word (a
// Solidity uint256)
const bitsPerParticipationWord = 256

// participationBitmapWitness builds the merkle branch proving that the word
// at leafIndex is part of the challenge participation bitmap tree. It mirrors
// RocketNetworkParticipation.hashTree/restoreMerkleRoot: the leaves are the
// raw uint256 bitmap words, zero-padded to the next power of two, hashed
// pairwise with sha256.
func participationBitmapWitness(participation []*big.Int, leafIndex uint64) ([]common.Hash, error) {
	leafCount := uint64(len(participation))
	if leafCount == 0 {
		return nil, fmt.Errorf("the participation bitmap is empty")
	}
	if leafIndex >= leafCount {
		return nil, fmt.Errorf("leaf index %d out of bounds of the participation bitmap (%d words)", leafIndex, leafCount)
	}

	width := uint64(1)
	for width < leafCount {
		width *= 2
	}

	level := make([][32]byte, width)
	for i, word := range participation {
		if word.Sign() < 0 || word.BitLen() > bitsPerParticipationWord {
			return nil, fmt.Errorf("participation bitmap word %d is not a uint256", i)
		}
		word.FillBytes(level[i][:])
	}

	witness := []common.Hash{}
	index := leafIndex
	for len(level) > 1 {
		witness = append(witness, common.Hash(level[index^1]))
		next := make([][32]byte, len(level)/2)
		for i := range next {
			var pair [64]byte
			copy(pair[:32], level[2*i][:])
			copy(pair[32:], level[2*i+1][:])
			next[i] = sha256.Sum256(pair[:])
		}
		level = next
		index /= 2
	}
	return witness, nil
}

// participationProofSlotRange returns the inclusive slot range of epoch E+1,
// which is where challenged epoch E's participation flags live in
// previous_epoch_participation and are final by the end of the epoch.
func participationProofSlotRange(challengedEpoch uint64, slotsPerEpoch uint64) (firstSlot uint64, lastSlot uint64) {
	firstSlot = (challengedEpoch + 1) * slotsPerEpoch
	lastSlot = (challengedEpoch+2)*slotsPerEpoch - 1
	return firstSlot, lastSlot
}

// buildRecentParticipationWitnesses assembles the witness chain for a
// participation slot still covered by the anchor state's state_roots vector:
// [participation chunk -> participation state root] ++
// [state_roots[n] -> anchor state root] ++ [anchor block header]
func buildRecentParticipationWitnesses(anchorState eth2.BeaconState, participationSlot uint64, chunkProof [][]byte) ([][]byte, error) {
	stateRootProof, err := anchorState.StateRootProof(participationSlot)
	if err != nil {
		return nil, fmt.Errorf("error building the state root proof: %w", err)
	}
	blockHeaderProof, err := anchorState.BlockHeaderProof()
	if err != nil {
		return nil, fmt.Errorf("error building the anchor block header proof: %w", err)
	}
	witnesses := make([][]byte, 0, len(chunkProof)+len(stateRootProof)+len(blockHeaderProof))
	witnesses = append(witnesses, chunkProof...)
	witnesses = append(witnesses, stateRootProof...)
	witnesses = append(witnesses, blockHeaderProof...)
	return witnesses, nil
}

// buildHistoricalParticipationWitnesses assembles the witness chain for a
// participation slot older than the anchor state's state_roots vector,
// routing through historical_summaries[n].state_summary_root: the era
// boundary state's state_roots vector proves the participation state root
// within the summary, and the anchor state proves the summary itself (the
// historical summary proof includes the anchor block header cap):
// [participation chunk -> participation state root] ++
// [state_roots[n] -> state_summary_root -> HistoricalSummary root] ++
// [historical_summaries[n] -> anchor state root -> anchor block header]
func buildHistoricalParticipationWitnesses(anchorState eth2.BeaconState, eraState eth2.BeaconState, participationSlot uint64, capellaOffset uint64, chunkProof [][]byte) ([][]byte, error) {
	summaryStateRootProof, err := eraState.HistoricalSummaryStateRootProof(int(participationSlot))
	if err != nil {
		return nil, fmt.Errorf("error building the historical summary state root proof: %w", err)
	}
	historicalSummaryProof, err := anchorState.HistoricalSummaryProof(participationSlot, capellaOffset)
	if err != nil {
		return nil, fmt.Errorf("error building the historical summary proof: %w", err)
	}
	witnesses := make([][]byte, 0, len(chunkProof)+len(summaryStateRootProof)+len(historicalSummaryProof))
	witnesses = append(witnesses, chunkProof...)
	witnesses = append(witnesses, summaryStateRootProof...)
	witnesses = append(witnesses, historicalSummaryProof...)
	return witnesses, nil
}

// verifyParticipationStateLink sanity checks that linkState's state_roots
// vector commits to the participation state's hash tree root before anything
// is submitted on chain. The link and participation states are inspected
// independently (they can be different forks across a fork boundary); the
// check is skipped for forks it can't inspect.
func verifyParticipationStateLink(linkState eth2.BeaconState, participationState eth2.BeaconState, participationSlot uint64) error {
	var stateRoots *[8192][32]byte
	switch s := linkState.(type) {
	case *fulu.BeaconState:
		stateRoots = &s.StateRoots
	case *gloas.BeaconState:
		stateRoots = &s.StateRoots
	default:
		return nil
	}
	switch participationState.(type) {
	case *fulu.BeaconState, *gloas.BeaconState:
	default:
		return nil
	}
	participationRoot, err := generic.SSZ.HashTreeRoot(participationState)
	if err != nil {
		return fmt.Errorf("error hashing the participation state: %w", err)
	}
	if stateRoots[participationSlot%generic.SlotsPerHistoricalRoot] != participationRoot {
		return fmt.Errorf("the state at slot %d does not commit to the root of the participation state at slot %d", linkState.GetSlot(), participationSlot)
	}
	return nil
}

// GetParticipationProof builds the proofs needed to respond to a performance
// challenge with a validator's timely target vote in challengedEpoch. The
// challenge is identified by its start epoch and participation bitmap
// (challengedEpoch must be marked as missed in the bitmap). The participation
// state is the post-state of the last block in epoch challengedEpoch+1:
// attestations only enter the state via blocks, so that state holds the final
// previous_epoch_participation flags for the challenged epoch. All proofs are
// anchored at a recent finalized state: the participation state's root is
// proven through the anchor's state_roots vector when it is at most 8192
// slots old, or through historical_summaries otherwise.
func GetParticipationProof(c *cli.Command, validatorIndex uint64, validatorPubkey types.ValidatorPubkey, challengedEpoch uint64, startEpoch uint64, participation []*big.Int) (PerformanceDefenseProofs, error) {
	// Locate the challenged epoch within the challenge participation bitmap
	if challengedEpoch < startEpoch {
		return PerformanceDefenseProofs{}, fmt.Errorf("challenged epoch %d is before the challenge start epoch %d", challengedEpoch, startEpoch)
	}
	offset := challengedEpoch - startEpoch
	leafIndex := offset / bitsPerParticipationWord
	if leafIndex >= uint64(len(participation)) {
		return PerformanceDefenseProofs{}, fmt.Errorf("epoch %d (offset %d) is out of bounds of the challenge participation bitmap (%d words)", challengedEpoch, offset, len(participation))
	}
	challengeLeaf := participation[leafIndex]
	if challengeLeaf.Bit(int(offset%bitsPerParticipationWord)) != 1 {
		return PerformanceDefenseProofs{}, fmt.Errorf("epoch %d (offset %d) was not challenged as missed in the participation bitmap", challengedEpoch, offset)
	}
	challengeWitness, err := participationBitmapWitness(participation, leafIndex)
	if err != nil {
		return PerformanceDefenseProofs{}, fmt.Errorf("error building the challenge bitmap witness: %w", err)
	}

	bc, err := GetBeaconClient(c)
	if err != nil {
		return PerformanceDefenseProofs{}, err
	}
	eth2Config, err := bc.GetEth2Config()
	if err != nil {
		return PerformanceDefenseProofs{}, err
	}
	if eth2Config.SlotsPerEpoch == 0 {
		return PerformanceDefenseProofs{}, fmt.Errorf("invalid beacon config: SlotsPerEpoch is 0")
	}

	// Walk back from the last slot of epoch E+1 to the most recent slot with a
	// block; its post-state holds the final participation flags for epoch E.
	firstSlot, lastSlot := participationProofSlotRange(challengedEpoch, eth2Config.SlotsPerEpoch)
	participationSlot := uint64(0)
	participationSlotFound := false
	for slot := lastSlot; slot >= firstSlot; slot-- {
		_, exists, err := bc.GetBeaconBlockHeader(strconv.FormatUint(slot, 10))
		if err != nil {
			return PerformanceDefenseProofs{}, fmt.Errorf("error getting beacon block header at slot %d: %w", slot, err)
		}
		if exists {
			participationSlot = slot
			participationSlotFound = true
			break
		}
	}
	if !participationSlotFound {
		return PerformanceDefenseProofs{}, fmt.Errorf("no block found in epoch %d to prove the participation of epoch %d", challengedEpoch+1, challengedEpoch)
	}

	stateResponse, err := bc.GetBeaconStateSSZ(participationSlot)
	if err != nil {
		return PerformanceDefenseProofs{}, fmt.Errorf("error getting beacon state at slot %d (an archive Beacon Node may be required for old epochs): %w", participationSlot, err)
	}
	participationState, err := eth2.NewBeaconState(stateResponse.Data, stateResponse.Size, stateResponse.Fork)
	if err != nil {
		return PerformanceDefenseProofs{}, fmt.Errorf("error parsing beacon state at slot %d: %w", participationSlot, err)
	}

	epochParticipation := participationState.GetPreviousEpochParticipation()
	if validatorIndex >= uint64(len(epochParticipation)) {
		return PerformanceDefenseProofs{}, fmt.Errorf("validator index %d out of bounds of the previous epoch participation list (%d entries)", validatorIndex, len(epochParticipation))
	}
	flags := epochParticipation[validatorIndex]
	if flags&(1<<performance.TimelyTargetFlagIndex) == 0 {
		return PerformanceDefenseProofs{}, fmt.Errorf("validator %d does not have the timely target flag set for epoch %d", validatorIndex, challengedEpoch)
	}

	chunk, chunkProofBytes, err := participationState.PreviousEpochParticipationChunkProof(validatorIndex)
	if err != nil {
		return PerformanceDefenseProofs{}, fmt.Errorf("error building participation proof: %w", err)
	}

	// Anchor all proofs at a recent finalized state. The contract retrieves
	// the anchor's block root via EIP-4788 and verifies the validator, slot
	// and participation proofs against it
	anchorState, err := GetBeaconState(bc)
	if err != nil {
		return PerformanceDefenseProofs{}, fmt.Errorf("error getting the anchor beacon state: %w", err)
	}
	anchorSlot := anchorState.GetSlot()
	if anchorSlot <= participationSlot {
		return PerformanceDefenseProofs{}, fmt.Errorf("the participation state at slot %d is not yet finalized (finalized slot %d), try again later", participationSlot, anchorSlot)
	}

	// Build the validator proof from the anchor state so verifyValidator and
	// verifySlot are anchored to the same slot as the participation proof
	validatorProofBytes, slotProofBytes, err := anchorState.ValidatorAndSlotProof(validatorIndex)
	if err != nil {
		return PerformanceDefenseProofs{}, fmt.Errorf("error building validator proof: %w", err)
	}
	validators := anchorState.GetValidators()
	if validatorIndex >= uint64(len(validators)) {
		return PerformanceDefenseProofs{}, fmt.Errorf("validator index %d out of bounds of the validator set (%d entries)", validatorIndex, len(validators))
	}
	validator := validators[validatorIndex]
	var withdrawalCredentialsFixed [32]byte
	copy(withdrawalCredentialsFixed[:], validator.WithdrawalCredentials)

	// Extend the participation chunk proof up to the anchor block root, via
	// the anchor's state_roots vector when the participation slot is recent
	// or via historical_summaries otherwise
	var participationWitnesses [][]byte
	if participationSlot+generic.SlotsPerHistoricalRoot >= anchorSlot {
		if err := verifyParticipationStateLink(anchorState, participationState, participationSlot); err != nil {
			return PerformanceDefenseProofs{}, err
		}
		participationWitnesses, err = buildRecentParticipationWitnesses(anchorState, participationSlot, chunkProofBytes)
		if err != nil {
			return PerformanceDefenseProofs{}, err
		}
	} else {
		// Fetch the state at the end of the 8192 slot era containing the
		// participation slot; its state_roots vector is the one summarised
		// by historical_summaries[era]
		eraBoundarySlot := (participationSlot/generic.SlotsPerHistoricalRoot + 1) * generic.SlotsPerHistoricalRoot
		eraStateResponse, err := bc.GetBeaconStateSSZ(eraBoundarySlot)
		if err != nil {
			return PerformanceDefenseProofs{}, fmt.Errorf("error getting the era boundary state at slot %d (an archive Beacon Node may be required): %w", eraBoundarySlot, err)
		}
		eraState, err := eth2.NewBeaconState(eraStateResponse.Data, eraStateResponse.Size, eraStateResponse.Fork)
		if err != nil {
			return PerformanceDefenseProofs{}, fmt.Errorf("error parsing the era boundary state at slot %d: %w", eraBoundarySlot, err)
		}
		if err := verifyParticipationStateLink(eraState, participationState, participationSlot); err != nil {
			return PerformanceDefenseProofs{}, err
		}
		capellaOffset := eth2Config.CapellaForkEpoch * eth2Config.SlotsPerEpoch / generic.SlotsPerHistoricalRoot
		participationWitnesses, err = buildHistoricalParticipationWitnesses(anchorState, eraState, participationSlot, capellaOffset, chunkProofBytes)
		if err != nil {
			return PerformanceDefenseProofs{}, err
		}
	}

	slotTimestamp, err := GetChildBlockTimestampForSlot(c, anchorSlot)
	if err != nil {
		return PerformanceDefenseProofs{}, fmt.Errorf("error getting the slot timestamp: %w", err)
	}

	return PerformanceDefenseProofs{
		Offset:           offset,
		ChallengeLeaf:    challengeLeaf,
		ChallengeWitness: challengeWitness,
		SlotTimestamp:    slotTimestamp,
		Validator: megapool.ValidatorProof{
			ValidatorIndex: new(big.Int).SetUint64(validatorIndex),
			Validator: megapool.ProvedValidator{
				Pubkey:                     validatorPubkey[:],
				WithdrawalCredentials:      withdrawalCredentialsFixed,
				EffectiveBalance:           validator.EffectiveBalance,
				Slashed:                    validator.Slashed,
				ActivationEligibilityEpoch: validator.ActivationEligibilityEpoch,
				ActivationEpoch:            validator.ActivationEpoch,
				ExitEpoch:                  validator.ExitEpoch,
				WithdrawableEpoch:          validator.WithdrawableEpoch,
			},
			Witnesses: ConvertToFixedSize(validatorProofBytes),
		},
		Participation: megapool.ParticipationProof{
			ParticipationSlot:       participationSlot,
			ValidatorIndex:          new(big.Int).SetUint64(validatorIndex),
			ParticipationFlagsChunk: chunk,
			Witnesses:               ConvertToFixedSize(participationWitnesses),
		},
		Slot: megapool.SlotProof{
			Slot:      anchorSlot,
			Witnesses: ConvertToFixedSize(slotProofBytes),
		},
	}, nil
}

func GetWithdrawableEpochProof(c *cli.Command, wallet *wallet.Wallet, eth2Config beacon.Eth2Config, megapoolAddress common.Address, validatorPubkey types.ValidatorPubkey) (api.ValidatorWithdrawableEpochProof, error) {
	bc, err := GetBeaconClient(c)
	if err != nil {
		return api.ValidatorWithdrawableEpochProof{}, err
	}

	// Get the validator index on the beacon chain
	validatorIndex, err := bc.GetValidatorIndex(validatorPubkey)
	if err != nil {
		return api.ValidatorWithdrawableEpochProof{}, err
	}

	validatorIndex64, err := strconv.ParseUint(validatorIndex, 10, 64)
	if err != nil {
		return api.ValidatorWithdrawableEpochProof{}, err
	}

	// Get the head block, requesting the previous one until we have an execution payload
	blockToRequest := "head"
	var block beacon.BeaconBlock
	const maxAttempts = 10
	for attempts := 0; attempts < maxAttempts; attempts++ {
		block, _, err = bc.GetBeaconBlock(blockToRequest)
		if err != nil {
			return api.ValidatorWithdrawableEpochProof{}, err
		}

		if block.HasExecutionPayload {
			break
		}
		if attempts == maxAttempts-1 {
			return api.ValidatorWithdrawableEpochProof{}, fmt.Errorf("failed to find a block with execution payload after %d attempts", maxAttempts)
		}
		blockToRequest = fmt.Sprintf("%d", block.Slot-1)
	}

	// Get the beacon state for that slot
	beaconStateResponse, err := bc.GetBeaconStateSSZ(block.Slot)
	if err != nil {
		return api.ValidatorWithdrawableEpochProof{}, err
	}

	beaconState, err := eth2.NewBeaconState(beaconStateResponse.Data, beaconStateResponse.Size, beaconStateResponse.Fork)
	if err != nil {
		return api.ValidatorWithdrawableEpochProof{}, err
	}

	withdrawableEpoch := beaconState.GetValidators()[validatorIndex64].WithdrawableEpoch
	if withdrawableEpoch == math.MaxUint64 {
		return api.ValidatorWithdrawableEpochProof{}, fmt.Errorf("validator %d is not withdrawable", validatorIndex64)
	}

	proofBytes, _, err := beaconState.ValidatorAndSlotProof(validatorIndex64)
	if err != nil {
		return api.ValidatorWithdrawableEpochProof{}, err
	}

	// Convert [][]byte to [][32]byte
	proofWithFixedSize := ConvertToFixedSize(proofBytes)

	proof := api.ValidatorWithdrawableEpochProof{
		Slot:              block.Slot,
		ValidatorIndex:    new(big.Int).SetUint64(validatorIndex64),
		Pubkey:            validatorPubkey[:],
		WithdrawableEpoch: withdrawableEpoch,
		Witnesses:         proofWithFixedSize,
	}

	return proof, err
}

func ConvertToFixedSize(proofBytes [][]byte) [][32]byte {
	var proofWithFixedSize [][32]byte
	for _, b := range proofBytes {
		if len(b) != 32 {
			panic("each byte slice must be exactly 32 bytes long")
		}
		var arr [32]byte
		copy(arr[:], b)
		proofWithFixedSize = append(proofWithFixedSize, arr)
	}
	return proofWithFixedSize
}

func CalculateMegapoolWithdrawalCredentials(megapoolAddress common.Address) common.Hash {
	// Convert the address to a uint160 (20 bytes) and then to a uint256 (32 bytes)
	addressBigInt := new(big.Int)
	addressBigInt.SetString(megapoolAddress.Hex()[2:], 16) // Remove the "0x" prefix and convert from hex

	// Shift 0x01 left by 248 bits
	shiftedValue := new(big.Int).Lsh(big.NewInt(0x01), 248)

	// Perform the bitwise OR operation
	result := new(big.Int).Or(shiftedValue, addressBigInt)

	// Convert the result to a 32-byte array (bytes32)
	var bytes32 [32]byte
	resultBytes := result.Bytes()
	copy(bytes32[32-len(resultBytes):], resultBytes)

	return common.BytesToHash(resultBytes)

}

// Get all node megapool details
func GetNodeMegapoolDetails(rp *rocketpool.RocketPool, bc beacon.Client, nodeAccount common.Address, opts *bind.CallOpts, useFinalizedBeaconState bool) (api.MegapoolDetails, error) {

	megapoolAddress, err := megapool.GetMegapoolExpectedAddress(rp, nodeAccount, nil)
	if err != nil {
		return api.MegapoolDetails{}, err
	}

	// Sync
	var wg errgroup.Group
	details := api.MegapoolDetails{Address: megapoolAddress}

	// Return if megapool isn't deployed
	details.Deployed, err = megapool.GetMegapoolDeployed(rp, nodeAccount, opts)
	if err != nil {
		return api.MegapoolDetails{}, err
	}
	nodeShare, err := network.GetCurrentNodeShare(rp, opts)
	if err != nil {
		return api.MegapoolDetails{}, err
	}
	details.NodeShare = nodeShare
	details.NodeExpressTicketCount, err = node.GetExpressTicketCount(rp, nodeAccount, opts)
	if err != nil {
		return api.MegapoolDetails{}, err
	}

	if !details.Deployed {
		details.NodeBond = units.Wei{}
		return details, nil
	}

	// Load the megapool contract
	mega, err := megapool.NewMegaPoolV1(rp, megapoolAddress, nil)
	if err != nil {
		return api.MegapoolDetails{}, err
	}

	details.EffectiveDelegateAddress, err = mega.GetEffectiveDelegate(opts)
	if err != nil {
		return api.MegapoolDetails{}, err
	}
	details.DelegateAddress, err = mega.GetDelegate(opts)
	if err != nil {
		return api.MegapoolDetails{}, err
	}

	// Return if delegate is expired
	details.DelegateExpired, err = mega.GetDelegateExpired(rp, opts)
	if err != nil {
		return api.MegapoolDetails{}, err
	}
	if details.DelegateExpired {
		return details, nil
	}

	details.LastDistributionTime, err = mega.GetLastDistributionTime(opts)
	if err != nil {
		return api.MegapoolDetails{}, err
	}
	// Don't calculate the revenue split if there are no staked validators
	if details.LastDistributionTime != 0 {
		wg.Go(func() error {
			var err error
			details.RevenueSplit, err = network.CalculateSplit(rp, details.LastDistributionTime, opts)
			return err
		})
	}
	wg.Go(func() error {
		var err error
		details.NodeDebt, err = mega.GetDebt(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.PendingRewards, err = mega.GetPendingRewards(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.RefundValue, err = mega.GetRefundValue(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.ValidatorCount, err = mega.GetValidatorCount(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.ActiveValidatorCount, err = mega.GetActiveValidatorCount(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.ExitingValidatorCount, err = mega.GetExitingValidatorCount(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.LockedValidatorCount, err = mega.GetLockedValidatorCount(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.PendingRewards, err = mega.GetPendingRewards(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.UseLatestDelegate, err = mega.GetUseLatestDelegate(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.DelegateExpiry, err = megapool.GetMegapoolDelegateExpiry(rp, details.DelegateAddress, opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.AssignedValue, err = mega.GetAssignedValue(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.NodeBond, err = mega.GetNodeBond(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.NodeQueuedBond, err = mega.GetNodeQueuedBond(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.UserCapital, err = mega.GetUserCapital(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.Balances, err = tokens.GetBalances(rp, megapoolAddress, opts)
		if err != nil {
			return fmt.Errorf("error getting megapool %s balances: %w", megapoolAddress.Hex(), err)
		}
		return err
	})
	wg.Go(func() error {
		var err error
		details.PendingRewardSplit, err = mega.CalculatePendingRewards(opts)
		return err
	})
	wg.Go(func() error {
		var err error
		details.ReducedBond, err = protocol.GetReducedBondRaw(rp, opts)
		return err
	})

	// Wait for data
	if err := wg.Wait(); err != nil {
		return details, err
	}

	details.BondRequirement, err = node.GetBondRequirement(rp, big.NewInt(int64(details.ActiveValidatorCount)), opts)
	if err != nil {
		return details, err
	}

	details.Validators, err = GetMegapoolValidatorDetails(rp, bc, megapoolAddress, opts, useFinalizedBeaconState)
	if err != nil {
		return details, err
	}

	return details, nil
}

func GetMegapoolQueueDetails(rp *rocketpool.RocketPool) (api.QueueDetails, error) {

	// Sync
	var wg errgroup.Group
	queueDetails := api.QueueDetails{}

	wg.Go(func() error {
		var err error
		queueDetails.ExpressQueueLength, err = storage.GetListLength(rp, crypto.Keccak256Hash([]byte("deposit.queue.express")), nil)
		return err
	})
	wg.Go(func() error {
		var err error
		queueDetails.StandardQueueLength, err = storage.GetListLength(rp, crypto.Keccak256Hash([]byte("deposit.queue.standard")), nil)
		return err
	})
	wg.Go(func() error {
		var err error
		queueDetails.QueueIndex, err = rp.RocketStorage.GetUint(nil, crypto.Keccak256Hash([]byte("megapool.queue.index")))
		return err
	})
	wg.Go(func() error {
		var err error
		queueDetails.ExpressQueueRate, err = protocol.GetExpressQueueRate(rp, nil)
		return err
	})

	// Wait for data
	if err := wg.Wait(); err != nil {
		return queueDetails, err
	}
	return queueDetails, nil

}

func CalculateRewards(rp *rocketpool.RocketPool, amount units.Wei, nodeAccount common.Address) (api.MegapoolRewardSplitResponse, error) {

	rewards := api.MegapoolRewardSplitResponse{}

	megapoolAddress, err := megapool.GetMegapoolExpectedAddress(rp, nodeAccount, nil)
	if err != nil {
		return api.MegapoolRewardSplitResponse{}, err
	}

	// Return if megapool isn't deployed
	deployed, err := megapool.GetMegapoolDeployed(rp, nodeAccount, nil)
	if err != nil {
		return api.MegapoolRewardSplitResponse{}, err
	}
	if !deployed {
		return rewards, nil
	}

	// Load the megapool contract
	mega, err := megapool.NewMegaPoolV1(rp, megapoolAddress, nil)
	if err != nil {
		return rewards, err
	}

	// Return if delegate is expired
	delegateExpired, err := mega.GetDelegateExpired(rp, nil)
	if err != nil {
		return api.MegapoolRewardSplitResponse{}, err
	}
	if delegateExpired {
		return rewards, nil
	}

	// Get the rewards split
	rewards.RewardSplit, err = mega.CalculateRewards(amount, nil)
	if err != nil {
		return rewards, err
	}

	return rewards, nil

}

func GetMegapoolValidatorDetails(rp *rocketpool.RocketPool, bc beacon.Client, megapoolAddress common.Address, opts *bind.CallOpts, useFinalizedBeaconState bool) ([]api.MegapoolValidatorDetails, error) {

	details := []api.MegapoolValidatorDetails{}

	queueDetails, err := GetMegapoolQueueDetails(rp)
	if err != nil {
		return details, fmt.Errorf("Error getting the megapool queue details: %w", err)
	}

	// Beacon view: head by default, or the finalized epoch when the caller requested the finalized state
	var currentEpoch uint64
	var statusOpts *beacon.ValidatorStatusOptions
	head, err := bc.GetBeaconHead()
	if useFinalizedBeaconState {
		if err != nil {
			return details, fmt.Errorf("Error getting the beacon head: %w", err)
		}
		currentEpoch = head.FinalizedEpoch
		statusOpts = &beacon.ValidatorStatusOptions{Epoch: &currentEpoch}
	} else if err == nil {
		currentEpoch = head.Epoch
	}

	multicallerAddress := common.HexToAddress(cfg.Smartnode.GetMulticallAddress())
	mc, err := multicall.NewMultiCaller(rp.Client, multicallerAddress)
	if err != nil {
		return details, fmt.Errorf("Error creating multicaller: %w", err)
	}
	contracts := &rpstate.NetworkContracts{Multicaller: mc}
	if opts != nil {
		contracts.ElBlockNumber = opts.BlockNumber
	}
	validatorInfos, err := rpstate.GetNodeMegapoolValidators(rp, contracts, megapoolAddress)
	if err != nil {
		return details, fmt.Errorf("Error retrieving megapool validators: %w", err)
	}

	pubkeys := make([]types.ValidatorPubkey, len(validatorInfos))
	for i, vi := range validatorInfos {
		pubkeys[i] = types.BytesToValidatorPubkey(vi.Pubkey)
	}
	beaconStatuses, err := bc.GetValidatorStatuses(pubkeys, statusOpts)
	if err != nil {
		return details, fmt.Errorf("Error retrieving validator beacon statuses: %w", err)
	}

	for i, vi := range validatorInfos {
		pubkey := pubkeys[i]
		validator := api.MegapoolValidatorDetails{
			ValidatorId:        vi.ValidatorId,
			PubKey:             pubkey,
			LastAssignmentTime: time.Unix(int64(vi.ValidatorInfo.LastAssignmentTime), 0),
			LastRequestedValue: vi.ValidatorInfo.LastRequestedValue,
			LastRequestedBond:  vi.ValidatorInfo.LastRequestedBond,
			DepositValue:       vi.ValidatorInfo.DepositValue,
			Staked:             vi.ValidatorInfo.Staked,
			Exited:             vi.ValidatorInfo.Exited,
			InQueue:            vi.ValidatorInfo.InQueue,
			InPrestake:         vi.ValidatorInfo.InPrestake,
			ExpressUsed:        vi.ValidatorInfo.ExpressUsed,
			Dissolved:          vi.ValidatorInfo.Dissolved,
			Exiting:            vi.ValidatorInfo.Exiting,
			Locked:             vi.ValidatorInfo.Locked,
			ExitBalance:        vi.ValidatorInfo.ExitBalance,
		}

		validator.BeaconStatus = beaconStatuses[pubkey]
		if validator.Staked {
			if currentEpoch > validator.BeaconStatus.ActivationEpoch {
				validator.Activated = true
				validatorIndex, err := strconv.ParseUint(validator.BeaconStatus.Index, 10, 64)
				if err != nil {
					return details, fmt.Errorf("Error parsing the validator index")
				}
				validator.ValidatorIndex = validatorIndex
				validator.WithdrawableEpoch = validator.BeaconStatus.WithdrawableEpoch
			}
		}

		// Compute the queue position
		if validator.InQueue {
			var queueKey string
			if validator.ExpressUsed {
				queueKey = "deposit.queue.express"
			} else {
				queueKey = "deposit.queue.standard"
			}
			validator.QueuePosition, err = calculatePositionInQueue(rp, queueDetails, megapoolAddress, validator.ValidatorId, queueKey, findInQueue)
			if err != nil {
				return details, fmt.Errorf("error getting queue position for validator ID %d: %w", validator.ValidatorId, err)
			}
		}

		details = append(details, validator)
	}

	return details, nil

}

func findInQueue(rp *rocketpool.RocketPool, megapoolAddress common.Address, validatorId uint32, queueKey string, indexOffset *big.Int, positionOffset *big.Int) (*big.Int, error) {
	var maxSliceLength = big.NewInt(100)

	slice, err := storage.Scan(rp, crypto.Keccak256Hash([]byte(queueKey)), indexOffset, maxSliceLength, nil)
	if err != nil {
		return nil, err
	}

	for _, entry := range slice.Entries {
		if entry.Receiver == megapoolAddress {
			if entry.ValidatorID == validatorId {
				return positionOffset, err
			}
		}
		positionOffset.Add(positionOffset, big.NewInt(1))
	}
	if slice.NextIndex.Cmp(big.NewInt(0)) == 0 {
		return nil, nil
	}
	return findInQueue(rp, megapoolAddress, validatorId, queueKey, slice.NextIndex, positionOffset)

}

type findInQueueFunc func(rp *rocketpool.RocketPool, megapoolAddress common.Address, validatorId uint32, queueKey string, start *big.Int, end *big.Int) (*big.Int, error)

func calculatePositionInQueue(rp *rocketpool.RocketPool, queueDetails api.QueueDetails, megapoolAddress common.Address,
	validatorId uint32, queueKey string, finder findInQueueFunc) (*big.Int, error) {
	position, err := finder(rp, megapoolAddress, validatorId, queueKey, big.NewInt(0), big.NewInt(0))
	if err != nil {
		return nil, fmt.Errorf("Could not find position in queue %s for validatorId %d: %w", queueKey, validatorId, err)
	}
	if position == nil {
		return nil, nil
	}

	pos := position.Uint64() + 1

	queueIndex := queueDetails.QueueIndex.Uint64()
	expressQueueLength := queueDetails.ExpressQueueLength.Uint64()
	expressQueueRate := queueDetails.ExpressQueueRate
	standardQueueLength := queueDetails.StandardQueueLength.Uint64()
	queueInterval := expressQueueRate + 1
	// How many express slots have already been consumed in the current cycle
	expressUsedInCurrentCycle := queueIndex % queueInterval

	var overallPosition uint64

	if queueKey == "deposit.queue.express" {
		var standardEntriesBefore uint64
		expressRemainingInCycle := expressQueueRate - expressUsedInCurrentCycle
		if pos > expressRemainingInCycle {
			standardEntriesBefore = (pos - expressRemainingInCycle + expressQueueRate - 1) / expressQueueRate
		}
		if standardEntriesBefore > standardQueueLength {
			standardEntriesBefore = standardQueueLength
		}
		overallPosition = pos + standardEntriesBefore

	} else {
		expressRemainingInCycle := expressQueueRate - expressUsedInCurrentCycle
		expressEntriesBefore := (pos-1)*expressQueueRate + expressRemainingInCycle
		if expressEntriesBefore > expressQueueLength {
			expressEntriesBefore = expressQueueLength
		}
		overallPosition = pos + expressEntriesBefore
	}

	return new(big.Int).SetUint64(overallPosition), err
}

func GetWithdrawalProofForSlotFromAPI(c *cli.Command, proofSlot uint64, withdrawalSlot uint64, validatorIndex uint64, network cfgtypes.Network) (megapool.FinalBalanceProof, uint64, error) {

	/*  API calls follow this format:
	    https://api.rocketpool.net/<network>/withdrawals/proofs/<proof_slot>/<withdrawal_slot>/<validator_index>

	    An example API response:

	    {"slot":2277023,"withdrawalSlot":2244697,"withdrawalNum":5,"withdrawal":{"index":33227778,"validatorIndex":1265923,"withdrawalCredentials":"0xf24c70772544b8ae60af28ddd34f13cc9c428ee7","amountInGwei":31995839800},"witnesses":["0x3410c5feb39b3f702d9b56634136cfb904a1f86c8f367e16fe2d4f969c898b0f","0xe2ba28dfa59acd70227d134be96c2e77e9ea1ccf7d27f94b7e3aff50eb344a53","0xf217264812ed46e949aaa1d8006b05409bbdb1438daa70cef95938140e412062","0x7fb96870d35763e6ab832250c9f8b1091f2383cde611d161b8564437f7910fc4","0x1000000000000000000000000000000000000000000000000000000000000000","0x0000100000000000000000000000000000000000000000000000000000000000","0x3f700c8ef3d83fe50eeb18e4f3df37ad98fe6f380f72c238c90d14c2cb18eefd","0x1085626fa4323b8bbe2acad06da450d8a9edc3cfcc0efe5b2830718a06d66a10","0x9c9bd327030be8c943838fd7083cb0d93d5f9c8408f78f3cd339e0f28e41c370","0xca7e70f57e9b781e937fa905ad6f090076d01db09959e31aa5b181a0d1c8569a","0x8ea7caad7a8238c943f26be0b020fb17ff83b12de0eb5977d763d2a11a21fc2c","0xaa3e128e91825440f40be45202d472ac6b70275a7999d5aa09e7b03a7f10e1d7","0x6dd3b9955d892d92338b19976fd07084bfe88a76c3063482b7f30ee60feb2a58","0xd7a3d1a54f5271259f8a74bad234ebbd73c9ce97727177da2d2a244a114c7852","0x0000000000000000000000000000000000000000000000000000000000000000","0xf5a5fd42d16a20302798ef6ed309979b43003d2320d9f0e8ea9831a92759fb4b","0xdd165f288f4232e65aa7873f0bd8c12cefbea56dc663a30c06d3190922b1fd24","0x4dd9e68fabfffa19a6765e8aa9a1130a4c89aa587b8fe3a94026ca1b8523f679","0x1854ce5a71bcceb3c268c12bbeefbe5668bcb3f4a7e81a4856a9f43c10049859","0xbca9d545006824d4eb061f4e0b4908edffc6a50c25fbed6133e64141b86bc8b3","0xf13045a0e245b3959fa463a60028529f1a558ddf8d971c867d6a15218dd8279a","0xcc50292a5848698d71cae30bf5e6f897c8bef60dfc3e02ad6f1942e2044d8c69","0xec92853cdf50b7de0437d100cdf905e1114edd570f787eacf99fbd597c4300c1","0x982a2bee4c6798f97538986ed8bdf4327aa3ed5559421e693ca1c5513cc6d20b","0x06feb5a3ce20048e0b918726ed5cf15c4a098d4271035b1b58e975fde1cc8381","0xcd846f1c9978a061d010eb7eec8b3bd11a85b791a27e045eaf92f0ec3d7453f7","0xc33805f67b05f7f76a3db10096d2399f19cbf68be4d83e03c44fe8bc4c7f8620","0x8f9d27bbc7ec8fc85f61ac7f3bdbdcf9e7489bc3d55014dc7cdabc79d489cfe4","0xa97d47c50569d287b611735eeeb108004c0a4b64fc35b5c9d28adaa78c42b434","0x25a68400f09df83d1f6db6e9eea1db5b834bb26eb411dddf30f970994a278c8a","0xc80d5f6f2940ee052aac33fe0078ff5b52a64112c08617c8f71313a5e5f6b3de","0x114ef5c4f4bbc789f42d3367156029782916ab844a9ba92b5eac4bc7c0a1e6ae","0x5816ed9efb563c976395c126fd210ab89b7ba9f3b6336f830d4d052833fecbde","0xf9c4052c9567a598edae2a270cf8933b4b24323e49c01e1a3071ec3c56396de8","0xc78009fdf07fc56a11f122370658a353aaa542ed63e44c4bc15ff4cd105ab33c","0xa6c0f739071376d5fae6e5713a77f43bfb900e7e926a272a1fce2c046eb1af15","0x9efde052aa15429fae05bad4d0b1d7c64da64d03d7a1854a588c2cb8430c0d30","0xd88ddfeed400a8755596b21942c1497e114c302e6118290f91e6772976041fa1","0x87eb0ddba57e35f6d286673802a4af5975e22506c7cf4c64bb6be5ee11527f2c","0x92700a3530f06301b0ea071690a88c7723d5ebde9a5505c994351821be155309","0x506d86582d252405b840018792cad2bf1259f1ef5aa5f887e13cb2f0094f51e1","0xffff0ad7e659772f9534c195c815efc4014ef1e1daed4404c06385d11192e92b","0x6cf04127db05441cd833107a52be852868890e4317e6a02ab47683aa75964220","0xb7d05f875f140027ef5118a2247bbb84ce8f2f0f1123623085daf7960c329f5f","0xdf6af5f5bbdb6be9ef8aa618e4bf8073960867171e29676f8b284dea6a08a85e","0xb58d900f5e182e3c50ef74969ea16c7726c549757cc23523c369587da7293784","0xd49a7502ffcfb0340b1d7885688500ca308161a7f96b62df9d083b71fcc8f2bb","0x8fe6b1689256c0d385f42f5bbe2027a22c1996e110ba97c171d3e5948de92beb","0x8d0d63c39ebade8509e0ae3c9c3876fb5fa112be18f905ecacfecb92057603ab","0x95eec8b2e541cad4e91de38385f2e046619f54496c2382cb6cacd5b98c26f5a4","0xf893e908917775b62bff23294dbbe3a1cd8e6cc1c35b4801887b646a6f81f17f","0xcddba7b592e3133393c16194fac7431abf2f5485ed711db282183c819e08ebaa","0x8a8d7fe3af8caa085a7639a832001457dfb9128a8061142ad0335629ff23ff9c","0xfeb3c337d7a51a6fbf00b9e34c52e1c9195c969bd4e7a0bfd51d5c5bed9c1167","0xe71f0aa83cc32edfbefa9f4d3e0174ca85182eec9f3a09f6a6c0df6377a510d7","0x1501000000000000000000000000000000000000000000000000000000000000","0xbb4a0d0000000000000000000000000000000000000000000000000000000000","0x675afa2a5607e4b52f90aa67641f4d2a87d1d37e894912832fcb7879dd43b2bd","0xe0a37ef350f23459204e32961caab1b635c7349b8c21d0b170e64c760af8ccb7","0x95bee184cc5eab4b78d31c50ee452486edfedf473864c7fac86cef1de9b56d21","0x639a4850fe20dbbb573079ef58139feb5f6e7fd4d6e5319c4bd54448402a4c4a","0x91a46d0e5f2f963abc96b45ebb1867df4044298fa87235091e392b6c02aa9584","0x6c9497c4b3fb8b1a7e499db515726638d9468baad37c8b712f57636afb20b40d","0x44ce5bfa4c2c3c9e3f04c74c3cdb56404fb6b7a83bbf386f11e7305dc9aade0d","0x664471f37724d6eff852d4a3bc3b39aa1d3b37334e6184805a5364530433f860"]}/
	*/

	url := fmt.Sprintf(apiURL, network, proofSlot, withdrawalSlot, validatorIndex)
	response, err := http.Get(url)
	if err != nil {
		return megapool.FinalBalanceProof{}, 0, err
	}
	defer func() {
		_ = response.Body.Close()
	}()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return megapool.FinalBalanceProof{}, 0, err
	}
	// unmarshal the response into the WithdrawalProofResponse type
	var withdrawalProofResponse WithdrawalProofResponse
	err = json.Unmarshal([]byte(body), &withdrawalProofResponse)
	if err != nil {
		return megapool.FinalBalanceProof{}, 0, err
	}

	if withdrawalProofResponse.Slot != proofSlot || withdrawalProofResponse.WithdrawalSlot >= proofSlot {
		return megapool.FinalBalanceProof{}, 0, fmt.Errorf("withdrawal proof API did not return a proof for the selected beacon state at slot %d", proofSlot)
	}
	if withdrawalProofResponse.Withdrawal.ValidatorIndex != validatorIndex {
		return megapool.FinalBalanceProof{}, 0, fmt.Errorf("withdrawal proof API returned a different validator index")
	}

	// Convert []common.Hash to [][32]byte
	witnesses := make([][32]byte, len(withdrawalProofResponse.Witnesses))
	for i, w := range withdrawalProofResponse.Witnesses {
		witnesses[i] = [32]byte(w)
	}

	// Convert to fixed size
	return megapool.FinalBalanceProof{
		IndexInWithdrawalsArray: uint(withdrawalProofResponse.WithdrawalNum),
		WithdrawalIndex:         withdrawalProofResponse.Withdrawal.Index,
		WithdrawalAddress:       withdrawalProofResponse.Withdrawal.WithdrawalCredentials,
		WithdrawalSlot:          withdrawalProofResponse.WithdrawalSlot,
		ValidatorIndex:          validatorIndex,
		Amount:                  big.NewInt(0).SetUint64(withdrawalProofResponse.Withdrawal.AmountInGwei),
		Witnesses:               witnesses,
	}, withdrawalProofResponse.Slot, nil
}

func getWithdrawalProofForSlot(bc beacon.Client, eth2Config beacon.Eth2Config, beaconState eth2.BeaconState, slot uint64, validatorIndex uint64) (megapool.FinalBalanceProof, error) {
	// Create a new response
	response := megapool.FinalBalanceProof{}
	response.ValidatorIndex = validatorIndex
	capellaOffset := eth2Config.HistoricalSummaryOffset()

	withdrawalSlot, block, indexInWithdrawalsArray, withdrawal, err := findWithdrawalBlockAndArrayPosition(slot, validatorIndex, bc, eth2Config, beaconState.GetSlot()-1)
	if err != nil {
		return megapool.FinalBalanceProof{}, err
	}

	response.WithdrawalSlot = withdrawalSlot
	response.Amount = big.NewInt(0).SetUint64(withdrawal.Amount)
	response.IndexInWithdrawalsArray = uint(indexInWithdrawalsArray)
	response.WithdrawalIndex = withdrawal.Index
	response.WithdrawalAddress = withdrawal.Address

	// Start by proving from the withdrawal to the block_root
	withdrawalProof, err := block.ProveWithdrawal(uint64(response.IndexInWithdrawalsArray))
	if err != nil {
		return megapool.FinalBalanceProof{}, err
	}

	pastRootProof, err := pastRootWitnesses(bc, beaconState, withdrawalSlot, false, capellaOffset)
	if err != nil {
		return megapool.FinalBalanceProof{}, err
	}
	blockHeaderProof, err := beaconState.BlockHeaderProof()
	if err != nil {
		return megapool.FinalBalanceProof{}, err
	}

	finalProof := concatProofs(withdrawalProof, pastRootProof, blockHeaderProof)
	response.Witnesses = ConvertToFixedSize(finalProof)

	return response, nil
}

// GetFinalBalanceProofs builds the 1.4.0 structured proofs for
// RocketMegapoolManager.notifyFinalBalance. Gloas withdrawals are not supported
// on 1.4.0 contracts.
func GetFinalBalanceProofs(c *cli.Command, slotHint uint64, validatorIndex uint64, validatorPubkey types.ValidatorPubkey, beaconState eth2.BeaconState) (megapool.WithdrawalProof, megapool.ValidatorProof, megapool.SlotProof, error) {
	withdrawalProof, validatorProof, slotProof, err := getPreGloasFinalBalanceProofs(c, slotHint, validatorIndex, validatorPubkey, beaconState)
	if err != nil {
		if errors.Is(err, ErrGloasBoundaryReached) {
			return megapool.WithdrawalProof{}, megapool.ValidatorProof{}, megapool.SlotProof{}, fmt.Errorf("1.4.0 contracts cannot verify Gloas final-balance proofs: %w", err)
		}
		return megapool.WithdrawalProof{}, megapool.ValidatorProof{}, megapool.SlotProof{}, err
	}
	return withdrawalProof, validatorProof, slotProof, nil
}

// GetFinalBalanceProofBundle builds the versioned proof payload for
// RocketMegapoolManager.notifyFinalBalance on 1.4.1+. The actual withdrawal
// slot determines the version: 1 below Gloas activation, 2 at or above it.
func GetFinalBalanceProofBundle(c *cli.Command, slotHint uint64, validatorIndex uint64, validatorPubkey types.ValidatorPubkey, beaconState eth2.BeaconState) (*big.Int, []byte, error) {
	withdrawalProof, validatorProof, slotProof, err := getPreGloasFinalBalanceProofs(c, slotHint, validatorIndex, validatorPubkey, beaconState)
	if err != nil {
		if errors.Is(err, ErrGloasBoundaryReached) {
			bc, bcErr := GetBeaconClient(c)
			if bcErr != nil {
				return nil, nil, bcErr
			}
			eth2Config, cfgErr := bc.GetEth2Config()
			if cfgErr != nil {
				return nil, nil, cfgErr
			}
			ec, ecErr := GetEthClient(c)
			if ecErr != nil {
				return nil, nil, ecErr
			}
			return getGloasFinalBalanceProofBundle(bc, ec, eth2Config, slotHint, validatorIndex, validatorPubkey, beaconState)
		}
		return nil, nil, err
	}

	encoded, err := megapool.EncodeFinalBalanceProofBundleV1(withdrawalProof, validatorProof, slotProof)
	if err != nil {
		return nil, nil, err
	}
	return megapool.FinalBalanceProofVersion1, encoded, nil
}

func validateFinalBalanceProofVersion(version *big.Int, withdrawalSlot uint64, eth2Config beacon.Eth2Config) error {
	slotGloas := eth2Config.GloasActivationSlot()
	switch {
	case version.Cmp(megapool.FinalBalanceProofVersion1) == 0:
		if withdrawalSlot >= slotGloas {
			return fmt.Errorf("version 1 final balance proofs require withdrawal slot %d < Gloas activation slot %d: %w", withdrawalSlot, slotGloas, ErrGloasBoundaryReached)
		}
	case version.Cmp(megapool.FinalBalanceProofVersion2) == 0:
		if withdrawalSlot < slotGloas {
			return fmt.Errorf("version 2 final balance proofs require withdrawal slot %d >= Gloas activation slot %d", withdrawalSlot, slotGloas)
		}
	default:
		return fmt.Errorf("unsupported final balance proof version %s", version)
	}
	return nil
}

func getPreGloasFinalBalanceProofs(c *cli.Command, slotHint uint64, validatorIndex uint64, validatorPubkey types.ValidatorPubkey, beaconState eth2.BeaconState) (megapool.WithdrawalProof, megapool.ValidatorProof, megapool.SlotProof, error) {
	bc, err := GetBeaconClient(c)
	if err != nil {
		return megapool.WithdrawalProof{}, megapool.ValidatorProof{}, megapool.SlotProof{}, err
	}
	eth2Config, err := bc.GetEth2Config()
	if err != nil {
		return megapool.WithdrawalProof{}, megapool.ValidatorProof{}, megapool.SlotProof{}, err
	}

	rawProof, err := getWithdrawalProofForSlot(bc, eth2Config, beaconState, slotHint, validatorIndex)
	if err != nil {
		if errors.Is(err, ErrGloasBoundaryReached) {
			return megapool.WithdrawalProof{}, megapool.ValidatorProof{}, megapool.SlotProof{}, err
		}
		cfg, cfgErr := GetConfig(c)
		if cfgErr != nil {
			return megapool.WithdrawalProof{}, megapool.ValidatorProof{}, megapool.SlotProof{}, err
		}
		fmt.Printf("An error occurred while getting the withdrawal proof: %s\n", err)
		network := cfg.Smartnode.Network.Value.(cfgtypes.Network)
		var apiErr error
		rawProof, _, apiErr = GetWithdrawalProofForSlotFromAPI(c, beaconState.GetSlot(), slotHint, validatorIndex, network)
		if apiErr != nil {
			fmt.Printf("An error occurred while getting the withdrawal proof from the Rocket Pool API: %s\n", apiErr)
			return megapool.WithdrawalProof{}, megapool.ValidatorProof{}, megapool.SlotProof{}, err
		}
	}

	// Apply the verifier's slot boundary to local and API proofs alike. Returning
	// the boundary error lets the bundle builder switch to the Gloas proof path.
	if err := validateFinalBalanceProofVersion(megapool.FinalBalanceProofVersion1, rawProof.WithdrawalSlot, eth2Config); err != nil {
		return megapool.WithdrawalProof{}, megapool.ValidatorProof{}, megapool.SlotProof{}, err
	}

	validatorProof, slotProof, err := GetValidatorProofFromState(bc, validatorPubkey, beaconState)
	if err != nil {
		return megapool.WithdrawalProof{}, megapool.ValidatorProof{}, megapool.SlotProof{}, err
	}

	return finalBalanceWithdrawalProof(rawProof, validatorIndex), validatorProof, slotProof, nil
}

func finalBalanceWithdrawalProof(proof megapool.FinalBalanceProof, validatorIndex uint64) megapool.WithdrawalProof {
	return megapool.WithdrawalProof{
		WithdrawalSlot: proof.WithdrawalSlot,
		WithdrawalNum:  uint16(proof.IndexInWithdrawalsArray),
		Withdrawal: megapool.Withdrawal{
			Index:                 proof.WithdrawalIndex,
			ValidatorIndex:        validatorIndex,
			WithdrawalCredentials: proof.WithdrawalAddress,
			AmountInGwei:          proof.Amount.Uint64(),
		},
		Witnesses: proof.Witnesses,
	}
}

func getGloasFinalBalanceProofBundle(bc beacon.Client, ec withdrawalExecutionClient, eth2Config beacon.Eth2Config, slotHint uint64, validatorIndex uint64, validatorPubkey types.ValidatorPubkey, proofState eth2.BeaconState) (*big.Int, []byte, error) {
	capellaOffset := eth2Config.HistoricalSummaryOffset()

	// A pre-Gloas hint can reach this path when the beacon scan crosses the fork.
	// Only withdrawals at or after activation are eligible for version 2.
	startSlot := max(slotHint, eth2Config.GloasActivationSlot())
	withdrawalSlot, indexInWithdrawalsArray, withdrawal, err := findGloasWithdrawalSlotAndArrayPosition(startSlot, validatorIndex, ec, eth2Config, proofState.GetSlot()-1)
	if err != nil {
		return nil, nil, err
	}
	if withdrawalSlot == 0 {
		return nil, nil, fmt.Errorf("withdrawal slot must be greater than zero")
	}
	if err := validateFinalBalanceProofVersion(megapool.FinalBalanceProofVersion2, withdrawalSlot, eth2Config); err != nil {
		return nil, nil, err
	}

	validators := proofState.GetValidators()
	if validatorIndex >= uint64(len(validators)) {
		return nil, nil, fmt.Errorf("validator index %d is outside validators length %d", validatorIndex, len(validators))
	}
	withdrawableEpoch := validators[validatorIndex].WithdrawableEpoch
	if eth2Config.SlotsPerEpoch == 0 || withdrawableEpoch > math.MaxUint64/eth2Config.SlotsPerEpoch {
		return nil, nil, fmt.Errorf("invalid withdrawable epoch or slots per epoch")
	}
	firstProofSlot := max(eth2Config.GloasActivationSlot(), withdrawableEpoch*eth2Config.SlotsPerEpoch)
	if withdrawalSlot > MAX_WITHDRAWAL_SLOT_DISTANCE {
		firstProofSlot = max(firstProofSlot, withdrawalSlot-MAX_WITHDRAWAL_SLOT_DISTANCE)
	}
	// Empty Gloas payloads can carry payload_expected_withdrawals forward.
	// The EL delivery slot can therefore be later than the beacon state that
	// first prepared the list. Prove that original state and its preceding index.
	withdrawalSlot, gloasWithdrawalState, previousState, err := freshGloasWithdrawalState(withdrawalSlot, firstProofSlot, indexInWithdrawalsArray, withdrawal, func(slot uint64) (eth2.BeaconState, error) {
		response, err := bc.GetBeaconStateSSZ(slot)
		if err != nil {
			return nil, err
		}
		return eth2.NewBeaconState(response.Data, response.Size, response.Fork)
	})
	if err != nil {
		return nil, nil, err
	}
	if uint64(len(gloasWithdrawalState.Balances)) <= validatorIndex {
		return nil, nil, fmt.Errorf("validator index %d is outside balances length %d", validatorIndex, len(gloasWithdrawalState.Balances))
	}
	if gloasWithdrawalState.Balances[validatorIndex] != 0 {
		return nil, nil, fmt.Errorf("validator %d balance is %d gwei at withdrawal slot %d; expected zero", validatorIndex, gloasWithdrawalState.Balances[validatorIndex], withdrawalSlot)
	}

	matching := 0
	for _, expected := range gloasWithdrawalState.PayloadExpectedWithdrawals {
		if expected.ValidatorIndex == validatorIndex {
			matching++
		}
	}
	if matching != 1 {
		return nil, nil, fmt.Errorf("expected exactly one payload_expected_withdrawals entry for validator %d at slot %d, found %d", validatorIndex, withdrawalSlot, matching)
	}

	withdrawalLeafProof, err := gloasWithdrawalState.ProveExpectedWithdrawal(uint64(indexInWithdrawalsArray))
	if err != nil {
		return nil, nil, err
	}

	previousSlot := withdrawalSlot - 1
	nextWithdrawalIndex, nextWithdrawalIndexLeafProof, err := proveNextWithdrawalIndex(previousState)
	if err != nil {
		return nil, nil, err
	}
	if withdrawal.Index != nextWithdrawalIndex+uint64(indexInWithdrawalsArray) {
		return nil, nil, fmt.Errorf("withdrawal index %d is stale relative to preceding next_withdrawal_index %d and withdrawal number %d", withdrawal.Index, nextWithdrawalIndex, indexInWithdrawalsArray)
	}

	if _, ok := proofState.(*gloas.BeaconState); !ok {
		return nil, nil, fmt.Errorf("expected gloas.BeaconState for the proof slot, got %T", proofState)
	}

	withdrawalPastRoot, err := pastRootWitnesses(bc, proofState, withdrawalSlot, true, capellaOffset)
	if err != nil {
		return nil, nil, err
	}
	previousPastRoot, err := pastRootWitnesses(bc, proofState, previousSlot, true, capellaOffset)
	if err != nil {
		return nil, nil, err
	}
	blockHeaderProof, err := proofState.BlockHeaderProof()
	if err != nil {
		return nil, nil, err
	}

	validatorProof, slotProof, err := GetValidatorProofFromState(bc, validatorPubkey, proofState)
	if err != nil {
		return nil, nil, err
	}

	withdrawalEpoch := withdrawalSlot / eth2Config.SlotsPerEpoch
	if withdrawalEpoch < validators[validatorIndex].WithdrawableEpoch {
		return nil, nil, fmt.Errorf("withdrawal epoch %d is earlier than validator withdrawable epoch %d", withdrawalEpoch, validators[validatorIndex].WithdrawableEpoch)
	}

	encoded, err := megapool.EncodeFinalBalanceProofBundleV2(
		megapool.WithdrawalProof{
			WithdrawalSlot: withdrawalSlot,
			WithdrawalNum:  uint16(indexInWithdrawalsArray),
			Withdrawal: megapool.Withdrawal{
				Index:                 withdrawal.Index,
				ValidatorIndex:        withdrawal.ValidatorIndex,
				WithdrawalCredentials: withdrawal.Address,
				AmountInGwei:          withdrawal.Amount,
			},
			Witnesses: ConvertToFixedSize(concatProofs(withdrawalLeafProof, withdrawalPastRoot, blockHeaderProof)),
		},
		validatorProof,
		slotProof,
		megapool.NextWithdrawalIndexProof{
			NextWithdrawalIndex: nextWithdrawalIndex,
			Witnesses:           ConvertToFixedSize(concatProofs(nextWithdrawalIndexLeafProof, previousPastRoot, blockHeaderProof)),
		},
	)
	if err != nil {
		return nil, nil, err
	}
	return megapool.FinalBalanceProofVersion2, encoded, nil
}

// freshGloasWithdrawalState requires the exact EL withdrawal at every candidate
// state. It only walks across a carried-forward list with an already-advanced
// index, and never before the first eligible full-withdrawal slot.
func freshGloasWithdrawalState(slot, firstSlot uint64, position int, withdrawal *generic.Withdrawal, load func(uint64) (eth2.BeaconState, error)) (uint64, *gloas.BeaconState, eth2.BeaconState, error) {
	if slot == 0 || slot < firstSlot || position < 0 || withdrawal.Index < uint64(position) {
		return 0, nil, nil, fmt.Errorf("invalid Gloas withdrawal slot or position")
	}
	current, err := load(slot)
	if err != nil {
		return 0, nil, nil, err
	}
	expectedIndex := withdrawal.Index - uint64(position)
	for {
		state, ok := current.(*gloas.BeaconState)
		if !ok {
			return 0, nil, nil, fmt.Errorf("version 2 final balance proofs require a Gloas withdrawal state at slot %d", slot)
		}
		if state.Slot != slot {
			return 0, nil, nil, fmt.Errorf("beacon state slot %d differs from requested slot %d", state.Slot, slot)
		}
		if err := verifyExpectedWithdrawal(state, position, withdrawal); err != nil {
			return 0, nil, nil, err
		}
		previous, err := load(slot - 1)
		if err != nil {
			return 0, nil, nil, err
		}
		if previous.GetSlot() != slot-1 {
			return 0, nil, nil, fmt.Errorf("preceding beacon state slot does not match requested slot %d", slot-1)
		}
		index, err := nextWithdrawalIndex(previous)
		if err != nil {
			return 0, nil, nil, err
		}
		if index == expectedIndex {
			return slot, state, previous, nil
		}
		if index < expectedIndex || slot <= max(firstSlot, uint64(1)) {
			return 0, nil, nil, fmt.Errorf("withdrawal index %d is inconsistent with preceding next_withdrawal_index %d and withdrawal number %d at slot %d", withdrawal.Index, index, position, slot)
		}
		slot--
		current = previous
	}
}

func nextWithdrawalIndex(state eth2.BeaconState) (uint64, error) {
	switch s := state.(type) {
	case *gloas.BeaconState:
		return s.NextWithdrawalIndex, nil
	case *fulu.BeaconState:
		return s.NextWithdrawalIndex, nil
	case *electra.BeaconState:
		return s.NextWithdrawalIndex, nil
	default:
		return 0, fmt.Errorf("unsupported beacon state type %T for next_withdrawal_index", state)
	}
}

func concatProofs(parts ...[][]byte) [][]byte {
	n := 0
	for _, part := range parts {
		n += len(part)
	}
	out := make([][]byte, 0, n)
	for _, part := range parts {
		out = append(out, part...)
	}
	return out
}

func pastRootWitnesses(bc beacon.Client, proofState eth2.BeaconState, targetSlot uint64, useStateRoot bool, capellaOffset uint64) ([][]byte, error) {
	proofSlot := proofState.GetSlot()
	if proofSlot <= targetSlot {
		return nil, fmt.Errorf("proof slot %d must be later than target slot %d", proofSlot, targetSlot)
	}
	if !generic.IsHistoricalProof(proofSlot, targetSlot) {
		if useStateRoot {
			gloasState, ok := proofState.(*gloas.BeaconState)
			if !ok {
				return nil, fmt.Errorf("state_roots past-root path requires a Gloas proof state, got %T", proofState)
			}
			return gloasState.StateRootProof(targetSlot)
		}
		return proofState.BlockRootProof(targetSlot)
	}

	eraEndSlot := generic.SlotsPerHistoricalRoot + (targetSlot/generic.SlotsPerHistoricalRoot)*generic.SlotsPerHistoricalRoot
	eraStateResponse, err := bc.GetBeaconStateSSZ(eraEndSlot)
	if err != nil {
		return nil, err
	}
	eraState, err := eth2.NewBeaconState(eraStateResponse.Data, eraStateResponse.Size, eraStateResponse.Fork)
	if err != nil {
		return nil, err
	}

	var summaryRootProof [][]byte
	if useStateRoot {
		gloasEraState, ok := eraState.(*gloas.BeaconState)
		if !ok {
			return nil, fmt.Errorf("expected gloas.BeaconState for the era-aligned state, got %T", eraState)
		}
		summaryRootProof, err = gloasEraState.HistoricalSummaryStateRootProof(int(targetSlot))
	} else {
		summaryRootProof, err = eraState.HistoricalSummaryBlockRootProof(int(targetSlot))
	}
	if err != nil {
		return nil, err
	}

	summaryProof, err := historicalSummariesElementProof(proofState, targetSlot, capellaOffset)
	if err != nil {
		return nil, err
	}
	return concatProofs(summaryRootProof, summaryProof), nil
}

func historicalSummariesElementProof(state eth2.BeaconState, slot uint64, capellaOffset uint64) ([][]byte, error) {
	switch s := state.(type) {
	case *gloas.BeaconState:
		return s.HistoricalSummariesElementProof(slot, capellaOffset)
	case *fulu.BeaconState:
		return s.HistoricalSummariesElementProof(slot, capellaOffset)
	case *electra.BeaconState:
		return s.HistoricalSummariesElementProof(slot, capellaOffset)
	default:
		return nil, fmt.Errorf("unsupported beacon state type %T", state)
	}
}

func proveNextWithdrawalIndex(state eth2.BeaconState) (uint64, [][]byte, error) {
	switch s := state.(type) {
	case *gloas.BeaconState:
		proof, err := s.ProveNextWithdrawalIndex()
		return s.NextWithdrawalIndex, proof, err
	case *fulu.BeaconState:
		proof, err := s.ProveNextWithdrawalIndex()
		return s.NextWithdrawalIndex, proof, err
	case *electra.BeaconState:
		proof, err := s.ProveNextWithdrawalIndex()
		return s.NextWithdrawalIndex, proof, err
	default:
		return 0, nil, fmt.Errorf("unsupported beacon state type %T for next_withdrawal_index", state)
	}
}

// verifyExpectedWithdrawal checks that the withdrawal found on the execution
// layer matches the entry the beacon state committed to at the same position
// in payload_expected_withdrawals.
func verifyExpectedWithdrawal(state *gloas.BeaconState, indexInWithdrawalsArray int, withdrawal *generic.Withdrawal) error {
	if indexInWithdrawalsArray >= len(state.PayloadExpectedWithdrawals) {
		return fmt.Errorf("withdrawal index %d out of bounds: state at slot %d has %d expected withdrawals", indexInWithdrawalsArray, state.Slot, len(state.PayloadExpectedWithdrawals))
	}
	expected := state.PayloadExpectedWithdrawals[indexInWithdrawalsArray]
	if expected.Index != withdrawal.Index ||
		expected.ValidatorIndex != withdrawal.ValidatorIndex ||
		expected.Address != withdrawal.Address ||
		expected.Amount != withdrawal.Amount {
		return fmt.Errorf("withdrawal %d for validator %d found on the execution layer does not match the expected withdrawal committed to the state at slot %d", withdrawal.Index, withdrawal.ValidatorIndex, state.Slot)
	}
	return nil
}

// FindGloasWithdrawalSlotAndArrayPosition locates the withdrawal for the given
// validator index by scanning execution-layer blocks, which still carry the
// withdrawals list in Gloas, and maps the execution block back to the consensus
// slot whose beacon state committed to its payload's withdrawals. Returns the
// consensus slot, the withdrawal's position in the payload's withdrawals list
// (identical to its position in the state's payload_expected_withdrawals) and
// the withdrawal itself.
func FindGloasWithdrawalSlotAndArrayPosition(slot uint64, validatorIndex uint64, ec *ExecutionClientManager, eth2Config beacon.Eth2Config) (uint64, int, *generic.Withdrawal, error) {
	return findGloasWithdrawalSlotAndArrayPosition(slot, validatorIndex, ec, eth2Config, slot+MAX_WITHDRAWAL_SLOT_DISTANCE)
}

type withdrawalExecutionClient interface {
	BlockNumber(context.Context) (uint64, error)
	HeaderByNumber(context.Context, *big.Int) (*ethtypes.Header, error)
	BlockByNumber(context.Context, *big.Int) (*ethtypes.Block, error)
}

func findGloasWithdrawalSlotAndArrayPosition(slot uint64, validatorIndex uint64, ec withdrawalExecutionClient, eth2Config beacon.Eth2Config, endSlot uint64) (uint64, int, *generic.Withdrawal, error) {
	if endSlot < slot {
		return 0, 0, nil, fmt.Errorf("withdrawal slot %d is not yet included in the proof state", slot)
	}
	ctx := context.Background()

	// Binary search the EL for the first block at or after the start slot.
	startTime := uint64(eth2Config.GetSlotTime(slot).Unix())
	endTime := uint64(eth2Config.GetSlotTime(min(endSlot, slot+MAX_WITHDRAWAL_SLOT_DISTANCE) + 1).Unix())
	blockNumber, err := findExecutionBlockByTime(ec, startTime)
	if err != nil {
		return 0, 0, nil, err
	}
	latest, err := ec.BlockNumber(ctx)
	if err != nil {
		return 0, 0, nil, err
	}

	for ; blockNumber <= latest; blockNumber++ {
		block, err := ec.BlockByNumber(ctx, new(big.Int).SetUint64(blockNumber))
		if err != nil {
			return 0, 0, nil, err
		}
		blockTime := block.Time()
		if blockTime < startTime {
			continue
		}
		if blockTime >= endTime {
			break
		}
		for i, elWithdrawal := range block.Withdrawals() {
			if elWithdrawal.Validator != validatorIndex {
				continue
			}
			withdrawal := &generic.Withdrawal{
				Index:          elWithdrawal.Index,
				ValidatorIndex: elWithdrawal.Validator,
				Address:        elWithdrawal.Address,
				Amount:         elWithdrawal.Amount,
			}
			withdrawalSlot := slotOfExecutionBlock(block, eth2Config)
			return withdrawalSlot, i, withdrawal, nil
		}
	}
	return 0, 0, nil, fmt.Errorf("no withdrawal found for validator index %d within %d slots of slot %d", validatorIndex, MAX_WITHDRAWAL_SLOT_DISTANCE, slot)
}

// WithdrawalFinder locates validator withdrawals in a fork-aware way. Searches
// starting before Gloas activation scan beacon blocks; searches starting at or
// after it scan execution-layer blocks instead (Gloas/ePBS removed the
// execution payload from beacon blocks). A pre-Gloas search that reaches the
// fork without finding its withdrawal continues on the execution layer from
// the activation slot.
type WithdrawalFinder struct {
	bc         beacon.Client
	ec         *ExecutionClientManager
	eth2Config beacon.Eth2Config
}

func NewWithdrawalFinder(bc beacon.Client, ec *ExecutionClientManager, eth2Config beacon.Eth2Config) *WithdrawalFinder {
	return &WithdrawalFinder{
		bc:         bc,
		ec:         ec,
		eth2Config: eth2Config,
	}
}

// FindWithdrawal returns the first withdrawal for the given validator index at
// or after the given slot, scanning up to MAX_WITHDRAWAL_SLOT_DISTANCE slots.
func (f *WithdrawalFinder) FindWithdrawal(slot uint64, validatorIndex uint64) (*generic.Withdrawal, error) {
	activationSlot := f.eth2Config.GloasActivationSlot()
	if slot >= activationSlot {
		_, _, withdrawal, err := FindGloasWithdrawalSlotAndArrayPosition(slot, validatorIndex, f.ec, f.eth2Config)
		return withdrawal, err
	}
	_, _, _, withdrawal, _, err := FindWithdrawalBlockAndArrayPosition(slot, validatorIndex, f.bc)
	if errors.Is(err, ErrGloasBoundaryReached) {
		// The withdrawal wasn't included before the fork; continue the search
		// on the execution layer from the activation slot
		_, _, withdrawal, err := FindGloasWithdrawalSlotAndArrayPosition(activationSlot, validatorIndex, f.ec, f.eth2Config)
		return withdrawal, err
	}
	return withdrawal, err
}

// slotOfExecutionBlock returns the consensus slot an execution block belongs to.
func slotOfExecutionBlock(block *ethtypes.Block, eth2Config beacon.Eth2Config) uint64 {
	if slotNumber := block.Header().SlotNumber; slotNumber != nil {
		return *slotNumber
	}
	return eth2Config.FirstSlotAtLeast(int64(block.Time()))
}

// findExecutionBlockByTime returns the number of the first execution block with
// a timestamp greater than or equal to the given time.
func findExecutionBlockByTime(ec withdrawalExecutionClient, timestamp uint64) (uint64, error) {
	ctx := context.Background()
	latest, err := ec.BlockNumber(ctx)
	if err != nil {
		return 0, err
	}

	low, high := uint64(0), latest
	for low < high {
		mid := (low + high) / 2
		header, err := ec.HeaderByNumber(ctx, new(big.Int).SetUint64(mid))
		if err != nil {
			return 0, err
		}
		if header.Time >= timestamp {
			high = mid
		} else {
			low = mid + 1
		}
	}
	return low, nil
}

func ConvertWithdrawalAmount(amount uint64) *big.Int {
	amountBigInt := big.NewInt(int64(amount))

	// amount is in Gwei, but we want wei
	amountBigInt.Mul(amountBigInt, big.NewInt(1e9))
	return amountBigInt
}

// ErrGloasBoundaryReached indicates a beacon-block withdrawal scan reached the
// Gloas activation slot without finding the target withdrawal
var ErrGloasBoundaryReached = errors.New("withdrawal scan reached the gloas activation slot")

func FindWithdrawalBlockAndArrayPosition(slot uint64, validatorIndex uint64, bc beacon.Client) (uint64, eth2.SignedBeaconBlock, int, *generic.Withdrawal, *beacon.BeaconBlock, error) {

	// Beacon blocks stop carrying withdrawals at Gloas activation, so the scan
	// must not continue past it
	eth2Config, err := bc.GetEth2Config()
	if err != nil {
		return 0, nil, 0, nil, nil, err
	}

	// cant use head here as we need to grab the next slot timestamp
	blockToRequest := "finalized"
	var finalizedBlock beacon.BeaconBlock
	const maxAttempts = 10
	for attempts := 0; attempts < maxAttempts; attempts++ {
		finalizedBlock, _, err = bc.GetBeaconBlock(blockToRequest)
		if err != nil {
			return 0, nil, 0, nil, nil, err
		}

		if finalizedBlock.HasExecutionPayload {
			break
		}
		if attempts == maxAttempts-1 {
			return 0, nil, 0, nil, nil, fmt.Errorf("failed to find a block with execution payload after %d attempts", maxAttempts)
		}
		blockToRequest = fmt.Sprintf("%d", finalizedBlock.Slot-1)
	}

	withdrawalSlot, block, position, withdrawal, err := findWithdrawalBlockAndArrayPosition(slot, validatorIndex, bc, eth2Config, slot+MAX_WITHDRAWAL_SLOT_DISTANCE)
	return withdrawalSlot, block, position, withdrawal, &finalizedBlock, err
}

func findWithdrawalBlockAndArrayPosition(slot uint64, validatorIndex uint64, bc beacon.Client, eth2Config beacon.Eth2Config, endSlot uint64) (uint64, eth2.SignedBeaconBlock, int, *generic.Withdrawal, error) {
	gloasActivationSlot := eth2Config.GloasActivationSlot()
	if slot >= gloasActivationSlot {
		return 0, nil, 0, nil, ErrGloasBoundaryReached
	}

	// Find the most recent withdrawal to slot.
	// Keep track of 404s- if we get 24 missing slots in a row, assume we don't have full history.
	notFounds := 0
	for candidateSlot := slot; candidateSlot <= min(endSlot, slot+MAX_WITHDRAWAL_SLOT_DISTANCE); candidateSlot++ {
		if candidateSlot >= gloasActivationSlot {
			return 0, nil, 0, nil, fmt.Errorf("no withdrawal found for validator index %d between slot %d and gloas activation at slot %d: %w", validatorIndex, slot, gloasActivationSlot, ErrGloasBoundaryReached)
		}
		// Get the block at the candidate slot.
		blockResponse, found, err := bc.GetBeaconBlockSSZ(candidateSlot)
		if err != nil {
			return 0, nil, 0, nil, err
		}
		if !found {
			notFounds++
			if notFounds >= 64 {
				return 0, nil, 0, nil, fmt.Errorf("2 epochs of missing slots detected. It is likely that the Beacon Client was checkpoint synced after the most recent withdrawal to slot %d, and does not have the history required to generate a withdrawal proof", slot)
			}
			continue
		}
		notFounds = 0

		beaconBlock, err := eth2.NewSignedBeaconBlock(blockResponse.Data, blockResponse.Size, blockResponse.Fork)
		if err != nil {
			return 0, nil, 0, nil, err
		}

		if !beaconBlock.HasExecutionPayload() {
			continue
		}

		// Check the block for a withdrawal for the given validator index.
		for i, withdrawal := range beaconBlock.Withdrawals() {
			if withdrawal.ValidatorIndex != validatorIndex {
				continue
			}

			return candidateSlot, beaconBlock, i, withdrawal, nil
		}
	}
	return 0, nil, 0, nil, fmt.Errorf("no withdrawal found for validator index %d within %d slots of slot %d", validatorIndex, MAX_WITHDRAWAL_SLOT_DISTANCE, slot)
}

func GetChildBlockTimestampForSlot(c *cli.Command, slot uint64) (uint64, error) {
	bc, err := GetBeaconClient(c)
	if err != nil {
		return 0, err
	}
	eth2Config, err := bc.GetEth2Config()
	if err != nil {
		return 0, err
	}

	// Find the timestamp of the child block starting at slot + 1, crawl up to two epochs
	for candidateSlot := slot + 1; candidateSlot <= slot+64; candidateSlot++ {
		_, found, err := bc.GetBeaconBlockSSZ(candidateSlot)
		if err != nil {
			return 0, fmt.Errorf("Error getting the beacon block for slot %d: %w", slot, err)
		}
		if !found {
			continue
		}

		slotTimestamp := uint64(eth2Config.GetSlotTime(candidateSlot).Unix())
		return slotTimestamp, nil
	}

	return 0, fmt.Errorf("Error finding a non-skipped slot for 2 epochs (64 slots) after slot: %d. It is likely that the Beacon Client was checkpoint synced after slot %d", slot, slot)
}
