package node

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/shared/units"
)

func TestBuildCanNodeUnstakeLegacyRplResponse(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	otherAddr := common.HexToAddress("0x2222222222222222222222222222222222222222")
	expectedGas := gaslimit.Limits{Estimated: 100_000, Safe: 150_000}

	// 100 legacy + 100 megapool RPL, 30 legacy RPL required for the minipools, 40 locked
	baseInput := func() canNodeUnstakeLegacyRplInput {
		return canNodeUnstakeLegacyRplInput{
			nodeAddress:       nodeAddr,
			amountWei:         units.WeiFromUint64(70),
			legacyRplStake:    units.WeiFromUint64(100),
			totalRplStake:     units.WeiFromUint64(200),
			lockedRpl:         units.WeiFromUint64(40),
			rplStakeThreshold: units.WeiFromUint64(30),
		}
	}

	tests := []struct {
		name                          string
		mutate                        func(*canNodeUnstakeLegacyRplInput)
		wantCanUnstake                bool
		wantInsufficientBalance       bool
		wantBelowMaxRPLStake          bool
		wantHasDifferentRPLWithdrawal bool
	}{
		{
			// The contract allows this (100 >= 70 + 30 and 200 >= 70 + 40); the old
			// check subtracted the locked RPL from the legacy stake and flagged it
			name:           "unstakable down to the legacy minimum when megapool stake backs the locked RPL",
			wantCanUnstake: true,
		},
		{
			name: "blocked below the legacy minimum",
			mutate: func(in *canNodeUnstakeLegacyRplInput) {
				in.amountWei = units.WeiFromUint64(71)
			},
			wantBelowMaxRPLStake: true,
		},
		{
			name: "blocked when the locked RPL isn't backed by the rest of the total stake",
			mutate: func(in *canNodeUnstakeLegacyRplInput) {
				in.totalRplStake = units.WeiFromUint64(100)
			},
			wantInsufficientBalance: true,
		},
		{
			name: "blocked when amount exceeds the legacy stake",
			mutate: func(in *canNodeUnstakeLegacyRplInput) {
				in.amountWei = units.WeiFromUint64(101)
				in.rplStakeThreshold = units.Wei{}
				in.lockedRpl = units.Wei{}
			},
			wantInsufficientBalance: true,
			wantBelowMaxRPLStake:    true,
		},
		{
			name: "blocked when RPL withdrawal address differs",
			mutate: func(in *canNodeUnstakeLegacyRplInput) {
				in.isRPLWithdrawalAddressSet = true
				in.rplWithdrawalAddress = otherAddr
			},
			wantHasDifferentRPLWithdrawal: true,
		},
		{
			name: "unstakable when RPL withdrawal address is set to node address",
			mutate: func(in *canNodeUnstakeLegacyRplInput) {
				in.isRPLWithdrawalAddressSet = true
				in.rplWithdrawalAddress = nodeAddr
			},
			wantCanUnstake: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := baseInput()
			if tc.mutate != nil {
				tc.mutate(&in)
			}

			estimateGasCalled := false
			resp, err := buildCanNodeUnstakeLegacyRplResponse(in, func() (gaslimit.Limits, error) {
				estimateGasCalled = true
				return expectedGas, nil
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.CanUnstake != tc.wantCanUnstake {
				t.Errorf("CanUnstake = %v, want %v", resp.CanUnstake, tc.wantCanUnstake)
			}
			if resp.InsufficientBalance != tc.wantInsufficientBalance {
				t.Errorf("InsufficientBalance = %v, want %v", resp.InsufficientBalance, tc.wantInsufficientBalance)
			}
			if resp.BelowMaxRPLStake != tc.wantBelowMaxRPLStake {
				t.Errorf("BelowMaxRPLStake = %v, want %v", resp.BelowMaxRPLStake, tc.wantBelowMaxRPLStake)
			}
			if resp.HasDifferentRPLWithdrawalAddress != tc.wantHasDifferentRPLWithdrawal {
				t.Errorf("HasDifferentRPLWithdrawalAddress = %v, want %v", resp.HasDifferentRPLWithdrawalAddress, tc.wantHasDifferentRPLWithdrawal)
			}
			// The estimate reverts whenever a check fails, so it only runs when all pass
			if estimateGasCalled != tc.wantCanUnstake {
				t.Errorf("estimateGasCalled = %v, want %v", estimateGasCalled, tc.wantCanUnstake)
			}
			if tc.wantCanUnstake && resp.GasLimits != expectedGas {
				t.Errorf("GasLimits = %+v, want %+v", resp.GasLimits, expectedGas)
			}
		})
	}
}
