package node

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"
	"github.com/rocket-pool/smartnode/shared/services/apitoken"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

func TestSmoothingPoolMasqueradeLeavesFeeRecipientUnchanged(t *testing.T) {
	dir := t.TempDir()
	cfg, err := config.NewRocketPoolConfig(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Smartnode.DataPath.Value = dir
	if err := cfg.Save(dir, "settings.yml"); err != nil {
		t.Fatal(err)
	}
	path := cfg.Smartnode.GetGlobalFeeRecipientFilePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	original := "FEE_RECIPIENT=0x1111111111111111111111111111111111111111"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	token, err := apitoken.Generate()
	if err != nil {
		t.Fatal(err)
	}
	command := &cli.Command{
		Flags: []cli.Flag{&cli.StringFlag{Name: "settings", Value: filepath.Join(dir, "settings.yml")}},
		Action: func(_ context.Context, c *cli.Command) error {
			router := snroute.NewRouter(c, []apitoken.Record{{Token: token, Scope: apitoken.ScopeWrite}}, false)
			RegisterRoutes(router)
			for _, observe := range []bool{false, true} {
				am := wallet.NewAddressManager(cfg.Smartnode.GetNodeAddressPath())
				if err := am.SetAndSaveAddress(common.HexToAddress("0x2222222222222222222222222222222222222222"), observe); err != nil {
					t.Fatal(err)
				}
				for _, status := range []string{"true", "false"} {
					req := httptest.NewRequest(http.MethodPost, "/api/node/set-smoothing-pool-status", strings.NewReader("status="+status))
					req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
					req.Header.Set("Authorization", "Bearer "+token.String())
					rec := httptest.NewRecorder()
					router.ServeHTTP(rec, req)
					var response struct{ Error string }
					if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
						t.Fatal(err)
					}
					if response.Error != wallet.ErrIsMasquerading.Error() {
						t.Fatalf("observe=%v status=%s: expected rejection before accessing clients, got %s", observe, status, rec.Body.String())
					}
					contents, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if string(contents) != original {
						t.Fatalf("observe=%v status=%s: fee recipient changed", observe, status)
					}
				}
			}
			return nil
		},
	}
	if err := command.Run(context.Background(), []string{"test"}); err != nil {
		t.Fatal(err)
	}
}

type testKeymanager struct {
	lock      sync.Mutex
	overrides map[string]string
	failPost  bool
}

