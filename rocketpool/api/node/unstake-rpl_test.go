package node

import (
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/shared/units"
)

func TestBuildCanNodeUnstakeRplResponse(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	otherAddr := common.HexToAddress("0x2222222222222222222222222222222222222222")
	expectedGas := gaslimit.Limits{Estimated: 100_000, Safe: 150_000}

	baseInput := func() canNodeUnstakeRplInput {
		return canNodeUnstakeRplInput{
			nodeAddress:               nodeAddr,
			amountWei:                 units.WeiFromUint64(60),
			megapoolRplStake:          units.WeiFromUint64(100),
			totalRplStake:             units.WeiFromUint64(100),
			lockedRpl:                 units.WeiFromUint64(40),
			isRPLWithdrawalAddressSet: false,
			rplWithdrawalAddress:      nodeAddr,
		}
	}

	tests := []struct {
		name                          string
		mutate                        func(*canNodeUnstakeRplInput)
		wantCanUnstake                bool
		wantInsufficientBalance       bool
		wantHasDifferentRPLWithdrawal bool
		wantEstimateGasCalled         bool
	}{
		{
			name:                  "unstakable up to exact unlocked amount",
			wantCanUnstake:        true,
			wantEstimateGasCalled: true,
		},
		{
			name: "unstakable when RPL withdrawal address is set to node address",
			mutate: func(in *canNodeUnstakeRplInput) {
				in.isRPLWithdrawalAddressSet = true
				in.rplWithdrawalAddress = nodeAddr
			},
			wantCanUnstake:        true,
			wantEstimateGasCalled: true,
		},
		{
			name: "blocked when custom amount exceeds unlocked megapool stake",
			mutate: func(in *canNodeUnstakeRplInput) {
				in.amountWei = units.WeiFromUint64(61)
			},
			wantInsufficientBalance: true,
		},
		{
			name: "blocked when amount exceeds megapool stake with no locked RPL",
			mutate: func(in *canNodeUnstakeRplInput) {
				in.lockedRpl = units.Wei{}
				in.amountWei = units.WeiFromUint64(101)
			},
			wantInsufficientBalance: true,
		},
		{
			name: "unstakable full megapool stake when legacy stake covers locked RPL",
			mutate: func(in *canNodeUnstakeRplInput) {
				in.megapoolRplStake = units.WeiFromUint64(100)
				in.totalRplStake = units.WeiFromUint64(200)
				in.lockedRpl = units.WeiFromUint64(40)
				in.amountWei = units.WeiFromUint64(100)
			},
			wantCanUnstake:        true,
			wantEstimateGasCalled: true,
		},
		{
			name: "blocked when amount exceeds megapool stake even though unlocked total stake is larger",
			mutate: func(in *canNodeUnstakeRplInput) {
				in.megapoolRplStake = units.WeiFromUint64(100)
				in.totalRplStake = units.WeiFromUint64(200)
				in.lockedRpl = units.WeiFromUint64(40)
				in.amountWei = units.WeiFromUint64(101)
			},
			wantInsufficientBalance: true,
		},
		{
			name: "unstakable up to unlocked portion when locked RPL exceeds legacy stake",
			mutate: func(in *canNodeUnstakeRplInput) {
				in.megapoolRplStake = units.WeiFromUint64(100)
				in.totalRplStake = units.WeiFromUint64(200)
				in.lockedRpl = units.WeiFromUint64(140)
				in.amountWei = units.WeiFromUint64(60)
			},
			wantCanUnstake:        true,
			wantEstimateGasCalled: true,
		},
		{
			name: "blocked when locked RPL exceeds legacy stake and amount exceeds unlocked portion",
			mutate: func(in *canNodeUnstakeRplInput) {
				in.megapoolRplStake = units.WeiFromUint64(100)
				in.totalRplStake = units.WeiFromUint64(200)
				in.lockedRpl = units.WeiFromUint64(140)
				in.amountWei = units.WeiFromUint64(61)
			},
			wantInsufficientBalance: true,
		},
		{
			name: "blocked when all stake is locked",
			mutate: func(in *canNodeUnstakeRplInput) {
				in.lockedRpl = units.WeiFromUint64(100)
				in.amountWei = units.Wei{}
			},
			wantInsufficientBalance: true,
		},
		{
			name: "blocked when locked RPL exceeds total stake after slashing",
			mutate: func(in *canNodeUnstakeRplInput) {
				in.megapoolRplStake = units.WeiFromUint64(50)
				in.totalRplStake = units.WeiFromUint64(50)
				in.lockedRpl = units.WeiFromUint64(80)
				in.amountWei = units.WeiFromUint64(1)
			},
			wantInsufficientBalance: true,
		},
		{
			name: "blocked when RPL withdrawal address differs",
			mutate: func(in *canNodeUnstakeRplInput) {
				in.isRPLWithdrawalAddressSet = true
				in.rplWithdrawalAddress = otherAddr
			},
			wantHasDifferentRPLWithdrawal: true,
		},
		{
			name: "all blocking conditions reported together and gas estimation skipped",
			mutate: func(in *canNodeUnstakeRplInput) {
				in.amountWei = units.WeiFromUint64(70)
				in.isRPLWithdrawalAddressSet = true
				in.rplWithdrawalAddress = otherAddr
			},
			wantInsufficientBalance:       true,
			wantHasDifferentRPLWithdrawal: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := baseInput()
			if tc.mutate != nil {
				tc.mutate(&in)
			}

			estimateGasCalled := false
			resp, err := buildCanNodeUnstakeRplResponse(in, func() (gaslimit.Limits, error) {
				estimateGasCalled = true
				return expectedGas, nil
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if estimateGasCalled != tc.wantEstimateGasCalled {
				t.Errorf("estimateGasCalled = %v, want %v", estimateGasCalled, tc.wantEstimateGasCalled)
			}
			if resp.CanUnstake != tc.wantCanUnstake {
				t.Errorf("CanUnstake = %v, want %v", resp.CanUnstake, tc.wantCanUnstake)
			}
			if resp.InsufficientBalance != tc.wantInsufficientBalance {
				t.Errorf("InsufficientBalance = %v, want %v", resp.InsufficientBalance, tc.wantInsufficientBalance)
			}
			if resp.HasDifferentRPLWithdrawalAddress != tc.wantHasDifferentRPLWithdrawal {
				t.Errorf("HasDifferentRPLWithdrawalAddress = %v, want %v", resp.HasDifferentRPLWithdrawalAddress, tc.wantHasDifferentRPLWithdrawal)
			}
			if tc.wantEstimateGasCalled && resp.GasLimits != expectedGas {
				t.Errorf("GasLimits = %+v, want %+v", resp.GasLimits, expectedGas)
			}
			if !tc.wantEstimateGasCalled && resp.GasLimits != (gaslimit.Limits{}) {
				t.Errorf("GasLimits = %+v, want zero value when estimation skipped", resp.GasLimits)
			}
		})
	}
}

func TestBuildCanNodeUnstakeRplResponsePropagatesGasError(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	wantErr := errors.New("rpc gas estimate failed")

	resp, err := buildCanNodeUnstakeRplResponse(canNodeUnstakeRplInput{
		nodeAddress:      nodeAddr,
		amountWei:        units.WeiFromUint64(50),
		megapoolRplStake: units.WeiFromUint64(100),
		totalRplStake:    units.WeiFromUint64(100),
		lockedRpl:        units.WeiFromUint64(40),
	}, func() (gaslimit.Limits, error) {
		return gaslimit.Limits{}, wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}
	if resp != nil {
		t.Fatalf("resp = %+v, want nil on error", resp)
	}
}
