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
		pubkey := r.PathValue("pubkey")
		if !s.loaded[pubkey] {
			http.Error(w, `{"message":"validator not found"}`, http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"pubkey": pubkey, "ethaddress": s.recipient(pubkey)}})
	})
	mux.HandleFunc("POST /eth/v1/validator/{pubkey}/feerecipient", func(w http.ResponseWriter, r *http.Request) {
		pubkey := r.PathValue("pubkey")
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
	}{
		{"never joined", false, 102, distributor, megapool},
		{"joined", true, 102, smoothingPool, smoothingPool},
		{"opted out, cooling down", false, 100, smoothingPool, smoothingPool},
		{"opted out", false, 101, distributor, megapool},
	} {
		// The global fee recipient is already up to date, so the validator client isn't restarted
		if err := rpsvc.UpdateGlobalFeeRecipientFile(step.global, cfg); err != nil {
			t.Fatal(err)
		}
		vc.global = step.global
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
				MinipoolCount:                    big.NewInt(1),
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
