// Package performance implements RPIP-73 target-vote performance verification.
//
// RPIP-73 measures attestation performance using the "target" timeliness flag
// from the Beacon State's previous_epoch_participation vector. The flag is
// defined to be set for validator v in epoch E iff some attestation by v with
// data.target.epoch == E was:
//
//  1. included in a block (which implies source-checkpoint matching), AND
//  2. voting for the correct target root, i.e. data.target.root equals the
//     canonical block root at the first slot of epoch E, AND
//  3. included before the end of the following epoch (Deneb and later).
package performance

import (
	"fmt"
	"math/big"
	"strconv"

	"github.com/ethereum/go-ethereum/common"
	"github.com/shopspring/decimal"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/settings/protocol"
	rptypes "github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/types/api"
	"github.com/rocket-pool/smartnode/shared/units"
)

// Beacon participation flag indices, see the Ethereum consensus spec
// (Altair upgrade). previous_epoch_participation packs these as bit flags
// per validator in a single byte.
const (
	TimelySourceFlagIndex = 0
	TimelyTargetFlagIndex = 1
	TimelyHeadFlagIndex   = 2
)

// defaultPerformanceThreshold is the RPIP-73 initial pDAO value (94%)
var defaultPerformanceThreshold = units.NewRatio(94, 100)

// GetPerformanceThreshold returns the pDAO performance_threshold: the minimum
// fraction of target votes a validator must get right.
func GetPerformanceThreshold(rp *rocketpool.RocketPool) (units.Ratio, error) {
	saturn2Deployed, err := state.IsSaturn2Deployed(rp, nil)
	if err != nil {
		return units.Ratio{}, fmt.Errorf("error checking if Saturn 2 is deployed: %w", err)
	}
	if !saturn2Deployed {
		return defaultPerformanceThreshold, nil
	}
	thresholdWei, err := protocol.GetPerformanceThreshold(rp, nil)
	if err != nil {
		return units.Ratio{}, fmt.Errorf("error getting performance threshold: %w", err)
	}
	return units.RatioFromBigInt(thresholdWei), nil
}

// DefaultPerformancePeriodEpochs is used by verify-performance when Saturn 2
// is not deployed and there is no on-chain performance_period to read.
const DefaultPerformancePeriodEpochs uint64 = 44032

// ChallengeParams are the pDAO settings governing performance challenges.
type ChallengeParams struct {
	ExitsEnabled      bool
	PeriodEpochs      uint64
	ProofBufferEpochs uint64
	ThresholdWei      *big.Int
}

// GetChallengeParams fetches the pDAO performance-challenge settings.
func GetChallengeParams(rp *rocketpool.RocketPool) (ChallengeParams, error) {
	saturn2Deployed, err := state.IsSaturn2Deployed(rp, nil)
	if err != nil {
		return ChallengeParams{}, fmt.Errorf("error checking if Saturn 2 is deployed: %w", err)
	}
	if !saturn2Deployed {
		return ChallengeParams{}, nil
	}
	exitsEnabled, err := protocol.GetPerformanceExitsEnabled(rp, nil)
	if err != nil {
		return ChallengeParams{}, err
	}
	periodEpochs, err := protocol.GetPerformancePeriod(rp, nil)
	if err != nil {
		return ChallengeParams{}, err
	}
	proofBufferEpochs, err := protocol.GetProofBuffer(rp, nil)
	if err != nil {
		return ChallengeParams{}, err
	}
	threshold, err := protocol.GetPerformanceThreshold(rp, nil)
	if err != nil {
		return ChallengeParams{}, err
	}
	return ChallengeParams{
		ThresholdWei:      threshold,
		ExitsEnabled:      exitsEnabled,
		PeriodEpochs:      periodEpochs,
		ProofBufferEpochs: proofBufferEpochs,
	}, nil
}

// challengeBeaconClient is the beacon client surface needed to evaluate the
// challengeability of an epoch range.
type challengeBeaconClient interface {
	GetBeaconHead() (beacon.BeaconHead, error)
}

// IsRangeChallengeable fetches the pDAO challenge settings and the beacon
// head, then reports whether a performance check over the inclusive range
// [startEpoch, endEpoch] could back an on-chain challenge. See
// IsChallengeable for the rules.
func IsRangeChallengeable(rp *rocketpool.RocketPool, bc challengeBeaconClient, startEpoch, endEpoch uint64) (bool, error) {
	params, err := GetChallengeParams(rp)
	if err != nil {
		return false, err
	}
	head, err := bc.GetBeaconHead()
	if err != nil {
		return false, fmt.Errorf("error getting beacon head: %w", err)
	}
	return IsChallengeable(params, head.Epoch, startEpoch, endEpoch), nil
}