func (k *testKeymanager) start(t *testing.T, cfg *config.RocketPoolConfig, writeToken bool) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /eth/v1/validator/{pubkey}/feerecipient", func(w http.ResponseWriter, r *http.Request) {
		pubkey := r.PathValue("pubkey")
		k.lock.Lock()
		addr := k.overrides[pubkey]
		k.lock.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"pubkey": pubkey, "ethaddress": addr}})
	})
	mux.HandleFunc("POST /eth/v1/validator/{pubkey}/feerecipient", func(w http.ResponseWriter, r *http.Request) {
		k.lock.Lock()
		defer k.lock.Unlock()
		if k.failPost {
			http.Error(w, `{"message":"keymanager unavailable"}`, http.StatusInternalServerError)
			return
		}
		var body struct {
			Ethaddress string `json:"ethaddress"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		k.overrides[r.PathValue("pubkey")] = body.Ethaddress
		w.WriteHeader(http.StatusAccepted)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	u, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.ParseUint(u.Port(), 10, 16)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConsensusClientMode.Value = cfgtypes.Mode_Local
	cfg.ConsensusCommon.KeymanagerApiPort.Value = uint16(port)
	if writeToken {
		if err := os.WriteFile(cfg.Smartnode.GetKeymanagerTokenFilePath(), []byte("token"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func (k *testKeymanager) recipient(pubkey string) common.Address {
	k.lock.Lock()
	defer k.lock.Unlock()
	return common.HexToAddress(k.overrides[pubkey])
}

func TestUpdateFeeRecipientsForSmoothingPoolJoin(t *testing.T) {
	distributor := common.HexToAddress("0x2222222222222222222222222222222222222222")
	megapoolAddr := common.HexToAddress("0x3333333333333333333333333333333333333333")
	smoothingPool := common.HexToAddress("0x4444444444444444444444444444444444444444")
	pubkey := types.ValidatorPubkey{2}
	pubkeyHex := "0x" + pubkey.Hex()

	newCfg := func(t *testing.T) *config.RocketPoolConfig {
		t.Helper()
		dir := t.TempDir()
		cfg, err := config.NewRocketPoolConfig(dir, true)
		if err != nil {
			t.Fatal(err)
		}
		cfg.Smartnode.DataPath.Value = dir
		if err := os.MkdirAll(filepath.Dir(cfg.Smartnode.GetGlobalFeeRecipientFilePath()), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := rocketpool.UpdateGlobalFeeRecipientFile(distributor, cfg); err != nil {
			t.Fatal(err)
		}
		return cfg
	}

	t.Run("updates megapool overrides, global file, and restarts VC", func(t *testing.T) {
		cfg := newCfg(t)
		km := &testKeymanager{overrides: map[string]string{pubkeyHex: megapoolAddr.Hex()}}
		km.start(t, cfg, true)

		restarts := 0
		err := updateFeeRecipientsForSmoothingPoolJoin(cfg, smoothingPool, distributor, megapoolAddr, []types.ValidatorPubkey{pubkey}, func() error {
			restarts++
			if got := km.recipient(pubkeyHex); got != smoothingPool {
				t.Fatalf("megapool override during restart = %s, want %s", got.Hex(), smoothingPool.Hex())
			}
			return nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if restarts != 1 {
			t.Fatalf("restarts = %d, want 1", restarts)
		}
		_, correct, err := rocketpool.CheckFeeRecipientFile(smoothingPool, cfg)
		if err != nil || !correct {
			t.Fatalf("global fee recipient file not updated to smoothing pool (correct=%v, err=%v)", correct, err)
		}
	})

	t.Run("missing keymanager token fails closed for hybrid nodes", func(t *testing.T) {
		cfg := newCfg(t)
		km := &testKeymanager{overrides: map[string]string{pubkeyHex: megapoolAddr.Hex()}}
		km.start(t, cfg, false)

		restarts := 0
		err := updateFeeRecipientsForSmoothingPoolJoin(cfg, smoothingPool, distributor, megapoolAddr, []types.ValidatorPubkey{pubkey}, func() error {
			restarts++
			return nil
		})
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("error = %v, want fs.ErrNotExist", err)
		}
		if restarts != 0 {
			t.Fatalf("restarts = %d, want 0", restarts)
		}
		_, correct, err := rocketpool.CheckFeeRecipientFile(distributor, cfg)
		if err != nil || !correct {
			t.Fatalf("global fee recipient file changed unexpectedly (correct=%v, err=%v)", correct, err)
		}
	})

	t.Run("no megapool pubkeys succeeds without keymanager token", func(t *testing.T) {
		cfg := newCfg(t)
		restarts := 0
		err := updateFeeRecipientsForSmoothingPoolJoin(cfg, smoothingPool, distributor, common.Address{}, nil, func() error {
			restarts++
			return nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if restarts != 1 {
			t.Fatalf("restarts = %d, want 1", restarts)
		}
	})

	t.Run("global file write failure rolls back megapool overrides", func(t *testing.T) {
		cfg := newCfg(t)
		km := &testKeymanager{overrides: map[string]string{pubkeyHex: megapoolAddr.Hex()}}
		km.start(t, cfg, true)

		// Replace the global fee recipient file with a directory so os.WriteFile fails
		globalPath := cfg.Smartnode.GetGlobalFeeRecipientFilePath()
		if err := os.Remove(globalPath); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(globalPath, 0o700); err != nil {
			t.Fatal(err)
		}

		restarts := 0
		err := updateFeeRecipientsForSmoothingPoolJoin(cfg, smoothingPool, distributor, megapoolAddr, []types.ValidatorPubkey{pubkey}, func() error {
			restarts++
			return nil
		})
		if err == nil {
			t.Fatal("expected error when writing global fee recipient file fails")
		}
		if restarts != 0 {
			t.Fatalf("restarts = %d, want 0", restarts)
		}
		if got := km.recipient(pubkeyHex); got != megapoolAddr {
			t.Fatalf("megapool override = %s, want rolled back to %s", got.Hex(), megapoolAddr.Hex())
		}
	})

	t.Run("restart failure rolls back both global and megapool fee recipients", func(t *testing.T) {
		cfg := newCfg(t)
		km := &testKeymanager{overrides: map[string]string{pubkeyHex: megapoolAddr.Hex()}}
		km.start(t, cfg, true)

		restarts := 0
		err := updateFeeRecipientsForSmoothingPoolJoin(cfg, smoothingPool, distributor, megapoolAddr, []types.ValidatorPubkey{pubkey}, func() error {
			restarts++
			return errors.New("restart failed")
		})
		if err == nil {
			t.Fatal("expected error on restart failure")
		}
		if strings.Contains(err.Error(), "***WARNING***") {
			t.Fatalf("unexpected warning when rollback succeeded: %v", err)
		}
		if restarts != 2 {
			t.Fatalf("restarts = %d, want 2 (initial + rollback)", restarts)
		}
		_, correct, err := rocketpool.CheckFeeRecipientFile(distributor, cfg)
		if err != nil || !correct {
			t.Fatalf("global fee recipient file not rolled back to distributor (correct=%v, err=%v)", correct, err)
		}
		if got := km.recipient(pubkeyHex); got != megapoolAddr {
			t.Fatalf("megapool override = %s, want rolled back to %s", got.Hex(), megapoolAddr.Hex())
		}
	})

	t.Run("restart failure warns if megapool rollback fails", func(t *testing.T) {
		cfg := newCfg(t)
		km := &testKeymanager{overrides: map[string]string{pubkeyHex: megapoolAddr.Hex()}}
		km.start(t, cfg, true)

		err := updateFeeRecipientsForSmoothingPoolJoin(cfg, smoothingPool, distributor, megapoolAddr, []types.ValidatorPubkey{pubkey}, func() error {
			km.lock.Lock()
			km.failPost = true
			km.lock.Unlock()
			return errors.New("restart failed")
		})
		if err == nil || !strings.Contains(err.Error(), "***WARNING***") {
			t.Fatalf("error = %v, want ***WARNING***", err)
		}
		_, correct, checkErr := rocketpool.CheckFeeRecipientFile(distributor, cfg)
		if checkErr != nil || !correct {
			t.Fatalf("global fee recipient file not rolled back to distributor (correct=%v, err=%v)", correct, checkErr)
		}
		if got := km.recipient(pubkeyHex); got != smoothingPool {
			t.Fatalf("megapool override = %s, want unchanged %s", got.Hex(), smoothingPool.Hex())
		}
	})
}

func TestFilterNonZeroPubkeys(t *testing.T) {
	k1 := types.ValidatorPubkey{1}
	k2 := types.ValidatorPubkey{2}
	got := filterNonZeroPubkeys([]types.ValidatorPubkey{{}, k1, {}, k2, {}})
	if len(got) != 2 || got[0] != k1 || got[1] != k2 {
		t.Fatalf("filterNonZeroPubkeys = %v, want [%v %v]", got, k1, k2)
	}
	if empty := filterNonZeroPubkeys([]types.ValidatorPubkey{{}}); len(empty) != 0 {
		t.Fatalf("filterNonZeroPubkeys(all zero) = %v, want empty", empty)
	}
}
