package rewards

import (
	"fmt"
	"math"

	"github.com/rocket-pool/smartnode/shared/services/config"
)

type rewardsIntervalInfo struct {
	rewardsRulesetVersion uint64
	generator             treeGeneratorImpl
}

func (r *rewardsIntervalInfo) GetStartInterval(cfg *config.RocketPoolConfig) (uint64, error) {
	info := cfg.GetNetworkInfo()
	if info == nil {
		return 0, fmt.Errorf("unknown network: %s", cfg.GetNetwork())
	}
	// A ruleset missing from a network that lists its rulesets is not active there yet, so a networks file that
	// predates a new ruleset (e.g. a stale ~/.rocketpool/networks-default.yml) can't switch every interval to it
	for _, s := range info.Rewards.RulesetStartIntervals {
		if s.Version == r.rewardsRulesetVersion {
			return s.StartInterval, nil
		}
	}
	if len(info.Rewards.RulesetStartIntervals) > 0 {
		return math.MaxUint64, nil
	}
	return 0, nil
}