// ExceedsChallengeThreshold reports whether the validator missed enough
// target votes for a challenge to succeed: the missed share of the checked
// period must be at least the allowed slack (100% - performance_threshold).
func ExceedsChallengeThreshold(resp *api.VerifyPerformanceResponse) bool {
	if resp.TotalEpochs == 0 {
		return false
	}
	// missed / total >= (100 - threshold%) / 100, compared exactly (no division)
	missed := decimal.NewFromUint64(resp.MissedEpochs).Mul(decimal.NewFromInt(100))
	required := decimal.NewFromInt(100).Sub(resp.PerformanceThresholdPct.Decimal).Mul(decimal.NewFromUint64(resp.TotalEpochs))
	return missed.GreaterThanOrEqual(required)
}

// IsChallengeable reports whether a performance check over the inclusive
// range [startEpoch, endEpoch] could back an on-chain challenge: performance
// exits must be enabled, the range must cover at most one performance period,
// and it must be recent enough that the proof buffer has not elapsed
// (startEpoch > currentEpoch - period - proofBuffer).
func IsChallengeable(params ChallengeParams, currentEpoch, startEpoch, endEpoch uint64) bool {
	if !params.ExitsEnabled || params.PeriodEpochs == 0 {
		return false
	}
	if endEpoch < startEpoch || endEpoch >= currentEpoch {
		return false
	}
	if endEpoch-startEpoch >= params.PeriodEpochs {
		return false
	}
	// Avoid overflow when evaluating the contract's start + period + buffer bound.
	age := new(big.Int).SetUint64(currentEpoch - startEpoch)
	window := new(big.Int).Add(new(big.Int).SetUint64(params.PeriodEpochs), new(big.Int).SetUint64(params.ProofBufferEpochs))
	return age.Cmp(window) < 0
}

// ValidateMeasurementRange requires the entire inclusion window to have closed.
// Epoch E can still acquire a timely-target vote throughout epoch E+1.
func ValidateMeasurementRange(currentEpoch, startEpoch, endEpoch uint64) error {
	if endEpoch < startEpoch {
		return fmt.Errorf("end epoch must not precede start epoch")
	}
	if currentEpoch < 2 || endEpoch > currentEpoch-2 {
		return fmt.Errorf("target-vote measurement requires a completed following epoch; latest measurable epoch is two epochs before the beacon head")
	}
	return nil
}

// ValidateChallengeBitmap mirrors the contract's fixed-period bitmap, elapsed-epoch
// padding and ceil(period * (1 - threshold)) minimum. currentEpoch is the epoch
// of the actual slot proof, not a separately fetched beacon head.
func ValidateChallengeBitmap(params ChallengeParams, currentEpoch, startEpoch uint64, words []*big.Int) error {
	if !params.ExitsEnabled || params.PeriodEpochs == 0 || startEpoch >= currentEpoch {
		return fmt.Errorf("performance exits disabled or invalid challenge start")
	}
	if !IsChallengeable(params, currentEpoch, startEpoch, startEpoch) {
		return fmt.Errorf("challenge start is outside the proof buffer")
	}
	wordCount := params.PeriodEpochs / 256
	if params.PeriodEpochs%256 != 0 {
		wordCount++
	}
	if uint64(len(words)) != wordCount {
		return fmt.Errorf("participation bitmap requires %d words", wordCount)
	}
	elapsed := currentEpoch - startEpoch
	if elapsed > params.PeriodEpochs {
		elapsed = params.PeriodEpochs
	}
	var missed uint64
	for i, word := range words {
		if word == nil || word.Sign() < 0 || word.BitLen() > 256 {
			return fmt.Errorf("participation word %d is not a uint256", i)
		}
		for bit := 0; bit < word.BitLen(); bit++ {
			if word.Bit(bit) == 0 {
				continue
			}
			if uint64(i)*256+uint64(bit) >= elapsed {
				return fmt.Errorf("participation bitmap contains future or padding bits")
			}
			missed++
		}
	}
	base := big.NewInt(1e18)
	if params.ThresholdWei == nil || params.ThresholdWei.Sign() < 0 || params.ThresholdWei.Cmp(base) > 0 {
		return fmt.Errorf("invalid performance threshold")
	}
	required := new(big.Int).Sub(base, params.ThresholdWei)
	required.Mul(required, new(big.Int).SetUint64(params.PeriodEpochs))
	required.Add(required, new(big.Int).Sub(base, big.NewInt(1)))
	required.Div(required, base)
	if new(big.Int).SetUint64(missed).Cmp(required) < 0 {
		return fmt.Errorf("challenge needs at least %s missed epochs", required)
	}
	return nil
}

