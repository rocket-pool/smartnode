package node

import (
	"math/big"
	"testing"

	"github.com/rocket-pool/smartnode/shared/units"
)

func TestEstimateRplRewards(t *testing.T) {
	eth := func(v int64) *big.Int { return new(big.Int).Mul(big.NewInt(v), big.NewInt(1e18)) }
	pool := units.EthFromInt(1000)

	tests := []struct {
		name          string
		nodeWeight    *big.Int
		previousTotal *big.Int
		want          string
	}{
		{"share of the previous total", eth(100), eth(900), "100"},
		{"node only", eth(5), eth(0), "0"},
		{"missing tree file", eth(5), nil, "0"},
		{"no weight", big.NewInt(0), eth(900), "0"},
	}
	for _, tt := range tests {
		got := estimateRplRewards(tt.nodeWeight, tt.previousTotal, pool)
		if got.String() != tt.want {
			t.Errorf("%s: got %s RPL, want %s", tt.name, got.String(), tt.want)
		}
	}
}
