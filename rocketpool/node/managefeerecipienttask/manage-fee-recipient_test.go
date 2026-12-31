package managefeerecipienttask

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	rptask "github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/types"
	rpstate "github.com/rocket-pool/smartnode/bindings/utils/state"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rpsvc "github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/services/state"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

type feeRecipientTestWallet struct {
	wallet.Wallet
	address      common.Address
	masquerading bool
}

func (w feeRecipientTestWallet) IsNodeMasquerading() bool { return w.masquerading }
func (w feeRecipientTestWallet) GetNodeAccount() (accounts.Account, error) {
	return accounts.Account{Address: w.address}, nil
}

type feeRecipientTestState struct {
	state.NetworkStateProvider
	requested common.Address
	snapshot  *state.NetworkStateIndex
	err       error
}

func (s *feeRecipientTestState) GetHeadStateForNode(address common.Address) (*state.NetworkStateIndex, error) {
	s.requested = address
	return s.snapshot, s.err
}

type feeRecipientTestBeacon struct {
	beacon.Client
	finalizedEpoch uint64
}

func (b feeRecipientTestBeacon) GetBeaconHead() (beacon.BeaconHead, error) {
	return beacon.BeaconHead{FinalizedEpoch: b.finalizedEpoch}, nil
}

func TestManageFeeRecipientUsesRealWalletWhileObserving(t *testing.T) {
	realAddress := common.HexToAddress("0x1111111111111111111111111111111111111111")
	observedAddress := common.HexToAddress("0x2222222222222222222222222222222222222222")
	realRecipient := common.HexToAddress("0x3333333333333333333333333333333333333333")
	observedRecipient := common.HexToAddress("0x4444444444444444444444444444444444444444")
	for _, tt := range []struct {
		name                                  string
		masquerading, missingReal, fetchError bool
	}{
		{name: "real wallet state is fetched"},
		{name: "unregistered real wallet leaves recipient unchanged", missingReal: true},
		{name: "state failure leaves recipient unchanged", fetchError: true},
		{name: "masqueraded wallet is rejected", masquerading: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg, err := config.NewRocketPoolConfig(dir, true)
			if err != nil {
				t.Fatal(err)
			}
			cfg.Smartnode.DataPath.Value = dir
			am := wallet.NewAddressManager(cfg.Smartnode.GetNodeAddressPath())
			if err := am.SetAndSaveAddress(observedAddress, true); err != nil {
				t.Fatal(err)
			}
			path := cfg.Smartnode.GetGlobalFeeRecipientFilePath()
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := rpsvc.UpdateGlobalFeeRecipientFile(realRecipient, cfg); err != nil {
				t.Fatal(err)
			}
			original, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			observedNode := &rpstate.NativeNodeDetails{NodeAddress: observedAddress, FeeDistributorAddress: observedRecipient, MinipoolCount: big.NewInt(1), SmoothingPoolRegistrationChanged: new(big.Int)}
			observedState := &state.NetworkStateIndex{NetworkState: &state.NetworkState{NetworkDetails: &rpstate.NetworkDetails{}}, NodeDetailsByAddress: map[common.Address]*rpstate.NativeNodeDetails{observedAddress: observedNode}}
			realState := &state.NetworkStateIndex{NetworkState: observedState.NetworkState, NodeDetailsByAddress: map[common.Address]*rpstate.NativeNodeDetails{observedAddress: observedNode}}
			if !tt.missingReal {
				realState.NodeDetailsByAddress[realAddress] = &rpstate.NativeNodeDetails{NodeAddress: realAddress, FeeDistributorAddress: realRecipient, MinipoolCount: big.NewInt(1), SmoothingPoolRegistrationChanged: new(big.Int)}
			}
			provider := &feeRecipientTestState{snapshot: realState}
			if tt.fetchError {
				provider.err = errors.New("state unavailable")
			}
			command := &cli.Command{
				Flags: []cli.Flag{&cli.StringFlag{Name: "network-state", Value: "test-snapshot"}},
				Action: func(_ context.Context, c *cli.Command) error {
					task := &Task{Services: rptask.Services{Cfg: cfg, Wallet: feeRecipientTestWallet{address: realAddress, masquerading: tt.masquerading}, BC: feeRecipientTestBeacon{}, Cmd: c}, stateManager: provider}
					err := task.Run(observedState)
					wantError := tt.masquerading || tt.missingReal || tt.fetchError
					if (err != nil) != wantError {
						t.Fatalf("run error = %v, want error = %v", err, wantError)
					}
					if tt.masquerading && !errors.Is(err, wallet.ErrIsMasquerading) {
						t.Fatalf("expected masquerade rejection, got %v", err)
					}
					return nil
				},
			}
			if err := command.Run(context.Background(), []string{"test"}); err != nil {
				t.Fatal(err)
			}
			if !tt.masquerading && provider.requested != realAddress {
				t.Fatalf("fetched state for %s instead of real wallet", provider.requested)
			}
			contents, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(contents) != string(original) {
				t.Fatal("fee recipient changed while observing")
			}
		})
	}
}