// SetChallengeability pads partial measurement windows to the contract period.
func SetChallengeability(resp *api.VerifyPerformanceResponse, params ChallengeParams, currentEpoch uint64) {
	resp.Challengeable = false
	if !IsChallengeable(params, currentEpoch, resp.StartEpoch, resp.EndEpoch) || resp.InactiveEpochs > 0 {
		return
	}
	words := params.PeriodEpochs / 256
	if params.PeriodEpochs%256 != 0 {
		words++
	}
	// Settings are contract-bounded, but avoid an allocation from an invalid RPC response.
	if words > 1<<20 {
		return
	}
	bitmap := make([]*big.Int, int(words))
	for i := range bitmap {
		bitmap[i] = new(big.Int)
		if i < len(resp.Participation) {
			bitmap[i].Set(resp.Participation[i])
		}
	}
	resp.Participation = bitmap
	resp.Challengeable = ValidateChallengeBitmap(params, currentEpoch, resp.StartEpoch, bitmap) == nil
}

// farFutureEpoch is the spec's FAR_FUTURE_EPOCH sentinel (2^64-1).
const farFutureEpoch = ^uint64(0)

// maxTargetRootWalkback bounds the number of skipped slots we will walk back
// to find the canonical target block root for an epoch. In any healthy chain
// this is 0 (the boundary slot has a block) or a small handful.
const maxTargetRootWalkback = 64

// EpochPerformance is the per-epoch result of a target-vote check.
type EpochPerformance struct {
	Epoch        uint64 `json:"epoch"`
	TimelyTarget bool   `json:"timelyTarget"`
}

// PerformanceSummary aggregates the per-epoch results of a target-vote check
// over the inclusive range [StartEpoch, EndEpoch]. Epochs in which the
// validator was not assigned to any committee (i.e. not yet active or already
// exited) are counted in InactiveEpochs and excluded from PerformancePct's
// denominator.
type PerformanceSummary struct {
	ValidatorIndex  uint64       `json:"validatorIndex"`
	StartEpoch      uint64       `json:"startEpoch"`
	EndEpoch        uint64       `json:"endEpoch"`
	TotalEpochs     uint64       `json:"totalEpochs"`
	TimelyEpochs    uint64       `json:"timelyEpochs"`
	MissedEpochs    uint64       `json:"missedEpochs"`
	InactiveEpochs  uint64       `json:"inactiveEpochs"`
	PerformancePct  units.Number `json:"performancePct"`
	MissedEpochList []uint64     `json:"missedEpochList"`
	TimelyEpochList []uint64     `json:"timelyEpochList"`
}

// PerformanceBeaconClient is the minimal beacon client surface used by the
// block-based target-vote engine.
type PerformanceBeaconClient interface {
	GetEth2Config() (beacon.Eth2Config, error)
	GetHistoricalCommitteesForEpoch(epoch uint64) (beacon.Committees, error)
	GetAttestations(blockId string) ([]beacon.AttestationInfo, bool, error)
	GetBeaconBlockHeader(blockId string) (beacon.BeaconBlockHeader, bool, error)
	GetValidatorStatusByIndex(index string, opts *beacon.ValidatorStatusOptions) (beacon.ValidatorStatus, error)
}

// pubkeyBeaconClient is the beacon client surface needed to resolve validator
// pubkeys to beacon-chain indices in addition to the engine requirements.
type pubkeyBeaconClient interface {
	PerformanceBeaconClient
	GetValidatorIndex(pubkey rptypes.ValidatorPubkey) (string, error)
	GetValidatorStatuses(pubkeys []rptypes.ValidatorPubkey, opts *beacon.ValidatorStatusOptions) (map[rptypes.ValidatorPubkey]beacon.ValidatorStatus, error)
}

// VerifyPerformance is the end-to-end RPIP-73 target-vote verification flow for
// a single validator. It resolves the validator's beacon-chain index from the
// supplied pubkey, runs CheckTargetPerformance, and packages the result
// alongside the pDAO performance_threshold for pass/fail reporting.
//
// To verify several validators in one run, prefer VerifyPerformanceBatch, which
// shares per-epoch beacon data across all of them.
func VerifyPerformance(
	rp *rocketpool.RocketPool,
	bc pubkeyBeaconClient,
	pubkey rptypes.ValidatorPubkey,
	startEpoch uint64,
	endEpoch uint64,
) (*api.VerifyPerformanceResponse, error) {
	if pubkey == (rptypes.ValidatorPubkey{}) {
		return nil, fmt.Errorf("validator has no pubkey on-chain yet (not deposited?)")
	}

	cfg, err := bc.GetEth2Config()
	if err != nil {
		return nil, fmt.Errorf("error getting beacon config: %w", err)
	}

	indexStr, err := bc.GetValidatorIndex(pubkey)
	if err != nil {
		return nil, fmt.Errorf("error getting beacon-chain index for validator %s: %w", pubkey.Hex(), err)
	}
	validatorIndex, err := strconv.ParseUint(indexStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("error parsing validator index %q: %w", indexStr, err)
	}

	threshold, err := GetPerformanceThreshold(rp)
	if err != nil {
		return nil, err
	}

	summary, err := CheckTargetPerformance(bc, cfg, validatorIndex, startEpoch, endEpoch)
	if err != nil {
		return nil, err
	}

	return summaryToResponse(pubkey, summary, threshold), nil
}

