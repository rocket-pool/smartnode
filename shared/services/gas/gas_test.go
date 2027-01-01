package gas

import (
	"errors"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/gas/etherscan"
	"github.com/rocket-pool/smartnode/shared/types/api"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
	"github.com/rocket-pool/smartnode/shared/units"
)

type stubGasClient struct {
	cfg            *config.RocketPoolConfig
	maxFee         units.Gwei
	maxPriorityFee units.Gwei
	gasLimit       uint64
	latestBaseFee  units.Wei
	latestBlockErr error
	balance        units.Wei
}

func (s *stubGasClient) LoadConfig() (*config.RocketPoolConfig, bool, error) {
	return s.cfg, false, nil
}

func (s *stubGasClient) GetGasSettings() (units.Gwei, units.Gwei, uint64) {
	return s.maxFee, s.maxPriorityFee, s.gasLimit
}

func (s *stubGasClient) GetGasPriceFromLatestBlock() (api.GasPriceFromLatestBlockResponse, error) {
	if s.latestBlockErr != nil {
		return api.GasPriceFromLatestBlockResponse{}, s.latestBlockErr
	}
	return api.GasPriceFromLatestBlockResponse{GasPrice: s.latestBaseFee}, nil
}

func (s *stubGasClient) GetEthBalance() (api.NodeEthBalanceResponse, error) {
	return api.NodeEthBalanceResponse{Balance: s.balance}, nil
}

func newTestConfig(t *testing.T, network cfgtypes.Network) *config.RocketPoolConfig {
	t.Helper()
	cfg, err := config.NewRocketPoolConfig(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ChangeNetwork(network)
	return cfg
}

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

func TestGetMaxFeeAndLimitHeadless(t *testing.T) {
	limits := gaslimit.Limits{Estimated: 100_000, Safe: 150_000}
	oneEth := units.NewEth(1).ToWei()

	t.Run("mainnet adds priority fee above oracle fast price", func(t *testing.T) {
		cfg := newTestConfig(t, cfgtypes.Network("mainnet"))
		cfg.Smartnode.PriorityFee.Value = decimal.NewFromInt(2)
		client := &stubGasClient{cfg: cfg, balance: oneEth}

		oracle := func() (etherscan.GasFeeSuggestion, error) {
			return etherscan.GasFeeSuggestion{
				FastGwei: units.GweiFromDecimal(decimal.RequireFromString("0.066565824")),
			}, nil
		}

		got, err := getMaxFeeAndLimit(limits, client, true, oracle)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if want := decimal.RequireFromString("2.066565824"); !got.maxFee.Equal(want) {
			t.Fatalf("max fee = %s gwei, want %s", got.maxFee, want)
		}
		if want := decimal.NewFromInt(2); !got.maxPriorityFee.Equal(want) {
			t.Fatalf("priority fee = %s gwei, want %s", got.maxPriorityFee, want)
		}
	})

	t.Run("zero priority fee falls back to DefaultPriorityFee", func(t *testing.T) {
		cfg := newTestConfig(t, cfgtypes.Network("mainnet"))
		cfg.Smartnode.PriorityFee.Value = decimal.Zero
		client := &stubGasClient{cfg: cfg, balance: oneEth}

		oracle := func() (etherscan.GasFeeSuggestion, error) {
			return etherscan.GasFeeSuggestion{
				FastGwei: units.GweiFromDecimal(decimal.RequireFromString("0.05")),
			}, nil
		}

		got, err := getMaxFeeAndLimit(limits, client, true, oracle)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !got.maxPriorityFee.Equal(config.DefaultPriorityFee.Decimal) {
			t.Fatalf("priority fee = %s gwei, want %s", got.maxPriorityFee, config.DefaultPriorityFee)
		}
		if want := decimal.RequireFromString("0.06"); !got.maxFee.Equal(want) {
			t.Fatalf("max fee = %s gwei, want %s", got.maxFee, want)
		}
	})

	t.Run("mainnet falls back to latest block on oracle error", func(t *testing.T) {
		cfg := newTestConfig(t, cfgtypes.Network("mainnet"))
		client := &stubGasClient{
			cfg:           cfg,
			latestBaseFee: units.NewGwei(10).ToWei(),
			balance:       oneEth,
		}

		oracle := func() (etherscan.GasFeeSuggestion, error) {
			return etherscan.GasFeeSuggestion{}, errors.New("rate limited")
		}

		got, err := getMaxFeeAndLimit(limits, client, true, oracle)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// 1.2 * 10 gwei + 0.01 gwei default priority fee
		if want := decimal.RequireFromString("12.01"); !got.maxFee.Equal(want) {
			t.Fatalf("max fee = %s gwei, want %s", got.maxFee, want)
		}
	})

	t.Run("non-mainnet skips Etherscan and uses latest block", func(t *testing.T) {
		cfg := newTestConfig(t, cfgtypes.Network("testnet"))
		if cfg.Smartnode.GetChainID() == 1 {
			t.Fatalf("expected non-mainnet chain ID, got 1")
		}
		client := &stubGasClient{
			cfg:           cfg,
			latestBaseFee: units.NewGwei(5).ToWei(),
			balance:       oneEth,
		}

		oracleCalled := false
		oracle := func() (etherscan.GasFeeSuggestion, error) {
			oracleCalled = true
			return etherscan.GasFeeSuggestion{FastGwei: units.NewGwei(999)}, nil
		}

		got, err := getMaxFeeAndLimit(limits, client, true, oracle)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if oracleCalled {
			t.Fatal("expected Etherscan oracle not to be called on non-mainnet")
		}
		// 1.2 * 5 gwei + 0.01 gwei default priority fee
		if want := decimal.RequireFromString("6.01"); !got.maxFee.Equal(want) {
			t.Fatalf("max fee = %s gwei, want %s", got.maxFee, want)
		}
	})

	t.Run("latest block error is returned", func(t *testing.T) {
		cfg := newTestConfig(t, cfgtypes.Network("testnet"))
		wantErr := errors.New("ec unreachable")
		client := &stubGasClient{
			cfg:            cfg,
			latestBlockErr: wantErr,
			balance:        oneEth,
		}

		_, err := getMaxFeeAndLimit(limits, client, true, nil)
		if !errors.Is(err, wantErr) {
			t.Fatalf("err = %v, want %v", err, wantErr)
		}
	})

	t.Run("explicit maxFee below priority fee still fails", func(t *testing.T) {
		cfg := newTestConfig(t, cfgtypes.Network("mainnet"))
		client := &stubGasClient{
			cfg:            cfg,
			maxFee:         units.NewGwei(1),
			maxPriorityFee: units.NewGwei(2),
			balance:        oneEth,
		}

		_, err := getMaxFeeAndLimit(limits, client, true, nil)
		if err == nil || !strings.Contains(err.Error(), "Priority fee cannot be greater than max fee") {
			t.Fatalf("err = %v, want priority-fee-exceeds-max-fee error", err)
		}
	})
}