// keymanagerTestServer stands in for a validator client: an override beats the global
// fee recipient until it is replaced, whatever happens to the global one.
type keymanagerTestServer struct {
	lock      sync.Mutex
	loaded    map[string]bool
	overrides map[string]string
	global    common.Address
	onRequest func(method, pubkey string)
}

func (s *keymanagerTestServer) recipient(pubkey string) string {
	s.lock.Lock()
	defer s.lock.Unlock()
	if override, exists := s.overrides[pubkey]; exists {
		return override
	}
	return s.global.Hex()
}

func (s *keymanagerTestServer) start(t *testing.T, cfg *config.RocketPoolConfig) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /eth/v1/validator/{pubkey}/feerecipient", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token" {
			http.Error(w, `{"message":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		pubkey := r.PathValue("pubkey")
		if s.onRequest != nil {
			s.onRequest(http.MethodGet, pubkey)
		}
		if !s.loaded[pubkey] {
			http.Error(w, `{"message":"validator not found"}`, http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"pubkey": pubkey, "ethaddress": s.recipient(pubkey)}})
	})
	mux.HandleFunc("POST /eth/v1/validator/{pubkey}/feerecipient", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token" {
			http.Error(w, `{"message":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		pubkey := r.PathValue("pubkey")
		if s.onRequest != nil {
			s.onRequest(http.MethodPost, pubkey)
		}
		if !s.loaded[pubkey] {
			http.Error(w, `{"message":"validator not found"}`, http.StatusNotFound)
			return
		}
		var body struct {
			Ethaddress string `json:"ethaddress"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		s.lock.Lock()
		defer s.lock.Unlock()
		s.overrides[pubkey] = body.Ethaddress
		w.WriteHeader(http.StatusAccepted)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	serverURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.ParseUint(serverURL.Port(), 10, 16)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConsensusClientMode.Value = cfgtypes.Mode_Local
	cfg.ConsensusCommon.KeymanagerApiPort.Value = uint16(port)
	tokenPath := cfg.Smartnode.GetKeymanagerTokenFilePath()
	if err := os.WriteFile(tokenPath, []byte("token"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestMegapoolFeeRecipientFollowsSmoothingPool(t *testing.T) {
	nodeAddress := common.HexToAddress("0x1111111111111111111111111111111111111111")
	distributor := common.HexToAddress("0x2222222222222222222222222222222222222222")
	megapool := common.HexToAddress("0x3333333333333333333333333333333333333333")
	smoothingPool := common.HexToAddress("0x4444444444444444444444444444444444444444")
	notLoaded, loaded := types.ValidatorPubkey{1}, types.ValidatorPubkey{2}
	loadedHex := "0x" + loaded.Hex()

	dir := t.TempDir()
	cfg, err := config.NewRocketPoolConfig(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Smartnode.DataPath.Value = dir
	if err := os.MkdirAll(filepath.Dir(cfg.Smartnode.GetGlobalFeeRecipientFilePath()), 0o700); err != nil {
		t.Fatal(err)
	}
	vc := &keymanagerTestServer{loaded: map[string]bool{loadedHex: true}, overrides: map[string]string{}}
	vc.start(t, cfg)

	beaconConfig := beacon.Eth2Config{GenesisTime: 1_000, SecondsPerEpoch: 384}
	changed := time.Unix(1_000+384*100, 0)
	for _, step := range []struct {
		name             string
		inSmoothingPool  bool
		finalizedEpoch   uint64
		global, megapool common.Address
		seedOverride     *common.Address
		noMinipools      bool
	}{
		{name: "never joined", inSmoothingPool: false, finalizedEpoch: 102, global: distributor, megapool: megapool},
		{name: "joined", inSmoothingPool: true, finalizedEpoch: 102, global: smoothingPool, megapool: smoothingPool},
		{name: "opted out, cooling down", inSmoothingPool: false, finalizedEpoch: 100, global: smoothingPool, megapool: smoothingPool},
		{name: "opted out, cooling down recovers stale megapool override", inSmoothingPool: false, finalizedEpoch: 100, global: smoothingPool, megapool: smoothingPool, seedOverride: &megapool},
		{name: "opted out", inSmoothingPool: false, finalizedEpoch: 101, global: distributor, megapool: megapool},
		// The validator client keeps the overrides after the last minipool is closed
		{name: "last minipool closed", inSmoothingPool: false, finalizedEpoch: 101, global: megapool, megapool: megapool, noMinipools: true},
		{name: "joined without minipools", inSmoothingPool: true, finalizedEpoch: 102, global: smoothingPool, megapool: smoothingPool, noMinipools: true},
		{name: "opted out without minipools, cooling down", inSmoothingPool: false, finalizedEpoch: 100, global: smoothingPool, megapool: smoothingPool, noMinipools: true},
		{name: "opted out without minipools", inSmoothingPool: false, finalizedEpoch: 101, global: megapool, megapool: megapool, noMinipools: true},
	} {
		// The global fee recipient is already up to date, so the validator client isn't restarted
		if err := rpsvc.UpdateGlobalFeeRecipientFile(step.global, cfg); err != nil {
			t.Fatal(err)
		}
		vc.lock.Lock()
		vc.global = step.global
		if step.seedOverride != nil {
			vc.overrides[loadedHex] = step.seedOverride.Hex()
		}
		vc.lock.Unlock()
		minipoolCount := big.NewInt(1)
		if step.noMinipools {
			minipoolCount = big.NewInt(0)
		}
		snapshot := &state.NetworkStateIndex{
			NetworkState: &state.NetworkState{
				BeaconConfig:   beaconConfig,
				NetworkDetails: &rpstate.NetworkDetails{SmoothingPoolAddress: smoothingPool},
			},
			NodeDetailsByAddress: map[common.Address]*rpstate.NativeNodeDetails{nodeAddress: {
				NodeAddress:                      nodeAddress,
				FeeDistributorAddress:            distributor,
				MegapoolAddress:                  megapool,
				MegapoolValidatorCount:           2,
				MinipoolCount:                    minipoolCount,
				SmoothingPoolRegistrationState:   step.inSmoothingPool,
				SmoothingPoolRegistrationChanged: big.NewInt(changed.Unix()),
			}},
			MegapoolToPubkeysMap: map[common.Address][]types.ValidatorPubkey{megapool: {notLoaded, loaded}},
		}
		task := &Task{Services: rptask.Services{
			Cfg:    cfg,
			Wallet: feeRecipientTestWallet{address: nodeAddress},
			BC:     feeRecipientTestBeacon{finalizedEpoch: step.finalizedEpoch},
		}}
		if err := task.Run(snapshot); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if got := vc.recipient(loadedHex); common.HexToAddress(got) != step.megapool {
			t.Fatalf("%s: megapool validator proposes to %s, want %s", step.name, got, step.megapool.Hex())
		}
	}
}

func TestManageFeeRecipientUpdatesPerKeyBeforeRestart(t *testing.T) {
	nodeAddress := common.HexToAddress("0x1111111111111111111111111111111111111111")
	distributor := common.HexToAddress("0x2222222222222222222222222222222222222222")
	megapool := common.HexToAddress("0x3333333333333333333333333333333333333333")
	smoothingPool := common.HexToAddress("0x4444444444444444444444444444444444444444")
	loaded := types.ValidatorPubkey{2}
	loadedHex := "0x" + loaded.Hex()

	for _, tt := range []struct {
		name           string
		initialFile    bool
		wantBeforeRest bool
	}{
		{name: "existing global file updates per-key before restart", initialFile: true, wantBeforeRest: true},
		{name: "missing global file updates per-key after restart", initialFile: false, wantBeforeRest: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg, err := config.NewRocketPoolConfig(dir, true)
			if err != nil {
				t.Fatal(err)
			}
			cfg.Smartnode.DataPath.Value = dir
			if err := os.MkdirAll(filepath.Dir(cfg.Smartnode.GetGlobalFeeRecipientFilePath()), 0o700); err != nil {
				t.Fatal(err)
			}
			if tt.initialFile {
				if err := rpsvc.UpdateGlobalFeeRecipientFile(distributor, cfg); err != nil {
					t.Fatal(err)
				}
			}

			marker := filepath.Join(dir, "restarted")
			restartScript := filepath.Join(dir, "restart.sh")
			if err := os.WriteFile(restartScript, []byte("#!/bin/sh\ntouch \""+marker+"\"\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			cfg.Native.ValidatorRestartCommand.Value = restartScript

			var sawRequestAfterRestart bool
			var sawRequestBeforeRestart bool
			var mu sync.Mutex
			vc := &keymanagerTestServer{
				loaded:    map[string]bool{loadedHex: true},
				overrides: map[string]string{loadedHex: megapool.Hex()},
				global:    distributor,
				onRequest: func(_, _ string) {
					_, statErr := os.Stat(marker)
					mu.Lock()
					defer mu.Unlock()
					if statErr == nil {
						sawRequestAfterRestart = true
					} else {
						sawRequestBeforeRestart = true
					}
				},
			}
			vc.start(t, cfg)

			snapshot := &state.NetworkStateIndex{
				NetworkState: &state.NetworkState{
					NetworkDetails: &rpstate.NetworkDetails{SmoothingPoolAddress: smoothingPool},
				},
				NodeDetailsByAddress: map[common.Address]*rpstate.NativeNodeDetails{nodeAddress: {
					NodeAddress:                      nodeAddress,
					FeeDistributorAddress:            distributor,
					MegapoolAddress:                  megapool,
					MegapoolValidatorCount:           1,
					MinipoolCount:                    big.NewInt(1),
					SmoothingPoolRegistrationState:   true,
					SmoothingPoolRegistrationChanged: big.NewInt(0),
				}},
				MegapoolToPubkeysMap: map[common.Address][]types.ValidatorPubkey{megapool: {loaded}},
			}
			task := &Task{Services: rptask.Services{
				Cfg:    cfg,
				Wallet: feeRecipientTestWallet{address: nodeAddress},
				BC:     feeRecipientTestBeacon{},
			}}
			if err := task.Run(snapshot); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if _, err := os.Stat(marker); err != nil {
				t.Fatalf("expected validator restart to run: %v", err)
			}
			if got := vc.recipient(loadedHex); common.HexToAddress(got) != smoothingPool {
				t.Fatalf("megapool override = %s, want %s", got, smoothingPool.Hex())
			}
			_, correct, err := rpsvc.CheckFeeRecipientFile(smoothingPool, cfg)
			if err != nil || !correct {
				t.Fatalf("global fee recipient file not updated to smoothing pool (correct=%v, err=%v)", correct, err)
			}
			if tt.wantBeforeRest && (sawRequestAfterRestart || !sawRequestBeforeRestart) {
				t.Fatalf("expected keymanager requests before restart only (before=%v, after=%v)", sawRequestBeforeRestart, sawRequestAfterRestart)
			}
			if !tt.wantBeforeRest && (!sawRequestAfterRestart || sawRequestBeforeRestart) {
				t.Fatalf("expected keymanager requests after restart only (before=%v, after=%v)", sawRequestBeforeRestart, sawRequestAfterRestart)
			}
		})
	}
}

func TestManageFeeRecipientWithoutMinipoolsNeedsNoKeymanagerToken(t *testing.T) {
	nodeAddress := common.HexToAddress("0x1111111111111111111111111111111111111111")
	megapool := common.HexToAddress("0x3333333333333333333333333333333333333333")
	dir := t.TempDir()
	cfg, err := config.NewRocketPoolConfig(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Smartnode.DataPath.Value = dir
	if err := os.MkdirAll(filepath.Dir(cfg.Smartnode.GetGlobalFeeRecipientFilePath()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := rpsvc.UpdateGlobalFeeRecipientFile(megapool, cfg); err != nil {
		t.Fatal(err)
	}
	snapshot := &state.NetworkStateIndex{
		NetworkState: &state.NetworkState{NetworkDetails: &rpstate.NetworkDetails{}},
		NodeDetailsByAddress: map[common.Address]*rpstate.NativeNodeDetails{nodeAddress: {
			NodeAddress:                      nodeAddress,
			MegapoolAddress:                  megapool,
			MegapoolValidatorCount:           1,
			MinipoolCount:                    big.NewInt(0),
			SmoothingPoolRegistrationChanged: big.NewInt(0),
		}},
		MegapoolToPubkeysMap: map[common.Address][]types.ValidatorPubkey{megapool: {{2}}},
	}
	task := &Task{Services: rptask.Services{
		Cfg:    cfg,
		Wallet: feeRecipientTestWallet{address: nodeAddress},
		BC:     feeRecipientTestBeacon{},
	}}
	if err := task.Run(snapshot); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