// BatchValidatorResult is one validator's outcome from VerifyPerformanceBatch.
// Exactly one of Response or Err is set: Response when the check succeeded, Err
// when that single validator could not be verified (the rest of the batch is
// unaffected). The slice returned by VerifyPerformanceBatch is aligned
// positionally with the input pubkeys, so callers can map results back to their
// own identifiers (minipool address, megapool validator id, etc).
type BatchValidatorResult struct {
	Pubkey rptypes.ValidatorPubkey
	// Active reports whether the validator is currently active on the beacon
	// chain (activated and not yet exited) according to its live head status.
	// Callers that target "all" validators use this to skip validators that are
	// not actively attesting.
	Active   bool
	Response *api.VerifyPerformanceResponse
	Err      error
}

// isActiveValidatorState reports whether a beacon validator state counts as
// actively attesting (activated on the beacon chain and not yet exited).
func isActiveValidatorState(state beacon.ValidatorState) bool {
	switch state {
	case beacon.ValidatorState_ActiveOngoing,
		beacon.ValidatorState_ActiveExiting,
		beacon.ValidatorState_ActiveSlashed:
		return true
	default:
		return false
	}
}

// VerifyPerformanceBatch verifies the RPIP-73 target-vote performance of many
// validators over the same inclusive epoch range in a single pass. All
// per-epoch beacon data (target roots, committee assignments, inclusion-window
// attestations) is fetched once via a shared epochCache and reused for every
// validator, and the validators' indices and statuses are resolved in a single
// batched beacon call.
//
// The returned slice is positionally aligned with pubkeys. A fatal error
// (returned as the second value) only occurs for failures that prevent the
// whole batch from running, such as being unable to read the beacon config or
// resolve any validator statuses; per-validator problems are reported in each
// entry's Err field instead.
func VerifyPerformanceBatch(
	rp *rocketpool.RocketPool,
	bc pubkeyBeaconClient,
	pubkeys []rptypes.ValidatorPubkey,
	startEpoch uint64,
	endEpoch uint64,
) ([]BatchValidatorResult, error) {
	if endEpoch < startEpoch {
		return nil, fmt.Errorf("end epoch %d is before start epoch %d", endEpoch, startEpoch)
	}

	cfg, err := bc.GetEth2Config()
	if err != nil {
		return nil, fmt.Errorf("error getting beacon config: %w", err)
	}
	if cfg.SlotsPerEpoch == 0 {
		return nil, fmt.Errorf("invalid beacon config: SlotsPerEpoch is 0")
	}

	// Fetch the pDAO performance threshold once for the whole batch.
	threshold, err := GetPerformanceThreshold(rp)
	if err != nil {
		return nil, err
	}

	// Resolve every non-zero pubkey to its index and status in a single call.
	uniquePubkeys := make([]rptypes.ValidatorPubkey, 0, len(pubkeys))
	seen := map[rptypes.ValidatorPubkey]struct{}{}
	for _, pk := range pubkeys {
		if pk == (rptypes.ValidatorPubkey{}) {
			continue
		}
		if _, ok := seen[pk]; ok {
			continue
		}
		seen[pk] = struct{}{}
		uniquePubkeys = append(uniquePubkeys, pk)
	}

	statusByPubkey := map[rptypes.ValidatorPubkey]beacon.ValidatorStatus{}
	if len(uniquePubkeys) > 0 {
		statusByPubkey, err = bc.GetValidatorStatuses(uniquePubkeys, nil)
		if err != nil {
			return nil, fmt.Errorf("error resolving validator statuses: %w", err)
		}
	}

	// Build the set of indices to track and a pre-populated status map keyed by
	// index string so the cache never has to re-query a status.
	indexSet := map[string]struct{}{}
	statusByIndex := map[string]beacon.ValidatorStatus{}
	for _, status := range statusByPubkey {
		if !status.Exists || status.Index == "" {
			continue
		}
		indexSet[status.Index] = struct{}{}
		statusByIndex[status.Index] = status
	}

	cache := newEpochCache(bc, cfg, indexSet, statusByIndex)

	results := make([]BatchValidatorResult, len(pubkeys))
	for i, pk := range pubkeys {
		results[i].Pubkey = pk
		if pk == (rptypes.ValidatorPubkey{}) {
			results[i].Err = fmt.Errorf("validator has no pubkey on-chain yet (not deposited?)")
			continue
		}
		status, ok := statusByPubkey[pk]
		if !ok || !status.Exists || status.Index == "" {
			results[i].Err = fmt.Errorf("validator %s not found on the beacon chain yet", pk.Hex())
			continue
		}
		results[i].Active = isActiveValidatorState(status.Status)
		indexU64, err := strconv.ParseUint(status.Index, 10, 64)
		if err != nil {
			results[i].Err = fmt.Errorf("error parsing validator index %q: %w", status.Index, err)
			continue
		}
		summary, err := cache.computeSummary(status.Index, indexU64, startEpoch, endEpoch)
		if err != nil {
			results[i].Err = err
			continue
		}
		results[i].Response = summaryToResponse(pk, summary, threshold)
	}

	return results, nil
}

