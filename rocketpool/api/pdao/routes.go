package pdao

import (
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"

	bindtypes "github.com/rocket-pool/smartnode/bindings/types"
	cliutils "github.com/rocket-pool/smartnode/rocketpool-cli/cli"
	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"
	"github.com/rocket-pool/smartnode/shared/types/api"
	"github.com/rocket-pool/smartnode/shared/units"
)

// RegisterRoutes registers the pdao module's HTTP routes onto router.
func RegisterRoutes(router *snroute.Router) {
	snroute.Read("/api/pdao/status", statusHandler).RegisterTo(router)
	snroute.Read("/api/pdao/proposals", proposalsHandler).RegisterTo(router)
	snroute.Read("/api/pdao/proposal-details", proposalDetailsHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-vote-proposal", canVoteProposalHandler).RegisterTo(router)
	snroute.Write("/api/pdao/vote-proposal", voteProposalHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-override-vote", canOverrideVoteHandler).RegisterTo(router)
	snroute.Write("/api/pdao/override-vote", overrideVoteHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-execute-proposal", canExecuteProposalHandler).RegisterTo(router)
	snroute.Write("/api/pdao/execute-proposal", executeProposalHandler).RegisterTo(router)
	snroute.Read("/api/pdao/get-settings", getSettingsHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-propose-setting", canProposeSettingHandler).RegisterTo(router)
	snroute.Write("/api/pdao/propose-setting", proposeSettingHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-propose-setting-multi", canProposeSettingMultiHandler).RegisterTo(router)
	snroute.Write("/api/pdao/propose-setting-multi", proposeSettingMultiHandler).RegisterTo(router)
	snroute.Read("/api/pdao/get-rewards-percentages", getRewardsPercentagesHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-propose-rewards-percentages", canProposeRewardsPercentagesHandler).RegisterTo(router)
	snroute.Write("/api/pdao/propose-rewards-percentages", proposeRewardsPercentagesHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-propose-one-time-spend", canProposeOneTimeSpendHandler).RegisterTo(router)
	snroute.Write("/api/pdao/propose-one-time-spend", proposeOneTimeSpendHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-propose-recurring-spend", canProposeRecurringSpendHandler).RegisterTo(router)
	snroute.Write("/api/pdao/propose-recurring-spend", proposeRecurringSpendHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-propose-recurring-spend-update", canProposeRecurringSpendUpdateHandler).RegisterTo(router)
	snroute.Write("/api/pdao/propose-recurring-spend-update", proposeRecurringSpendUpdateHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-propose-invite-to-security-council", canProposeInviteToSecurityCouncilHandler).RegisterTo(router)
	snroute.Write("/api/pdao/propose-invite-to-security-council", proposeInviteToSecurityCouncilHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-propose-kick-from-security-council", canProposeKickFromSecurityCouncilHandler).RegisterTo(router)
	snroute.Write("/api/pdao/propose-kick-from-security-council", proposeKickFromSecurityCouncilHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-propose-kick-multi-from-security-council", canProposeKickMultiFromSecurityCouncilHandler).RegisterTo(router)
	snroute.Write("/api/pdao/propose-kick-multi-from-security-council", proposeKickMultiFromSecurityCouncilHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-propose-replace-member-of-security-council", canProposeReplaceMemberOfSecurityCouncilHandler).RegisterTo(router)
	snroute.Write("/api/pdao/propose-replace-member-of-security-council", proposeReplaceMemberOfSecurityCouncilHandler).RegisterTo(router)
	snroute.Read("/api/pdao/get-claimable-bonds", getClaimableBondsHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-claim-bonds", canClaimBondsHandler).RegisterTo(router)
	snroute.Write("/api/pdao/claim-bonds", claimBondsHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-defeat-proposal", canDefeatProposalHandler).RegisterTo(router)
	snroute.Write("/api/pdao/defeat-proposal", defeatProposalHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-finalize-proposal", canFinalizeProposalHandler).RegisterTo(router)
	snroute.Write("/api/pdao/finalize-proposal", finalizeProposalHandler).RegisterTo(router)
	snroute.Read("/api/pdao/estimate-set-voting-delegate-gas", estimateSetVotingDelegateGasHandler).RegisterTo(router)
	snroute.Write("/api/pdao/set-voting-delegate", setVotingDelegateHandler).RegisterTo(router)
	snroute.Read("/api/pdao/get-current-voting-delegate", getCurrentVotingDelegateHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-set-signalling-address", canSetSignallingAddressHandler).RegisterTo(router)
	snroute.Write("/api/pdao/set-signalling-address", setSignallingAddressHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-clear-signalling-address", canClearSignallingAddressHandler).RegisterTo(router)
	snroute.Write("/api/pdao/clear-signalling-address", clearSignallingAddressHandler).RegisterTo(router)
	snroute.Read("/api/pdao/can-propose-allow-listed-controllers", canProposeAllowListedControllersHandler).RegisterTo(router)
	snroute.Write("/api/pdao/propose-allow-listed-controllers", proposeAllowListedControllersHandler).RegisterTo(router)
}

func paramVal(r *http.Request, name string) string {
	v := r.URL.Query().Get(name)
	if v == "" {
		v = r.FormValue(name)
	}
	return v
}

func parseUint64Param(r *http.Request, name string) (uint64, error) {
	raw := paramVal(r, name)
	val, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %s", name, raw)
	}
	return val, nil
}

func parseUint32Param(r *http.Request, name string) (uint32, error) {
	raw := paramVal(r, name)
	val, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %s", name, raw)
	}
	return uint32(val), nil
}

func parseProposalVoteParams(r *http.Request) (uint64, bindtypes.VoteDirection, error) {
	id, err := parseUint64Param(r, "id")
	if err != nil {
		return 0, 0, err
	}
	dirStr := paramVal(r, "voteDirection")
	dir, err := cliutils.ValidateVoteDirection("voteDirection", dirStr)
	if err != nil {
		return 0, 0, err
	}
	return id, dir, nil
}

func parseRewardPercentages(r *http.Request) (units.Wei, units.Wei, units.Wei, error) {
	nodeStr := paramVal(r, "node")
	odaoStr := paramVal(r, "odao")
	pdaoStr := paramVal(r, "pdao")

	node, err := parseNonNegativeWei(nodeStr)
	if err != nil {
		return units.Wei{}, units.Wei{}, units.Wei{}, fmt.Errorf("invalid node percentage '%s': %w", nodeStr, err)
	}
	odao, err := parseNonNegativeWei(odaoStr)
	if err != nil {
		return units.Wei{}, units.Wei{}, units.Wei{}, fmt.Errorf("invalid odao percentage '%s': %w", odaoStr, err)
	}
	pdao, err := parseNonNegativeWei(pdaoStr)
	if err != nil {
		return units.Wei{}, units.Wei{}, units.Wei{}, fmt.Errorf("invalid pdao percentage '%s': %w", pdaoStr, err)
	}
	return node, odao, pdao, nil
}

// Parse a whole, non-negative number of wei; fractional values are rejected rather than rounded
func parseNonNegativeWei(raw string) (units.Wei, error) {
	val, err := units.ParseWei(raw)
	if err != nil {
		return units.Wei{}, err
	}
	if val.IsNegative() {
		return units.Wei{}, fmt.Errorf("must not be negative")
	}
	return val, nil
}

func parseOneTimeSpendParams(r *http.Request) (string, common.Address, *big.Int, string, error) {
	invoiceID := paramVal(r, "invoiceId")
	recipient, err := parseAddressParam(r, "recipient")
	if err != nil {
		return "", common.Address{}, nil, "", err
	}
	amountStr := paramVal(r, "amount")
	amount, ok := new(big.Int).SetString(amountStr, 10)
	if !ok {
		return "", common.Address{}, nil, "", fmt.Errorf("invalid amount: %s", amountStr)
	}
	customMessage := paramVal(r, "customMessage")
	return invoiceID, recipient, amount, customMessage, nil
}

// parseRecurringSpendParams parses recurring spend parameters.
// If skipStartTime is true, the startTime is omitted (for update operations).
func parseRecurringSpendParams(r *http.Request, skipStartTime bool) (string, common.Address, *big.Int, time.Duration, time.Time, uint64, string, error) {
	contractName := paramVal(r, "contractName")
	recipient, err := parseAddressParam(r, "recipient")
	if err != nil {
		return "", common.Address{}, nil, 0, time.Time{}, 0, "", err
	}

	amountStr := paramVal(r, "amountPerPeriod")
	amount, ok := new(big.Int).SetString(amountStr, 10)
	if !ok {
		return "", common.Address{}, nil, 0, time.Time{}, 0, "", fmt.Errorf("invalid amountPerPeriod: %s", amountStr)
	}

	periodLengthStr := paramVal(r, "periodLength")
	periodLength, err := time.ParseDuration(periodLengthStr)
	if err != nil {
		return "", common.Address{}, nil, 0, time.Time{}, 0, "", fmt.Errorf("invalid periodLength: %s", periodLengthStr)
	}

	var startTime time.Time
	if !skipStartTime {
		startTimeStr := paramVal(r, "startTime")
		startTimeUnix, err := strconv.ParseInt(startTimeStr, 10, 64)
		if err != nil {
			return "", common.Address{}, nil, 0, time.Time{}, 0, "", fmt.Errorf("invalid startTime: %s", startTimeStr)
		}
		startTime = time.Unix(startTimeUnix, 0)
	}

	numberOfPeriodsStr := paramVal(r, "numberOfPeriods")
	numberOfPeriods, err := strconv.ParseUint(numberOfPeriodsStr, 10, 64)
	if err != nil {
		return "", common.Address{}, nil, 0, time.Time{}, 0, "", fmt.Errorf("invalid numberOfPeriods: %s", numberOfPeriodsStr)
	}

	customMessage := paramVal(r, "customMessage")
	return contractName, recipient, amount, periodLength, startTime, numberOfPeriods, customMessage, nil
}

func parseAddressList(r *http.Request, name string) ([]common.Address, error) {
	raw := strings.TrimSpace(paramVal(r, name))
	if raw == "" {
		return nil, fmt.Errorf("missing required parameter: %s", name)
	}
	return parseRawAddressList(raw)
}

func parseRawAddressList(raw string) ([]common.Address, error) {
	if strings.TrimSpace(raw) == "" {
		return []common.Address{}, nil
	}
	parts := strings.Split(raw, ",")
	addresses := make([]common.Address, 0, len(parts))
	for _, p := range parts {
		addr, err := validateAddress("address", strings.TrimSpace(p))
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, addr)
	}
	return addresses, nil
}

// parseAddressParam reads a required, nonzero hex address. HexToAddress alone never fails: it maps a missing or
// malformed value to the zero address or to a padded one nobody holds.
func parseAddressParam(r *http.Request, name string) (common.Address, error) {
	return validateAddress(name, paramVal(r, name))
}

func validateAddress(name string, raw string) (common.Address, error) {
	if !common.IsHexAddress(raw) || common.HexToAddress(raw) == (common.Address{}) {
		return common.Address{}, fmt.Errorf("invalid %s '%s': a nonzero address is required", name, raw)
	}
	return common.HexToAddress(raw), nil
}

func parseBatchSettings(r *http.Request) ([]api.PDAOBatchSetting, string, error) {
	raw := paramVal(r, "settings")
	if raw == "" {
		return nil, "", fmt.Errorf("missing required parameter: settings")
	}
	var settings []api.PDAOBatchSetting
	if err := json.Unmarshal([]byte(raw), &settings); err != nil {
		return nil, "", fmt.Errorf("invalid settings JSON: %w", err)
	}
	return settings, paramVal(r, "customMessage"), nil
}

func parseClaimBondsParams(r *http.Request) (uint64, []uint64, error) {
	proposalID, err := parseUint64Param(r, "proposalId")
	if err != nil {
		return 0, nil, err
	}
	indicesStr := paramVal(r, "indices")
	parts := strings.Split(indicesStr, ",")
	indices := make([]uint64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		idx, err := strconv.ParseUint(p, 10, 64)
		if err != nil {
			return 0, nil, fmt.Errorf("invalid index: %s", p)
		}
		indices = append(indices, idx)
	}
	return proposalID, indices, nil
}
