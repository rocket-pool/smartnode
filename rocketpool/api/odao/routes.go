package odao

import (
	"fmt"
	"math/big"
	"net/http"
	"strconv"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"
	"github.com/rocket-pool/smartnode/shared/units"
)

// RegisterRoutes registers the odao module's HTTP routes onto router.
func RegisterRoutes(router *snroute.Router) {
	snroute.Read("/api/odao/status", statusHandler).RegisterTo(router)
	snroute.Read("/api/odao/members", membersHandler).RegisterTo(router)
	snroute.Read("/api/odao/proposals", proposalsHandler).RegisterTo(router)
	snroute.Read("/api/odao/proposal-details", proposalDetailsHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-propose-invite", canProposeInviteHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-invite", proposeInviteHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-propose-leave", canProposeLeaveHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-leave", proposeLeaveHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-propose-kick", canProposeKickHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-kick", proposeKickHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-cancel-proposal", canCancelProposalHandler).RegisterTo(router)
	snroute.Write("/api/odao/cancel-proposal", cancelProposalHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-vote-proposal", canVoteProposalHandler).RegisterTo(router)
	snroute.Write("/api/odao/vote-proposal", voteProposalHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-execute-proposal", canExecuteProposalHandler).RegisterTo(router)
	snroute.Write("/api/odao/execute-proposal", executeProposalHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-join", canJoinHandler).RegisterTo(router)
	snroute.Write("/api/odao/join-approve-rpl", joinApproveRplHandler).RegisterTo(router)
	snroute.Write("/api/odao/join", joinHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-leave", canLeaveHandler).RegisterTo(router)
	snroute.Write("/api/odao/leave", leaveHandler).RegisterTo(router)
	snroute.Read("/api/odao/get-member-settings", getMemberSettingsHandler).RegisterTo(router)
	snroute.Read("/api/odao/get-proposal-settings", getProposalSettingsHandler).RegisterTo(router)
	snroute.Read("/api/odao/get-minipool-settings", getMinipoolSettingsHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-penalise-megapool", canPenaliseMegapoolHandler).RegisterTo(router)
	snroute.Write("/api/odao/penalise-megapool", penaliseMegapoolHandler).RegisterTo(router)

	// propose-settings endpoints
	snroute.Read("/api/odao/can-propose-members-quorum", canProposeMembersQuorumHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-members-quorum", proposeMembersQuorumHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-propose-members-rplbond", canProposeMembersRplbondHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-members-rplbond", proposeMembersRplbondHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-propose-proposal-cooldown", canProposeProposalCooldownHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-proposal-cooldown", proposeProposalCooldownHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-propose-proposal-vote-timespan", canProposeProposalVoteTimespanHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-proposal-vote-timespan", proposeProposalVoteTimespanHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-propose-proposal-vote-delay-timespan", canProposeProposalVoteDelayTimespanHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-proposal-vote-delay-timespan", proposeProposalVoteDelayTimespanHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-propose-proposal-execute-timespan", canProposeProposalExecuteTimespanHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-proposal-execute-timespan", proposeProposalExecuteTimespanHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-propose-proposal-action-timespan", canProposeProposalActionTimespanHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-proposal-action-timespan", proposeProposalActionTimespanHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-propose-scrub-period", canProposeScrubPeriodHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-scrub-period", proposeScrubPeriodHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-propose-promotion-scrub-period", canProposePromotionScrubPeriodHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-promotion-scrub-period", proposePromotionScrubPeriodHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-propose-scrub-penalty-enabled", canProposeScrubPenaltyEnabledHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-scrub-penalty-enabled", proposeScrubPenaltyEnabledHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-propose-bond-reduction-window-start", canProposeBondReductionWindowStartHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-bond-reduction-window-start", proposeBondReductionWindowStartHandler).RegisterTo(router)
	snroute.Read("/api/odao/can-propose-bond-reduction-window-length", canProposeBondReductionWindowLengthHandler).RegisterTo(router)
	snroute.Write("/api/odao/propose-bond-reduction-window-length", proposeBondReductionWindowLengthHandler).RegisterTo(router)
}

func parseUint64(r *http.Request, name string) (uint64, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		raw = r.FormValue(name)
	}
	val, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %s", name, raw)
	}
	return val, nil
}

func parseEth(r *http.Request, name string) (units.Eth, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		raw = r.FormValue(name)
	}
	// Reject rather than round values with more than 18 decimal places
	val, err := units.ParseEth(raw)
	if err != nil {
		return units.Eth{}, fmt.Errorf("invalid %s '%s': %w", name, raw, err)
	}
	return val, nil
}

func parseWei(r *http.Request, name string) (units.Wei, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		raw = r.FormValue(name)
	}
	// Reject rather than round fractional wei
	val, err := units.ParseWei(raw)
	if err != nil {
		return units.Wei{}, fmt.Errorf("invalid %s '%s': %w", name, raw, err)
	}
	if val.IsNegative() {
		return units.Wei{}, fmt.Errorf("invalid %s '%s': must not be negative", name, raw)
	}
	return val, nil
}

// parseAddress reads a required, nonzero hex address. HexToAddress alone never fails: it maps a malformed value
// to the zero address and left-pads a truncated one into an address nobody holds.
func parseAddress(r *http.Request, name string) (common.Address, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		raw = r.FormValue(name)
	}
	if raw == "" {
		return common.Address{}, fmt.Errorf("missing required parameter: %s", name)
	}
	if !common.IsHexAddress(raw) || common.HexToAddress(raw) == (common.Address{}) {
		return common.Address{}, fmt.Errorf("invalid %s '%s': a nonzero address is required", name, raw)
	}
	return common.HexToAddress(raw), nil
}

func parseInviteParams(r *http.Request) (common.Address, string, string, error) {
	addr, err := parseAddress(r, "address")
	if err != nil {
		return common.Address{}, "", "", err
	}
	memberId := r.URL.Query().Get("memberId")
	if memberId == "" {
		memberId = r.FormValue("memberId")
	}
	memberUrl := r.URL.Query().Get("memberUrl")
	if memberUrl == "" {
		memberUrl = r.FormValue("memberUrl")
	}
	return addr, memberId, memberUrl, nil
}

func parseKickParams(r *http.Request) (common.Address, units.Wei, error) {
	addr, err := parseAddress(r, "address")
	if err != nil {
		return common.Address{}, units.Wei{}, err
	}
	fine, err := parseWei(r, "fineAmountWei")
	if err != nil {
		return common.Address{}, units.Wei{}, err
	}
	return addr, fine, nil
}

func parsePenaliseParams(r *http.Request) (common.Address, *big.Int, units.Wei, error) {
	addr, err := parseAddress(r, "megapoolAddress")
	if err != nil {
		return common.Address{}, nil, units.Wei{}, err
	}
	blockStr := r.URL.Query().Get("block")
	if blockStr == "" {
		blockStr = r.FormValue("block")
	}
	block, ok := new(big.Int).SetString(blockStr, 10)
	if !ok {
		return common.Address{}, nil, units.Wei{}, fmt.Errorf("invalid block: %s", blockStr)
	}
	amount, err := parseWei(r, "amountWei")
	if err != nil {
		return common.Address{}, nil, units.Wei{}, err
	}
	return addr, block, amount, nil
}