// CheckTargetPerformance evaluates a single validator's target-vote
// performance over the inclusive epoch range [startEpoch, endEpoch] by
// reading the canonical target root, the validator's committee assignment,
// and the attestations in the inclusion window per epoch.
func CheckTargetPerformance(
	bc PerformanceBeaconClient,
	cfg beacon.Eth2Config,
	validatorIndex uint64,
	startEpoch uint64,
	endEpoch uint64,
) (*PerformanceSummary, error) {
	if endEpoch < startEpoch {
		return nil, fmt.Errorf("end epoch %d is before start epoch %d", endEpoch, startEpoch)
	}
	if cfg.SlotsPerEpoch == 0 {
		return nil, fmt.Errorf("invalid beacon config: SlotsPerEpoch is 0")
	}

	indexStr := strconv.FormatUint(validatorIndex, 10)
	cache := newEpochCache(bc, cfg, map[string]struct{}{indexStr: {}}, nil)
	return cache.computeSummary(indexStr, validatorIndex, startEpoch, endEpoch)
}

// CheckEpochTargetVote returns true if the validator made a timely target
// vote for the given epoch. Returns (false, nil) for missed-target epochs;
// errors are reserved for I/O / parsing failures. If the validator was not
// in a committee for this epoch, the result is (true, nil) — there was no
// duty to perform, so it is not exit-eligible under RPIP-73.
//
// This is the lightweight single-epoch entry point intended for use by a
// challenge defender, who only needs to find one timely epoch within the
// challenged range.
func CheckEpochTargetVote(
	bc PerformanceBeaconClient,
	cfg beacon.Eth2Config,
	validatorIndex uint64,
	epoch uint64,
) (bool, error) {
	indexStr := strconv.FormatUint(validatorIndex, 10)
	cache := newEpochCache(bc, cfg, map[string]struct{}{indexStr: {}}, nil)
	state, err := cache.evaluateEpoch(indexStr, validatorIndex, epoch)
	if err != nil {
		return false, err
	}
	return state != epochResultMissed, nil
}

// FindFirstTimelyTargetVote scans the supplied validator indices over the
// supplied epochs and returns the first validator index (and the epoch) that
// made a valid target vote
func FindFirstTimelyTargetVote(
	bc PerformanceBeaconClient,
	cfg beacon.Eth2Config,
	validatorIndices []uint64,
	epochs []uint64,
) (validatorIndex uint64, epoch uint64, found bool, err error) {
	if cfg.SlotsPerEpoch == 0 {
		return 0, 0, false, fmt.Errorf("invalid beacon config: SlotsPerEpoch is 0")
	}

	// Build the tracked index set (keyed by index string, as the cache keys on
	// those) while de-duplicating the input.
	indexSet := make(map[string]struct{}, len(validatorIndices))
	indexStrByIndex := make(map[uint64]string, len(validatorIndices))
	uniqueIndices := make([]uint64, 0, len(validatorIndices))
	for _, idx := range validatorIndices {
		if _, seen := indexStrByIndex[idx]; seen {
			continue
		}
		s := strconv.FormatUint(idx, 10)
		indexSet[s] = struct{}{}
		indexStrByIndex[idx] = s
		uniqueIndices = append(uniqueIndices, idx)
	}

	cache := newEpochCache(bc, cfg, indexSet, nil)

	// Inspect each validator over the challenged epochs, returning as soon as
	// one of them is found to have made a timely target vote.
	for _, idx := range uniqueIndices {
		for _, ep := range epochs {
			state, err := cache.evaluateEpoch(indexStrByIndex[idx], idx, ep)
			if err != nil {
				return 0, 0, false, fmt.Errorf("error checking validator index %d in epoch %d: %w", idx, ep, err)
			}
			if state == epochResultTimely {
				return idx, ep, true, nil
			}
		}
	}

	return 0, 0, false, nil
}

// epochResult enumerates the per-epoch verdicts.
type epochResult int

const (
	epochResultMissed epochResult = iota
	epochResultTimely
	epochResultInactive
)

// attestationDuty describes the unique (slot, committee, position) tuple
// assigned to a validator for an epoch.
type attestationDuty struct {
	slot                uint64
	committeeIndex      uint64
	position            int
	committeeSizesAtDay map[uint64]int // committee_index -> validator count, for all committees at duty.slot
}

// cachedAttestations memoizes a single GetAttestations lookup, including the "missing"
// (skipped slot) case.
type cachedAttestations struct {
	attestations []beacon.AttestationInfo
	exists       bool
}

