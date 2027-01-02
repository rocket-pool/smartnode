package minipool

import (
	"testing"

	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/shared/units"
)

func TestClassifyMinipoolClose(t *testing.T) {
	eth := func(n uint64) units.Wei { return units.NewEth(n).ToWei() }
	milliEth := func(n uint64) units.Wei { return units.NewMilliEth(n).ToWei() }

	tests := []struct {
		name        string
		status      types.MinipoolStatus
		balance     units.Wei
		refund      units.Wei
		distributed bool
		want        minipoolCloseAction
	}{
		{
			name:    "dissolved minipool closes via close()",
			status:  types.Dissolved,
			balance: eth(16),
			refund:  eth(0),
			want:    closeActionDissolved,
		},
		{
			name:        "initialized cannot be closed",
			status:      types.Initialized,
			balance:     eth(32),
			refund:      eth(0),
			distributed: true,
			want:        closeActionNone,
		},
		{
			name:        "prelaunch cannot be closed",
			status:      types.Prelaunch,
			balance:     eth(32),
			refund:      eth(0),
			distributed: true,
			want:        closeActionNone,
		},
		{
			name:        "staking balance lower than refund cannot be closed",
			status:      types.Staking,
			balance:     eth(1),
			refund:      eth(2),
			distributed: false,
			want:        closeActionNone,
		},
		{
			name:        "distributed staking balance lower than refund cannot be closed",
			status:      types.Staking,
			balance:     eth(1),
			refund:      eth(2),
			distributed: true,
			want:        closeActionNone,
		},
		{
			name:        "active staking under 8 ETH effective balance cannot be closed",
			status:      types.Staking,
			balance:     eth(1),
			refund:      eth(0),
			distributed: false,
			want:        closeActionNone,
		},
		{
			name:        "exited staking at or above 8 ETH distributes and finalises",
			status:      types.Staking,
			balance:     eth(32),
			refund:      eth(0),
			distributed: false,
			want:        closeActionDistribute,
		},
		{
			name:        "user-distributed staking with refund only finalises",
			status:      types.Staking,
			balance:     eth(8),
			refund:      eth(8),
			distributed: true,
			want:        closeActionFinalise,
		},
		{
			name:        "user-distributed staking with zero balance and zero refund finalises",
			status:      types.Staking,
			balance:     eth(0),
			refund:      eth(0),
			distributed: true,
			want:        closeActionFinalise,
		},
		{
			name:        "user-distributed staking with sub-8 ETH leftover finalises",
			status:      types.Staking,
			balance:     milliEth(8500),
			refund:      eth(8),
			distributed: true,
			want:        closeActionFinalise,
		},
		{
			name:        "user-distributed staking with 8+ ETH effective balance uses distributeBalance instead of finalise",
			status:      types.Staking,
			balance:     eth(32),
			refund:      eth(0),
			distributed: true,
			want:        closeActionDistribute,
		},
		{
			name:        "user-distributed staking at exact 8 ETH effective balance uses distributeBalance",
			status:      types.Staking,
			balance:     eth(10),
			refund:      eth(2),
			distributed: true,
			want:        closeActionDistribute,
		},
		{
			name:        "withdrawable distributed with refund only finalises",
			status:      types.Withdrawable,
			balance:     eth(16),
			refund:      eth(16),
			distributed: true,
			want:        closeActionFinalise,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := classifyMinipoolClose(tc.status, tc.balance, tc.refund, tc.distributed)
			if got != tc.want {
				t.Fatalf("classifyMinipoolClose(%v, %s, %s, %v) = %v, want %v", tc.status, tc.balance.ToEth(), tc.refund.ToEth(), tc.distributed, got, tc.want)
			}
		})
	}
}
