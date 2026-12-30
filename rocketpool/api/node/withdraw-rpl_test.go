package node

import (
	"errors"
	"math"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/shared/units"
)

func TestBuildCanNodeWithdrawRplResponse(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	otherAddr := common.HexToAddress("0x2222222222222222222222222222222222222222")
	period := big.NewInt(28 * 24 * 3600)
	cooldown := big.NewInt(7 * 24 * 3600)
	overMaxUint64 := new(big.Int).Add(new(big.Int).SetUint64(math.MaxUint64), big.NewInt(1))
	oneWei := units.NewWei(big.NewInt(1))
	expectedGas := gaslimit.Limits{Estimated: 100_000, Safe: 150_000}

	baseInput := func() canNodeWithdrawRplInput {
		return canNodeWithdrawRplInput{
			nodeAddress:               nodeAddr,
			rplUnstaking:              oneWei,
			currentTime:               10_000_000,
			rplLastUnstakedTime:       10_000_000 - period.Uint64() - 1,
			unstakingPeriod:           period,
			rplStakedTime:             10_000_000 - cooldown.Uint64() - 1,
			withdrawalCooldown:        big.NewInt(0),
			isRPLWithdrawalAddressSet: false,
			rplWithdrawalAddress:      nodeAddr,
		}
	}

	tests := []struct {
		name                          string
		mutate                        func(*canNodeWithdrawRplInput)
		wantCanWithdraw               bool
		wantInsufficientBalance       bool
		wantUnstakingPeriodActive     bool
		wantWithdrawalCooldownActive  bool
		wantHasDifferentRPLWithdrawal bool
		wantEstimateGasCalled         bool
	}{
		{
			name:                  "withdrawable with zero cooldown",
			wantCanWithdraw:       true,
			wantEstimateGasCalled: true,
		},
		{
			name: "withdrawable when RPL withdrawal address is set to node address",
			mutate: func(in *canNodeWithdrawRplInput) {
				in.isRPLWithdrawalAddressSet = true
				in.rplWithdrawalAddress = nodeAddr
			},
			wantCanWithdraw:       true,
			wantEstimateGasCalled: true,
		},
		{
			name: "withdrawable when withdrawal cooldown elapsed equals cooldown (< in contract)",
			mutate: func(in *canNodeWithdrawRplInput) {
				in.withdrawalCooldown = cooldown
				in.rplStakedTime = in.currentTime - cooldown.Uint64()
			},
			wantCanWithdraw:       true,
			wantEstimateGasCalled: true,
		},
		{
			name: "withdrawable when unstaking period is zero and currentTime > lastUnstakeTime",
			mutate: func(in *canNodeWithdrawRplInput) {
				in.unstakingPeriod = big.NewInt(0)
				in.rplLastUnstakedTime = in.currentTime - 1
			},
			wantCanWithdraw:       true,
			wantEstimateGasCalled: true,
		},
		{
			name: "blocked when no unstaking RPL",
			mutate: func(in *canNodeWithdrawRplInput) {
				in.rplUnstaking = units.Wei{}
			},
			wantInsufficientBalance: true,
		},
		{
			name: "blocked when unstaking period elapsed < period",
			mutate: func(in *canNodeWithdrawRplInput) {
				in.rplLastUnstakedTime = in.currentTime - period.Uint64() + 1
			},
			wantUnstakingPeriodActive: true,
		},
		{
			name: "blocked when unstaking period elapsed == period (<= in contract)",
			mutate: func(in *canNodeWithdrawRplInput) {
				in.rplLastUnstakedTime = in.currentTime - period.Uint64()
			},
			wantUnstakingPeriodActive: true,
		},
		{
			name: "blocked without underflow when currentTime < lastUnstakeTime",
			mutate: func(in *canNodeWithdrawRplInput) {
				in.rplLastUnstakedTime = in.currentTime + 10
			},
			wantUnstakingPeriodActive: true,
		},
		{
			name: "blocked when unstaking period is zero and currentTime == lastUnstakeTime",
			mutate: func(in *canNodeWithdrawRplInput) {
				in.unstakingPeriod = big.NewInt(0)
				in.rplLastUnstakedTime = in.currentTime
			},
			wantUnstakingPeriodActive: true,
		},
		{
			name: "blocked when withdrawal cooldown active (elapsed < cooldown)",
			mutate: func(in *canNodeWithdrawRplInput) {
				in.withdrawalCooldown = cooldown
				in.rplStakedTime = in.currentTime - cooldown.Uint64() + 1
			},
			wantWithdrawalCooldownActive: true,
		},
		{
			name: "blocked without underflow when currentTime < rplStakedTime and cooldown > 0",
			mutate: func(in *canNodeWithdrawRplInput) {
				in.withdrawalCooldown = cooldown
				in.rplStakedTime = in.currentTime + 10
			},
			wantWithdrawalCooldownActive: true,
		},
		{
			name: "not blocked when currentTime < rplStakedTime and cooldown == 0",
			mutate: func(in *canNodeWithdrawRplInput) {
				in.withdrawalCooldown = big.NewInt(0)
				in.rplStakedTime = in.currentTime + 10
			},
			wantCanWithdraw:       true,
			wantEstimateGasCalled: true,
		},
		{
			name: "blocked when RPL withdrawal address differs",
			mutate: func(in *canNodeWithdrawRplInput) {
				in.isRPLWithdrawalAddressSet = true
				in.rplWithdrawalAddress = otherAddr
			},
			wantHasDifferentRPLWithdrawal: true,
		},
		{
			name: "blocked when periods exceed MaxUint64 without truncation",
			mutate: func(in *canNodeWithdrawRplInput) {
				in.unstakingPeriod = overMaxUint64
				in.withdrawalCooldown = overMaxUint64
			},
			wantUnstakingPeriodActive:    true,
			wantWithdrawalCooldownActive: true,
		},
		{
			name: "all blocking conditions reported together and gas estimation skipped",
			mutate: func(in *canNodeWithdrawRplInput) {
				in.rplUnstaking = units.Wei{}
				in.rplLastUnstakedTime = in.currentTime - period.Uint64()
				in.withdrawalCooldown = cooldown
				in.rplStakedTime = in.currentTime - cooldown.Uint64() + 1
				in.isRPLWithdrawalAddressSet = true
				in.rplWithdrawalAddress = otherAddr
			},
			wantInsufficientBalance:       true,
			wantUnstakingPeriodActive:     true,
			wantWithdrawalCooldownActive:  true,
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
			resp, err := buildCanNodeWithdrawRplResponse(in, func() (gaslimit.Limits, error) {
				estimateGasCalled = true
				return expectedGas, nil
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if estimateGasCalled != tc.wantEstimateGasCalled {
				t.Errorf("estimateGasCalled = %v, want %v", estimateGasCalled, tc.wantEstimateGasCalled)
			}
			if resp.CanWithdraw != tc.wantCanWithdraw {
				t.Errorf("CanWithdraw = %v, want %v", resp.CanWithdraw, tc.wantCanWithdraw)
			}
			if resp.InsufficientBalance != tc.wantInsufficientBalance {
				t.Errorf("InsufficientBalance = %v, want %v", resp.InsufficientBalance, tc.wantInsufficientBalance)
			}
			if resp.UnstakingPeriodActive != tc.wantUnstakingPeriodActive {
				t.Errorf("UnstakingPeriodActive = %v, want %v", resp.UnstakingPeriodActive, tc.wantUnstakingPeriodActive)
			}
			if resp.WithdrawalCooldownActive != tc.wantWithdrawalCooldownActive {
				t.Errorf("WithdrawalCooldownActive = %v, want %v", resp.WithdrawalCooldownActive, tc.wantWithdrawalCooldownActive)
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

func TestBuildCanNodeWithdrawRplResponsePropagatesGasError(t *testing.T) {
	nodeAddr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	wantErr := errors.New("rpc gas estimate failed")

	resp, err := buildCanNodeWithdrawRplResponse(canNodeWithdrawRplInput{
		nodeAddress:         nodeAddr,
		rplUnstaking:        units.NewWei(big.NewInt(1)),
		currentTime:         1000,
		rplLastUnstakedTime: 100,
		unstakingPeriod:     big.NewInt(500),
		withdrawalCooldown:  big.NewInt(0),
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