// rootResult memoizes a target-root resolution, including its error.
type rootResult struct {
	root common.Hash
	err  error
}

// epochCache fetches and memoizes the per-epoch beacon data needed for
// target-vote verification so it can be shared across many validators in a
// single run. It is not safe for concurrent use.
type epochCache struct {
	bc       PerformanceBeaconClient
	cfg      beacon.Eth2Config
	indexSet map[string]struct{}

	targetRoots  map[uint64]rootResult                 // epoch -> target root
	epochDuties  map[uint64]map[string]attestationDuty // epoch -> validator index string -> duty
	attestations map[uint64]cachedAttestations         // slot -> attestations
	statuses     map[string]beacon.ValidatorStatus     // validator index string -> status
}

// newEpochCache creates a cache that tracks the supplied validator index set.
// statuses may be nil; when provided it pre-populates validator statuses (keyed
// by index string) so the cache never has to query them again for inactive
// detection.
func newEpochCache(
	bc PerformanceBeaconClient,
	cfg beacon.Eth2Config,
	indexSet map[string]struct{},
	statuses map[string]beacon.ValidatorStatus,
) *epochCache {
	if statuses == nil {
		statuses = map[string]beacon.ValidatorStatus{}
	}
	return &epochCache{
		bc:           bc,
		cfg:          cfg,
		indexSet:     indexSet,
		targetRoots:  map[uint64]rootResult{},
		epochDuties:  map[uint64]map[string]attestationDuty{},
		attestations: map[uint64]cachedAttestations{},
		statuses:     statuses,
	}
}

// computeSummary evaluates one validator over the inclusive epoch range using
// the shared cache.
func (c *epochCache) computeSummary(indexStr string, indexU64 uint64, startEpoch, endEpoch uint64) (*PerformanceSummary, error) {
	summary := &PerformanceSummary{
		ValidatorIndex:  indexU64,
		StartEpoch:      startEpoch,
		EndEpoch:        endEpoch,
		TotalEpochs:     endEpoch - startEpoch + 1,
		MissedEpochList: []uint64{},
		TimelyEpochList: []uint64{},
	}

	for epoch := startEpoch; epoch <= endEpoch; epoch++ {
		state, err := c.evaluateEpoch(indexStr, indexU64, epoch)
		if err != nil {
			return nil, fmt.Errorf("error checking epoch %d: %w", epoch, err)
		}
		switch state {
		case epochResultTimely:
			summary.TimelyEpochs++
			summary.TimelyEpochList = append(summary.TimelyEpochList, epoch)
		case epochResultMissed:
			summary.MissedEpochs++
			summary.MissedEpochList = append(summary.MissedEpochList, epoch)
		case epochResultInactive:
			summary.InactiveEpochs++
		}
	}

	activeEpochs := summary.TimelyEpochs + summary.MissedEpochs
	if activeEpochs > 0 {
		performance := decimal.NewFromUint64(summary.TimelyEpochs).DivRound(decimal.NewFromUint64(activeEpochs), 18)
		summary.PerformancePct = units.Percent(performance)
	}

	return summary, nil
}

// evaluateEpoch performs the per-epoch evaluation for a single validator. It
// returns epochResultTimely if a matching, timely target vote was found;
// epochResultMissed if the validator had a duty but no matching attestation
// landed; epochResultInactive if the validator had no committee assignment for
// the epoch (and was not required to attest).
func (c *epochCache) evaluateEpoch(indexStr string, indexU64 uint64, epoch uint64) (epochResult, error) {
	// Find the validator's attestation duty for the epoch from the (cached)
	// committees.
	duty, found, err := c.dutyFor(epoch, indexStr)
	if err != nil {
		return epochResultMissed, err
	}
	if !found {
		status, err := c.status(indexStr)
		if err != nil {
			return epochResultMissed, fmt.Errorf("error getting validator status for index %s: %w", indexStr, err)
		}
		if !validatorHadAttestationDuty(status, epoch) {
			return epochResultInactive, nil
		}
		return epochResultMissed, fmt.Errorf(
			"validator index %s was active in epoch %d but was not found in attestation committees; ensure your beacon node provides historical committee data (archival node required)",
			indexStr, epoch,
		)
	}

	// Resolve the canonical target block root for the epoch (cached, shared).
	targetRoot, err := c.targetRoot(epoch)
	if err != nil {
		return epochResultMissed, err
	}

	// Scan the inclusion window for a matching attestation. The inclusion
	// window for the target flag extends through the following epoch under
	// Deneb/EIP-7045. Return as soon as we find a match.
	inclusionEndExclusive := (epoch + 2) * c.cfg.SlotsPerEpoch
	for slot := duty.slot + 1; slot < inclusionEndExclusive; slot++ {
		attestations, exists, err := c.attestationsForSlot(slot)
		if err != nil {
			return epochResultMissed, fmt.Errorf("error getting attestations at slot %d: %w", slot, err)
		}
		if !exists {
			continue
		}
		if matchesDuty(attestations, duty, epoch, targetRoot) {
			return epochResultTimely, nil
		}
	}

	return epochResultMissed, nil
}

