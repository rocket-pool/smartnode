package task

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
)

type stubWallet struct {
	wallet.Wallet
	opts *bind.TransactOpts
	err  error
}

func (w stubWallet) GetNodeAccountTransactor() (*bind.TransactOpts, error) {
	if w.err != nil {
		return nil, w.err
	}
	return w.opts, nil
}

type stubGasPolicy struct {
	apply func(opts *bind.TransactOpts, limits gaslimit.Limits, logger *log.ColorLogger) (bool, error)
}

func (p stubGasPolicy) Apply(opts *bind.TransactOpts, limits gaslimit.Limits, logger *log.ColorLogger) (bool, error) {
	return p.apply(opts, limits, logger)
}

type stubReceiptClient struct {
	rocketpool.ExecutionClient
	tx     *types.Transaction
	status uint64
}

func (c *stubReceiptClient) TransactionByHash(_ context.Context, _ common.Hash) (*types.Transaction, bool, error) {
	return c.tx, false, nil
}

func (c *stubReceiptClient) TransactionReceipt(_ context.Context, hash common.Hash) (*types.Receipt, error) {
	return &types.Receipt{TxHash: hash, Status: c.status}, nil
}

func newTestConfig(t *testing.T) *config.RocketPoolConfig {
	t.Helper()
	cfg, err := config.NewRocketPoolConfig(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestGuardLifecycle(t *testing.T) {
	var g Guard
	if g.Running() {
		t.Fatal("zero Guard should not be running")
	}
	if !g.TryStart() {
		t.Fatal("first TryStart = false, want true")
	}
	if !g.Running() {
		t.Fatal("Guard should report running after TryStart")
	}
	if g.TryStart() {
		t.Fatal("second TryStart = true while running, want false")
	}
	g.Done()
	g.Done() // idempotent
	if g.Running() {
		t.Fatal("Guard should not be running after Done")
	}
	if !g.TryStart() {
		t.Fatal("TryStart after Done = false, want true")
	}
}

func TestGuardGo(t *testing.T) {
	t.Run("releases guard on success without calling fail", func(t *testing.T) {
		var g Guard
		if !g.TryStart() {
			t.Fatal("TryStart failed")
		}
		done := make(chan struct{})
		failCalled := false
		g.Go(func() error {
			close(done)
			return nil
		}, func(error) {
			failCalled = true
		})

		<-done
		waitUntil(t, func() bool { return !g.Running() })
		if failCalled {
			t.Fatal("fail was called on nil error")
		}
	})

	t.Run("passes error to fail before releasing guard", func(t *testing.T) {
		var g Guard
		if !g.TryStart() {
			t.Fatal("TryStart failed")
		}
		wantErr := errors.New("boom")
		failDone := make(chan struct{})
		var gotErr error
		var runningDuringFail bool

		g.Go(func() error {
			return wantErr
		}, func(err error) {
			gotErr = err
			runningDuringFail = g.Running()
			close(failDone)
		})

		<-failDone
		waitUntil(t, func() bool { return !g.Running() })
		if !errors.Is(gotErr, wantErr) {
			t.Fatalf("fail err = %v, want %v", gotErr, wantErr)
		}
		if !runningDuringFail {
			t.Fatal("guard was released before fail ran")
		}
	})
}

func waitUntil(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}

func TestCooldownGetCooldown(t *testing.T) {
	defaultCD := 5 * time.Second
	var zero Cooldown
	if got := zero.GetCooldown(defaultCD); got != defaultCD {
		t.Fatalf("GetCooldown = %v, want %v", got, defaultCD)
	}
	custom := 2 * time.Second
	c := Cooldown{Duration: &custom}
	if got := c.GetCooldown(defaultCD); got != custom {
		t.Fatalf("GetCooldown = %v, want %v", got, custom)
	}
}

func TestServicesTransact(t *testing.T) {
	logger := log.NewColorLogger(0)
	cfg := newTestConfig(t)
	tx := types.NewTx(&types.DynamicFeeTx{Nonce: 1, Gas: 21000})
	expectedLimits := gaslimit.Limits{Estimated: 100_000, Safe: 150_000}

	t.Run("transactor error stops before estimate", func(t *testing.T) {
		s := Services{
			Cfg:    cfg,
			Wallet: stubWallet{err: wallet.ErrIsMasquerading},
		}
		called := false
		sent, err := s.Transact(&logger, "do thing",
			func(*bind.TransactOpts) (gaslimit.Limits, error) {
				called = true
				return gaslimit.Limits{}, nil
			},
			func(*bind.TransactOpts) (common.Hash, error) {
				called = true
				return common.Hash{}, nil
			})
		if sent || !errors.Is(err, wallet.ErrIsMasquerading) {
			t.Fatalf("Transact = (%v, %v), want (false, ErrIsMasquerading)", sent, err)
		}
		if called {
			t.Fatal("estimate/send should not be called after transactor error")
		}
	})

	t.Run("estimate error wraps description and skips policy and send", func(t *testing.T) {
		policyCalled, sendCalled := false, false
		s := Services{
			Cfg:    cfg,
			Wallet: stubWallet{opts: &bind.TransactOpts{}},
			Gas: stubGasPolicy{apply: func(*bind.TransactOpts, gaslimit.Limits, *log.ColorLogger) (bool, error) {
				policyCalled = true
				return true, nil
			}},
		}
		estErr := errors.New("revert")
		sent, err := s.Transact(&logger, "stake validator",
			func(*bind.TransactOpts) (gaslimit.Limits, error) { return gaslimit.Limits{}, estErr },
			func(*bind.TransactOpts) (common.Hash, error) {
				sendCalled = true
				return common.Hash{}, nil
			})
		if sent || !errors.Is(err, estErr) || !strings.Contains(err.Error(), "could not estimate the gas to stake validator") {
			t.Fatalf("Transact = (%v, %v), want wrapped estimate error", sent, err)
		}
		if policyCalled || sendCalled {
			t.Fatal("policy/send should not run after estimate error")
		}
	})

	t.Run("gas policy declined returns false with nil error and skips send", func(t *testing.T) {
		sendCalled := false
		s := Services{
			Cfg:    cfg,
			Wallet: stubWallet{opts: &bind.TransactOpts{}},
			Gas: stubGasPolicy{apply: func(*bind.TransactOpts, gaslimit.Limits, *log.ColorLogger) (bool, error) {
				return false, nil
			}},
		}
		sent, err := s.Transact(&logger, "distribute minipool",
			func(*bind.TransactOpts) (gaslimit.Limits, error) { return expectedLimits, nil },
			func(*bind.TransactOpts) (common.Hash, error) {
				sendCalled = true
				return common.Hash{}, nil
			})
		if sent || err != nil {
			t.Fatalf("Transact = (%v, %v), want (false, nil)", sent, err)
		}
		if sendCalled {
			t.Fatal("send should not run when gas policy declines")
		}
	})

	t.Run("gas policy error returns false and skips send", func(t *testing.T) {
		policyErr := errors.New("oracle down")
		sendCalled := false
		s := Services{
			Cfg:    cfg,
			Wallet: stubWallet{opts: &bind.TransactOpts{}},
			Gas: stubGasPolicy{apply: func(*bind.TransactOpts, gaslimit.Limits, *log.ColorLogger) (bool, error) {
				return false, policyErr
			}},
		}
		sent, err := s.Transact(&logger, "distribute minipool",
			func(*bind.TransactOpts) (gaslimit.Limits, error) { return expectedLimits, nil },
			func(*bind.TransactOpts) (common.Hash, error) {
				sendCalled = true
				return common.Hash{}, nil
			})
		if sent || !errors.Is(err, policyErr) {
			t.Fatalf("Transact = (%v, %v), want (false, %v)", sent, err, policyErr)
		}
		if sendCalled {
			t.Fatal("send should not run on gas policy error")
		}
	})

	t.Run("send error wraps description", func(t *testing.T) {
		sendErr := errors.New("nonce too low")
		s := Services{
			Cfg:    cfg,
			Wallet: stubWallet{opts: &bind.TransactOpts{}},
			Gas: stubGasPolicy{apply: func(*bind.TransactOpts, gaslimit.Limits, *log.ColorLogger) (bool, error) {
				return true, nil
			}},
		}
		sent, err := s.Transact(&logger, "submit balances",
			func(*bind.TransactOpts) (gaslimit.Limits, error) { return expectedLimits, nil },
			func(*bind.TransactOpts) (common.Hash, error) { return common.Hash{}, sendErr })
		if sent || !errors.Is(err, sendErr) || !strings.Contains(err.Error(), "could not submit balances") {
			t.Fatalf("Transact = (%v, %v), want wrapped send error", sent, err)
		}
	})

	t.Run("success propagates opts mutations and waits for receipt", func(t *testing.T) {
		feeCap := big.NewInt(20_000_000_000)
		tipCap := big.NewInt(1_000_000_000)
		value := big.NewInt(12345)

		client := &stubReceiptClient{tx: tx, status: types.ReceiptStatusSuccessful}
		s := Services{
			Cfg:    cfg,
			Wallet: stubWallet{opts: &bind.TransactOpts{}},
			RP:     &rocketpool.RocketPool{Client: client},
			Gas: stubGasPolicy{apply: func(opts *bind.TransactOpts, limits gaslimit.Limits, _ *log.ColorLogger) (bool, error) {
				if limits != expectedLimits {
					t.Fatalf("Apply limits = %+v, want %+v", limits, expectedLimits)
				}
				opts.GasFeeCap = feeCap
				opts.GasTipCap = tipCap
				opts.GasLimit = limits.Safe
				return true, nil
			}},
		}

		var sentOpts bind.TransactOpts
		sent, err := s.Transact(&logger, "force exit",
			func(opts *bind.TransactOpts) (gaslimit.Limits, error) {
				opts.Value = value
				return expectedLimits, nil
			},
			func(opts *bind.TransactOpts) (common.Hash, error) {
				sentOpts = *opts
				return tx.Hash(), nil
			})
		if !sent || err != nil {
			t.Fatalf("Transact = (%v, %v), want (true, nil)", sent, err)
		}
		if sentOpts.Value == nil || sentOpts.Value.Cmp(value) != 0 {
			t.Fatalf("send opts.Value = %v, want %v", sentOpts.Value, value)
		}
		if sentOpts.GasFeeCap.Cmp(feeCap) != 0 || sentOpts.GasTipCap.Cmp(tipCap) != 0 || sentOpts.GasLimit != expectedLimits.Safe {
			t.Fatalf("send gas opts = %v / %v / %d", sentOpts.GasFeeCap, sentOpts.GasTipCap, sentOpts.GasLimit)
		}
	})

	t.Run("reverted receipt reports sent true with error", func(t *testing.T) {
		client := &stubReceiptClient{tx: tx, status: types.ReceiptStatusFailed}
		s := Services{
			Cfg:    cfg,
			Wallet: stubWallet{opts: &bind.TransactOpts{}},
			RP:     &rocketpool.RocketPool{Client: client},
			Gas: stubGasPolicy{apply: func(*bind.TransactOpts, gaslimit.Limits, *log.ColorLogger) (bool, error) {
				return true, nil
			}},
		}
		sent, err := s.Transact(&logger, "submit price",
			func(*bind.TransactOpts) (gaslimit.Limits, error) { return expectedLimits, nil },
			func(*bind.TransactOpts) (common.Hash, error) { return tx.Hash(), nil })
		if !sent || err == nil {
			t.Fatalf("Transact = (%v, %v), want (true, non-nil error)", sent, err)
		}
	})
}

func TestTxHash(t *testing.T) {
	tx := types.NewTx(&types.DynamicFeeTx{Nonce: 7, Gas: 21000})
	hash, err := TxHash(tx, nil)
	if err != nil || hash != tx.Hash() {
		t.Fatalf("TxHash(tx, nil) = (%s, %v), want (%s, nil)", hash, err, tx.Hash())
	}

	wantErr := errors.New("send failed")
	hash, err = TxHash(nil, wantErr)
	if !errors.Is(err, wantErr) || hash != (common.Hash{}) {
		t.Fatalf("TxHash(nil, err) = (%s, %v), want (zero, %v)", hash, err, wantErr)
	}
}
