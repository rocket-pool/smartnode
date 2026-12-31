package minipool

import (
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/shared/types/api"
	"github.com/rocket-pool/smartnode/shared/units"
)

func TestIsFinaliseOnly(t *testing.T) {
	eth := func(n uint64) units.Wei { return units.NewEth(n).ToWei() }
	milliEth := func(n uint64) units.Wei { return units.NewMilliEth(n).ToWei() }

	tests := []struct {
		name string
		mp   api.MinipoolCloseDetails
		want bool
	}{
		{
			name: "dissolved is not finalise-only",
			mp: api.MinipoolCloseDetails{
				MinipoolStatus: types.Dissolved,
				Distributed:    true,
				Balance:        eth(0),
				Refund:         eth(0),
			},
			want: false,
		},
		{
			name: "distributed with refund only is finalise-only",
			mp: api.MinipoolCloseDetails{
				MinipoolStatus: types.Staking,
				Distributed:    true,
				Balance:        eth(8),
				Refund:         eth(8),
			},
			want: true,
		},
		{
			name: "distributed with sub-8 ETH leftover is finalise-only",
			mp: api.MinipoolCloseDetails{
				MinipoolStatus: types.Staking,
				Distributed:    true,
				Balance:        milliEth(8500),
				Refund:         eth(8),
			},
			want: true,
		},
		{
			name: "distributed with 8+ ETH effective balance distributes instead",
			mp: api.MinipoolCloseDetails{
				MinipoolStatus: types.Staking,
				Distributed:    true,
				Balance:        eth(32),
				Refund:         eth(0),
			},
			want: false,
		},
		{
			name: "non-distributed staking is not finalise-only",
			mp: api.MinipoolCloseDetails{
				MinipoolStatus: types.Staking,
				Distributed:    false,
				Balance:        eth(32),
				Refund:         eth(0),
			},
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isFinaliseOnly(tc.mp); got != tc.want {
				t.Fatalf("isFinaliseOnly() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFormatCloseOption(t *testing.T) {
	addr := common.HexToAddress("0x0000000000000000000000000000000000001234")
	eth := func(n uint64) units.Wei { return units.NewEth(n).ToWei() }
	milliEth := func(n uint64) units.Wei { return units.NewMilliEth(n).ToWei() }

	tests := []struct {
		name         string
		mp           api.MinipoolCloseDetails
		wantContains []string
		wantAbsent   []string
	}{
		{
			name: "finalise-only with zero refund and zero leftover",
			mp: api.MinipoolCloseDetails{
				Address:        addr,
				MinipoolStatus: types.Staking,
				Distributed:    true,
				Balance:        eth(0),
				Refund:         eth(0),
			},
			wantContains: []string{"balance already distributed; ready to finalise"},
			wantAbsent:   []string{"refund of", "leftover"},
		},
		{
			name: "finalise-only with refund and zero leftover",
			mp: api.MinipoolCloseDetails{
				Address:        addr,
				MinipoolStatus: types.Staking,
				Distributed:    true,
				Balance:        eth(8),
				Refund:         eth(8),
			},
			wantContains: []string{"finalising sends your refund of 8.000000 ETH"},
			wantAbsent:   []string{"leftover"},
		},
		{
			name: "finalise-only with refund and leftover",
			mp: api.MinipoolCloseDetails{
				Address:        addr,
				MinipoolStatus: types.Staking,
				Distributed:    true,
				Balance:        milliEth(8500),
				Refund:         eth(8),
			},
			wantContains: []string{"finalising sends your refund of 8.000000 ETH", "0.5 ETH leftover will go to rETH"},
		},
		{
			name: "finalise-only with zero refund and leftover",
			mp: api.MinipoolCloseDetails{
				Address:        addr,
				MinipoolStatus: types.Staking,
				Distributed:    true,
				Balance:        milliEth(250),
				Refund:         eth(0),
			},
			wantContains: []string{"ready to finalise", "0.25 ETH leftover will go to rETH"},
			wantAbsent:   []string{"refund of"},
		},
		{
			name: "distributed with 32 ETH shows normal distribute option",
			mp: api.MinipoolCloseDetails{
				Address:        addr,
				MinipoolStatus: types.Staking,
				Distributed:    true,
				Balance:        eth(32),
				NodeShare:      eth(8),
				Refund:         eth(0),
			},
			wantContains: []string{"32.000000 ETH available, 8.000000 ETH is yours plus a refund of 0.000000 ETH"},
			wantAbsent:   []string{"balance already distributed"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := formatCloseOption(tc.mp)
			for _, sub := range tc.wantContains {
				if !strings.Contains(got, sub) {
					t.Errorf("formatCloseOption() = %q, expected to contain %q", got, sub)
				}
			}
			for _, sub := range tc.wantAbsent {
				if strings.Contains(got, sub) {
					t.Errorf("formatCloseOption() = %q, expected not to contain %q", got, sub)
				}
			}
		})
	}
}