// targetRoot returns the canonical block root for epoch E, memoized per epoch.
func (c *epochCache) targetRoot(epoch uint64) (common.Hash, error) {
	if r, ok := c.targetRoots[epoch]; ok {
		return r.root, r.err
	}
	root, err := resolveTargetRoot(c.bc, c.cfg, epoch)
	c.targetRoots[epoch] = rootResult{root: root, err: err}
	return root, err
}

// attestationsForSlot fetches only attestations, avoiding execution payloads.
// Results are shared across validators, including slots without a block.
func (c *epochCache) attestationsForSlot(slot uint64) ([]beacon.AttestationInfo, bool, error) {
	if cached, ok := c.attestations[slot]; ok {
		return cached.attestations, cached.exists, nil
	}
	attestations, exists, err := c.bc.GetAttestations(strconv.FormatUint(slot, 10))
	if err != nil {
		return nil, false, err
	}
	c.attestations[slot] = cachedAttestations{attestations: attestations, exists: exists}
	return attestations, exists, nil
}

// status returns the validator status for the given index string, memoized and
// using any pre-populated statuses first.
func (c *epochCache) status(indexStr string) (beacon.ValidatorStatus, error) {
	if status, ok := c.statuses[indexStr]; ok {
		return status, nil
	}
	status, err := c.bc.GetValidatorStatusByIndex(indexStr, nil)
	if err != nil {
		return beacon.ValidatorStatus{}, err
	}
	c.statuses[indexStr] = status
	return status, nil
}

// dutyFor returns the requested validator's attestation duty for the epoch,
// building (and caching) the duty map for all tracked indices on first access.
func (c *epochCache) dutyFor(epoch uint64, indexStr string) (attestationDuty, bool, error) {
	if err := c.ensureEpochDuties(epoch); err != nil {
		return attestationDuty{}, false, err
	}
	duty, found := c.epochDuties[epoch][indexStr]
	return duty, found, nil
}

// ensureEpochDuties fetches the committees for the epoch once and, in a single
// pass, records the attestation duties of every tracked validator index along
// with the committee sizes needed to compute aggregation-bits offsets.
func (c *epochCache) ensureEpochDuties(epoch uint64) error {
	if _, ok := c.epochDuties[epoch]; ok {
		return nil
	}

	committees, err := c.bc.GetHistoricalCommitteesForEpoch(epoch)
	if err != nil {
		return fmt.Errorf("error getting committees for epoch %d: %w", epoch, err)
	}
	defer committees.Release()

	duties := map[string]attestationDuty{}
	// slot -> committee_index -> validator count, for every committee in the
	// epoch. Needed because post-Electra aggregation_bits pack multiple
	// committees per slot, so the offset of a validator depends on the sizes of
	// the lower-indexed committees at its slot.
	slotSizes := map[uint64]map[uint64]int{}

	for i := 0; i < committees.Count(); i++ {
		slot := committees.Slot(i)
		committeeIndex := committees.Index(i)
		validators := committees.Validators(i)

		if slotSizes[slot] == nil {
			slotSizes[slot] = map[uint64]int{}
		}
		slotSizes[slot][committeeIndex] = len(validators)

		// Only bother matching when there are still tracked validators left to
		// find that could be in this committee.
		for pos, vIdx := range validators {
			if _, tracked := c.indexSet[vIdx]; !tracked {
				continue
			}
			if _, already := duties[vIdx]; already {
				continue
			}
			duties[vIdx] = attestationDuty{
				slot:           slot,
				committeeIndex: committeeIndex,
				position:       pos,
			}
		}
	}

	// Attach the committee-size map for each duty's slot.
	for vIdx, duty := range duties {
		duty.committeeSizesAtDay = slotSizes[duty.slot]
		duties[vIdx] = duty
	}

	c.epochDuties[epoch] = duties
	return nil
}

// resolveTargetRoot returns the canonical block root for epoch E, i.e.
// get_block_root(state, E) = canonical block root at slot E*SlotsPerEpoch
// (walking back if the boundary slot was skipped).
func resolveTargetRoot(bc PerformanceBeaconClient, cfg beacon.Eth2Config, epoch uint64) (common.Hash, error) {
	boundarySlot := epoch * cfg.SlotsPerEpoch
	for attempt := uint64(0); attempt < maxTargetRootWalkback; attempt++ {
		if attempt > boundarySlot {
			break
		}
		slot := boundarySlot - attempt
		header, exists, err := bc.GetBeaconBlockHeader(strconv.FormatUint(slot, 10))
		if err != nil {
			return common.Hash{}, fmt.Errorf("error getting beacon block header at slot %d: %w", slot, err)
		}
		if exists {
			return header.Root, nil
		}
	}
	return common.Hash{}, fmt.Errorf("could not find a non-skipped slot within %d slots of epoch %d boundary to resolve target root", maxTargetRootWalkback, epoch)
}

