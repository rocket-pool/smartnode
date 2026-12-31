package gas

import (
	"testing"

	"github.com/shopspring/decimal"

	"github.com/rocket-pool/smartnode/shared/services/gas/etherscan"
	"github.com/rocket-pool/smartnode/shared/units"
)

// With `-y`, the max fee must still cover a priority fee above the oracle's
// fast price (2 gwei vs. ~0.07 gwei on mainnet in Dec 2026).
func TestFastMaxFeeCoversPriorityFee(t *testing.T) {
	fast := units.GweiFromDecimal(decimal.RequireFromString("0.066565824"))
	prio := units.NewGwei(2)
	got := fastMaxFee(etherscan.GasFeeSuggestion{FastGwei: fast}, prio)
	if want := decimal.RequireFromString("2.066565824"); !got.Equal(want) {
		t.Fatalf("max fee %s gwei, want %s", got, want)
	}
}