// matchesDuty returns true if any attestation in atts is a timely-target
// match for the given duty. The caller has already constrained inclusion
// delay by the slot range it iterated over.
func matchesDuty(atts []beacon.AttestationInfo, duty attestationDuty, epoch uint64, targetRoot common.Hash) bool {
	for _, att := range atts {
		if att.SlotIndex != duty.slot {
			continue
		}
		if att.TargetEpoch != epoch {
			continue
		}
		if att.TargetRoot != targetRoot {
			continue
		}
		// The attestation must cover the duty committee. Pre-Electra
		// attestations cover exactly one committee; post-Electra ones may
		// cover several. Either way, CommitteeIndices() returns the set.
		committeeIdxInt := int(duty.committeeIndex)
		hasCommittee := false
		for _, ci := range att.CommitteeIndices() {
			if ci == committeeIdxInt {
				hasCommittee = true
				break
			}
		}
		if !hasCommittee {
			continue
		}
		if att.ValidatorAttested(committeeIdxInt, duty.position, duty.committeeSizesAtDay) {
			return true
		}
	}
	return false
}

// validatorHadAttestationDuty reports whether the validator was required to
// perform an attestation duty in the given epoch based on its activation and
// exit epochs.
func validatorHadAttestationDuty(status beacon.ValidatorStatus, epoch uint64) bool {
	if !status.Exists {
		return false
	}
	if status.ActivationEpoch == farFutureEpoch || status.ActivationEpoch > epoch {
		return false
	}
	if status.ExitEpoch != farFutureEpoch && status.ExitEpoch <= epoch {
		return false
	}
	return true
}

// bitsPerParticipationWord matches the Solidity uint256 word width
const bitsPerParticipationWord = 256

// EncodeParticipationBitset encodes the missed epochs of the inclusive range
// [startEpoch, endEpoch] as the uint256[] bitset expected by the
// challengeMegapool participation calldata: the words form a single bit
// stream starting at startEpoch, LSB-first within each word, with a 1 bit
// marking a not-timely target attestation.
func EncodeParticipationBitset(startEpoch, endEpoch uint64, missedEpochs []uint64) []*big.Int {
	if endEpoch < startEpoch {
		return []*big.Int{}
	}
	totalEpochs := endEpoch - startEpoch + 1
	wordCount := (totalEpochs + bitsPerParticipationWord - 1) / bitsPerParticipationWord
	words := make([]*big.Int, wordCount)
	for i := range words {
		words[i] = new(big.Int)
	}
	for _, epoch := range missedEpochs {
		if epoch < startEpoch || epoch > endEpoch {
			continue
		}
		offset := epoch - startEpoch
		word := words[offset/bitsPerParticipationWord]
		word.SetBit(word, int(offset%bitsPerParticipationWord), 1)
	}
	return words
}

// meetsThreshold reports whether timely/active >= threshold, compared exactly
// (no division). With no active epochs, performance counts as zero.
func meetsThreshold(timely uint64, active uint64, threshold units.Ratio) bool {
	if active == 0 {
		return !threshold.IsPositive()
	}
	return decimal.NewFromUint64(timely).GreaterThanOrEqual(threshold.Decimal.Mul(decimal.NewFromUint64(active)))
}

// summaryToResponse packages a PerformanceSummary into the API response,
// attaching the pDAO performance_threshold and pass/fail verdict.
func summaryToResponse(pubkey rptypes.ValidatorPubkey, summary *PerformanceSummary, threshold units.Ratio) *api.VerifyPerformanceResponse {
	return &api.VerifyPerformanceResponse{
		ValidatorPubkey:         pubkey,
		ValidatorIndex:          summary.ValidatorIndex,
		StartEpoch:              summary.StartEpoch,
		EndEpoch:                summary.EndEpoch,
		TotalEpochs:             summary.TotalEpochs,
		TimelyEpochs:            summary.TimelyEpochs,
		MissedEpochs:            summary.MissedEpochs,
		InactiveEpochs:          summary.InactiveEpochs,
		PerformancePct:          summary.PerformancePct,
		PerformanceThresholdPct: units.Percent(threshold.Decimal),
		PassesThreshold:         meetsThreshold(summary.TimelyEpochs, summary.TimelyEpochs+summary.MissedEpochs, threshold),
		MissedEpochList:         summary.MissedEpochList,
		TimelyEpochList:         summary.TimelyEpochList,
		Participation:           EncodeParticipationBitset(summary.StartEpoch, summary.EndEpoch, summary.MissedEpochList),
	}
}
