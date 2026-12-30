package wallet

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	eth2types "github.com/wealdtech/go-eth2-types/v2"
	eth2ks "github.com/wealdtech/go-eth2-wallet-encryptor-keystorev4"
	"gopkg.in/yaml.v2"

	"github.com/rocket-pool/smartnode/bindings/types"
	hexutils "github.com/rocket-pool/smartnode/shared/hex"
	"github.com/rocket-pool/smartnode/shared/services/beacon"
	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/wallet"
	"github.com/rocket-pool/smartnode/shared/types/api"
)

type spyRecoveryWallet struct {
	wallet.Wallet
	derivedByIndex map[uint]wallet.ValidatorKey
	getCalls       int
	storedCustom   []wallet.ValidatorKey
	savedDerived   []wallet.ValidatorKey
}

func (w *spyRecoveryWallet) GetValidatorKeys(startIndex uint, length uint) ([]wallet.ValidatorKey, error) {
	w.getCalls++
	out := make([]wallet.ValidatorKey, 0, length)
	for i := startIndex; i < startIndex+length; i++ {
		if k, ok := w.derivedByIndex[i]; ok {
			out = append(out, k)
			continue
		}
		var pk types.ValidatorPubkey
		pk[0] = byte(i >> 8)
		pk[1] = byte(i)
		pk[2] = 0xdd
		out = append(out, wallet.ValidatorKey{
			PublicKey:      pk,
			DerivationPath: fmt.Sprintf("m/12381/3600/%d/0/0", i),
			WalletIndex:    i,
		})
	}
	return out, nil
}

func (w *spyRecoveryWallet) StoreValidatorKey(key *eth2types.BLSPrivateKey, path string) error {
	pubkey := types.BytesToValidatorPubkey(key.PublicKey().Marshal())
	w.storedCustom = append(w.storedCustom, wallet.ValidatorKey{
		PublicKey:      pubkey,
		PrivateKey:     key,
		DerivationPath: path,
	})
	return nil
}

func (w *spyRecoveryWallet) SaveValidatorKey(key wallet.ValidatorKey) error {
	w.savedDerived = append(w.savedDerived, key)
	return nil
}

func newTestBLSKey(t *testing.T) (*eth2types.BLSPrivateKey, types.ValidatorPubkey) {
	t.Helper()
	if err := eth2types.InitBLS(); err != nil {
		t.Fatalf("InitBLS failed: %v", err)
	}
	priv, err := eth2types.GenerateBLSPrivateKey()
	if err != nil {
		t.Fatalf("GenerateBLSPrivateKey failed: %v", err)
	}
	return priv, types.BytesToValidatorPubkey(priv.PublicKey().Marshal())
}

func writeCustomKeystore(t *testing.T, dataDir string, filename string, priv *eth2types.BLSPrivateKey, path string, encryptPassword string, passwords map[string]string) types.ValidatorPubkey {
	t.Helper()

	pubkey := types.BytesToValidatorPubkey(priv.PublicKey().Marshal())
	encryptor := eth2ks.New(eth2ks.WithCipher("pbkdf2"))
	cryptoFields, err := encryptor.Encrypt(priv.Marshal(), encryptPassword)
	if err != nil {
		t.Fatalf("encrypt custom keystore failed: %v", err)
	}

	ks := api.ValidatorKeystore{
		Crypto:  cryptoFields,
		Version: encryptor.Version(),
		UUID:    uuid.New(),
		Path:    path,
		Pubkey:  pubkey,
	}
	raw, err := json.Marshal(ks)
	if err != nil {
		t.Fatalf("marshal custom keystore failed: %v", err)
	}

	customDir := filepath.Join(dataDir, "custom-keys")
	if err := os.MkdirAll(customDir, 0700); err != nil {
		t.Fatalf("mkdir custom-keys failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(customDir, filename), raw, 0600); err != nil {
		t.Fatalf("write custom keystore failed: %v", err)
	}

	if passwords != nil {
		pwBytes, err := yaml.Marshal(passwords)
		if err != nil {
			t.Fatalf("marshal custom-key-passwords failed: %v", err)
		}
		if err := os.WriteFile(filepath.Join(dataDir, "custom-key-passwords"), pwBytes, 0600); err != nil {
			t.Fatalf("write custom-key-passwords failed: %v", err)
		}
	}

	return pubkey
}

func newTestConfig(t *testing.T, dataDir string, isNativeMode bool) *config.RocketPoolConfig {
	t.Helper()
	cfg, err := config.NewRocketPoolConfig(t.TempDir(), isNativeMode)
	if err != nil {
		t.Fatalf("NewRocketPoolConfig failed: %v", err)
	}
	cfg.Smartnode.DataPath.Value = dataDir
	return cfg
}

func pubkeyWithByte(b byte) types.ValidatorPubkey {
	var pk types.ValidatorPubkey
	pk[0] = b
	return pk
}

func TestFilterActiveValidatorPubkeys(t *testing.T) {
	pkNotInMap := pubkeyWithByte(0x01)
	pkNotExists := pubkeyWithByte(0x02)
	pkPendingInit := pubkeyWithByte(0x03)
	pkPendingQueued := pubkeyWithByte(0x04)
	pkActiveOngoing := pubkeyWithByte(0x05)
	pkActiveExiting := pubkeyWithByte(0x06)
	pkActiveSlashed := pubkeyWithByte(0x07)
	pkExitedUnslashed := pubkeyWithByte(0x08)
	pkExitedSlashed := pubkeyWithByte(0x09)
	pkWithdrawalPossible := pubkeyWithByte(0x0a)
	pkWithdrawalDone := pubkeyWithByte(0x0b)

	all := []types.ValidatorPubkey{
		pkNotInMap,
		pkNotExists,
		pkPendingInit,
		pkPendingQueued,
		pkActiveOngoing,
		pkActiveExiting,
		pkActiveSlashed,
		pkExitedUnslashed,
		pkExitedSlashed,
		pkWithdrawalPossible,
		pkWithdrawalDone,
	}

	statuses := map[types.ValidatorPubkey]beacon.ValidatorStatus{
		pkNotExists:          {Exists: false, Status: ""},
		pkPendingInit:        {Exists: true, Status: beacon.ValidatorState_PendingInitialized},
		pkPendingQueued:      {Exists: true, Status: beacon.ValidatorState_PendingQueued},
		pkActiveOngoing:      {Exists: true, Status: beacon.ValidatorState_ActiveOngoing},
		pkActiveExiting:      {Exists: true, Status: beacon.ValidatorState_ActiveExiting},
		pkActiveSlashed:      {Exists: true, Status: beacon.ValidatorState_ActiveSlashed},
		pkExitedUnslashed:    {Exists: true, Status: beacon.ValidatorState_ExitedUnslashed},
		pkExitedSlashed:      {Exists: true, Status: beacon.ValidatorState_ExitedSlashed},
		pkWithdrawalPossible: {Exists: true, Status: beacon.ValidatorState_WithdrawalPossible},
		pkWithdrawalDone:     {Exists: true, Status: beacon.ValidatorState_WithdrawalDone},
	}

	got := filterActiveValidatorPubkeys(all, statuses)
	want := []types.ValidatorPubkey{
		pkNotInMap,
		pkNotExists,
		pkPendingInit,
		pkPendingQueued,
		pkActiveOngoing,
		pkActiveExiting,
		pkActiveSlashed,
	}

	if len(got) != len(want) {
		t.Fatalf("expected %d active pubkeys, got %d: %v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("index %d: want %s, got %s", i, want[i].Hex(), got[i].Hex())
		}
	}
}

func TestMissingKeysErrorUsesHostPathAndListsFoundAndMissing(t *testing.T) {
	hostDataDir := "/home/rp/smartnode-data"
	dockerCfg := newTestConfig(t, hostDataDir, false)

	// Confirm the daemon path is indeed DaemonDataPath in Docker mode so this test
	// catches any regression back to GetCustomKeyPath().
	if got := dockerCfg.Smartnode.GetCustomKeyPath(); !strings.HasPrefix(got, config.DaemonDataPath) {
		t.Fatalf("expected Docker-mode GetCustomKeyPath() to use DaemonDataPath, got %q", got)
	}

	pkDerived := pubkeyWithByte(0x01)
	pkCustom := pubkeyWithByte(0x02)
	pkMissingA := pubkeyWithByte(0x0a)
	pkMissingB := pubkeyWithByte(0xbb)

	res := keyRecoveryResult{
		recovered: []types.ValidatorPubkey{pkDerived, pkCustom},
		derived:   []types.ValidatorPubkey{pkDerived},
		custom:    []types.ValidatorPubkey{pkCustom},
		missing:   []types.ValidatorPubkey{pkMissingA, pkMissingB},
	}

	err := missingKeysError(res, dockerCfg, 2000)
	msg := err.Error()

	for _, want := range []string{
		"2 validator key(s) were not found",
		"so no validator keys were written",
		"Derived validator keys found (1):",
		pkDerived.Hex(),
		"Custom validator keys found (1):",
		pkCustom.Hex(),
		"Missing validator keys (2):",
		pkMissingA.Hex(),
		pkMissingB.Hex(),
		"Did you migrate a solo validator",
		"securely backed up",
		filepath.Join(hostDataDir, "custom-keys"),
		"--allow-partial-recover",
		"rocketpool minipool import-key",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("expected error to contain %q, got:\n%s", want, msg)
		}
	}
	if strings.Contains(msg, config.DaemonDataPath) {
		t.Errorf("error must not expose container-internal DaemonDataPath %q, got:\n%s", config.DaemonDataPath, msg)
	}
	if strings.Contains(msg, "custom-key-passwords") {
		t.Errorf("error must not instruct users to write custom-key-passwords, got:\n%s", msg)
	}

	// Native mode should also point to <DataPath>/custom-keys
	nativeCfg := newTestConfig(t, "/srv/rocketpool/data", true)
	nativeErr := missingKeysError(res, nativeCfg, 2000)
	if !strings.Contains(nativeErr.Error(), "/srv/rocketpool/data/custom-keys") {
		t.Errorf("expected native custom-keys path, got: %s", nativeErr.Error())
	}
}

func TestRecoverPubkeysAllOrNothingOnMissingKey(t *testing.T) {
	resetActiveRecovery()
	dataDir := t.TempDir()
	cfg := newTestConfig(t, dataDir, true)

	customPriv, customPubkey := newTestBLSKey(t)
	passwords := map[string]string{
		strings.ToUpper(hexutils.RemovePrefix(customPubkey.Hex())): "custom-pass",
	}
	writeCustomKeystore(t, dataDir, "custom.json", customPriv, "m/12381/3600/0/0/0", "custom-pass", passwords)

	derivedPrivBefore, derivedPubkeyBefore := newTestBLSKey(t)
	derivedPrivAfter, derivedPubkeyAfter := newTestBLSKey(t)
	_, missingPubkey := newTestBLSKey(t)

	spy := &spyRecoveryWallet{
		derivedByIndex: map[uint]wallet.ValidatorKey{
			2: {
				PublicKey:      derivedPubkeyBefore,
				PrivateKey:     derivedPrivBefore,
				DerivationPath: "m/12381/3600/2/0/0",
				WalletIndex:    2,
			},
			25: {
				PublicKey:      derivedPubkeyAfter,
				PrivateKey:     derivedPrivAfter,
				DerivationPath: "m/12381/3600/25/0/0",
				WalletIndex:    25,
			},
		},
	}

	_, err := recoverPubkeys(cfg, []types.ValidatorPubkey{customPubkey, derivedPubkeyBefore, missingPubkey, derivedPubkeyAfter}, spy, false, false, 40)
	if err == nil {
		t.Fatal("expected error when a validator key cannot be found, got nil")
	}

	msg := err.Error()
	// Error must report BOTH found keys (including subsequent ones past the first bucket) AND missing keys.
	for _, want := range []string{missingPubkey.Hex(), customPubkey.Hex(), derivedPubkeyBefore.Hex(), derivedPubkeyAfter.Hex()} {
		if !strings.Contains(msg, want) {
			t.Errorf("expected error to include pubkey %s, got:\n%s", want, msg)
		}
	}
	if len(spy.storedCustom) != 0 {
		t.Errorf("expected 0 custom keys stored on failed recovery, got %d", len(spy.storedCustom))
	}
	if len(spy.savedDerived) != 0 {
		t.Errorf("expected 0 derived keys saved on failed recovery, got %d", len(spy.savedDerived))
	}
}

func TestRecoverPubkeysAllowPartialRecoversSubsequentKeys(t *testing.T) {
	resetActiveRecovery()
	dataDir := t.TempDir()
	cfg := newTestConfig(t, dataDir, true)

	customPriv, customPubkey := newTestBLSKey(t)
	passwords := map[string]string{
		strings.ToUpper(hexutils.RemovePrefix(customPubkey.Hex())): "custom-pass",
	}
	writeCustomKeystore(t, dataDir, "custom.json", customPriv, "m/12381/3600/0/0/0", "custom-pass", passwords)

	derivedPriv1, derivedPub1 := newTestBLSKey(t)
	derivedPriv2, derivedPub2 := newTestBLSKey(t)
	_, missingSoloPub := newTestBLSKey(t)

	spy := &spyRecoveryWallet{
		derivedByIndex: map[uint]wallet.ValidatorKey{
			3: {
				PublicKey:      derivedPub1,
				PrivateKey:     derivedPriv1,
				DerivationPath: "m/12381/3600/3/0/0",
				WalletIndex:    3,
			},
			27: {
				PublicKey:      derivedPub2,
				PrivateKey:     derivedPriv2,
				DerivationPath: "m/12381/3600/27/0/0",
				WalletIndex:    27,
			},
		},
	}

	res, err := recoverPubkeys(cfg, []types.ValidatorPubkey{derivedPub1, missingSoloPub, customPubkey, derivedPub2}, spy, false, true, 40)
	if err != nil {
		t.Fatalf("expected nil error in allowPartial mode, got: %v", err)
	}

	if len(spy.storedCustom) != 1 || spy.storedCustom[0].PublicKey != customPubkey {
		t.Errorf("expected custom key stored in partial mode, got %+v", spy.storedCustom)
	}
	if len(spy.savedDerived) != 2 {
		t.Fatalf("expected both derived keys (before and after missing key) to be saved, got %d", len(spy.savedDerived))
	}
	if len(res.recovered) != 3 || len(res.derived) != 2 || len(res.custom) != 1 || len(res.missing) != 1 {
		t.Fatalf("unexpected recovery breakdown: recovered=%d derived=%d custom=%d missing=%d",
			len(res.recovered), len(res.derived), len(res.custom), len(res.missing))
	}
	if res.missing[0] != missingSoloPub {
		t.Errorf("expected missing pubkey %s, got %s", missingSoloPub.Hex(), res.missing[0].Hex())
	}
}

func TestRecoverPubkeysTestOnlyReturnsFullBreakdownWithoutWriting(t *testing.T) {
	resetActiveRecovery()
	dataDir := t.TempDir()
	cfg := newTestConfig(t, dataDir, true)

	customPriv, customPubkey := newTestBLSKey(t)
	passwords := map[string]string{
		strings.ToUpper(hexutils.RemovePrefix(customPubkey.Hex())): "custom-pass",
	}
	writeCustomKeystore(t, dataDir, "custom.json", customPriv, "m/12381/3600/0/0/0", "custom-pass", passwords)

	derivedPriv, derivedPubkey := newTestBLSKey(t)
	_, missingPubkey := newTestBLSKey(t)

	spy := &spyRecoveryWallet{
		derivedByIndex: map[uint]wallet.ValidatorKey{
			1: {
				PublicKey:      derivedPubkey,
				PrivateKey:     derivedPriv,
				DerivationPath: "m/12381/3600/1/0/0",
				WalletIndex:    1,
			},
		},
	}

	res, err := recoverPubkeys(cfg, []types.ValidatorPubkey{customPubkey, derivedPubkey, missingPubkey}, spy, true, false, 40)
	if err != nil {
		t.Fatalf("expected nil error in testOnly mode so CLI can render structured breakdown, got: %v", err)
	}
	if len(spy.storedCustom) != 0 || len(spy.savedDerived) != 0 {
		t.Errorf("expected no writes in testOnly mode, got custom=%d derived=%d", len(spy.storedCustom), len(spy.savedDerived))
	}
	if len(res.recovered) != 2 || len(res.derived) != 1 || len(res.custom) != 1 || len(res.missing) != 1 {
		t.Fatalf("unexpected testOnly breakdown: recovered=%d derived=%d custom=%d missing=%d",
			len(res.recovered), len(res.derived), len(res.custom), len(res.missing))
	}
	if res.derived[0] != derivedPubkey || res.custom[0] != customPubkey || res.missing[0] != missingPubkey {
		t.Errorf("unexpected pubkey classification: %+v", res)
	}
}

func TestRecoverPubkeysWritesAllWhenAllFound(t *testing.T) {
	resetActiveRecovery()
	dataDir := t.TempDir()
	cfg := newTestConfig(t, dataDir, true)

	customPriv, customPubkey := newTestBLSKey(t)
	passwords := map[string]string{
		strings.ToUpper(hexutils.RemovePrefix(customPubkey.Hex())): "custom-pass",
	}
	writeCustomKeystore(t, dataDir, "custom.json", customPriv, "m/12381/3600/7/0/0", "custom-pass", passwords)

	derivedPriv0, derivedPubkey0 := newTestBLSKey(t)
	derivedPriv25, derivedPubkey25 := newTestBLSKey(t)

	spy := &spyRecoveryWallet{
		derivedByIndex: map[uint]wallet.ValidatorKey{
			0: {
				PublicKey:      derivedPubkey0,
				PrivateKey:     derivedPriv0,
				DerivationPath: "m/12381/3600/0/0/0",
				WalletIndex:    0,
			},
			25: {
				PublicKey:      derivedPubkey25,
				PrivateKey:     derivedPriv25,
				DerivationPath: "m/12381/3600/25/0/0",
				WalletIndex:    25,
			},
		},
	}

	res, err := recoverPubkeys(cfg, []types.ValidatorPubkey{customPubkey, derivedPubkey0, derivedPubkey25}, spy, false, false, 40)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.recovered) != 3 || len(res.custom) != 1 || len(res.missing) != 0 {
		t.Fatalf("unexpected result counts: recovered=%d custom=%d missing=%d", len(res.recovered), len(res.custom), len(res.missing))
	}

	if len(spy.storedCustom) != 1 || spy.storedCustom[0].PublicKey != customPubkey || spy.storedCustom[0].DerivationPath != "m/12381/3600/7/0/0" {
		t.Errorf("unexpected stored custom keys: %+v", spy.storedCustom)
	}
	if len(spy.savedDerived) != 2 {
		t.Fatalf("expected 2 saved derived keys, got %d", len(spy.savedDerived))
	}
	if spy.savedDerived[0].PublicKey != derivedPubkey0 || spy.savedDerived[0].WalletIndex != 0 {
		t.Errorf("unexpected first derived key: %+v", spy.savedDerived[0])
	}
	if spy.savedDerived[1].PublicKey != derivedPubkey25 || spy.savedDerived[1].WalletIndex != 25 {
		t.Errorf("unexpected second derived key: %+v", spy.savedDerived[1])
	}
}

func TestRecoverPubkeysTestOnlyWritesNothing(t *testing.T) {
	resetActiveRecovery()
	dataDir := t.TempDir()
	cfg := newTestConfig(t, dataDir, true)

	customPriv, customPubkey := newTestBLSKey(t)
	passwords := map[string]string{
		strings.ToUpper(hexutils.RemovePrefix(customPubkey.Hex())): "custom-pass",
	}
	writeCustomKeystore(t, dataDir, "custom.json", customPriv, "m/12381/3600/0/0/0", "custom-pass", passwords)

	derivedPriv, derivedPubkey := newTestBLSKey(t)
	spy := &spyRecoveryWallet{
		derivedByIndex: map[uint]wallet.ValidatorKey{
			1: {
				PublicKey:      derivedPubkey,
				PrivateKey:     derivedPriv,
				DerivationPath: "m/12381/3600/1/0/0",
				WalletIndex:    1,
			},
		},
	}

	res, err := recoverPubkeys(cfg, []types.ValidatorPubkey{customPubkey, derivedPubkey}, spy, true, false, 40)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.recovered) != 2 || len(res.custom) != 1 || len(res.missing) != 0 {
		t.Fatalf("unexpected result: %+v", res)
	}
	if len(spy.storedCustom) != 0 || len(spy.savedDerived) != 0 {
		t.Errorf("expected no writes in testOnly mode, got custom=%d derived=%d", len(spy.storedCustom), len(spy.savedDerived))
	}
}

func TestRecoverPubkeysAllCustomSkipsDerivation(t *testing.T) {
	resetActiveRecovery()
	dataDir := t.TempDir()
	cfg := newTestConfig(t, dataDir, true)

	customPriv, customPubkey := newTestBLSKey(t)
	passwords := map[string]string{
		strings.ToUpper(hexutils.RemovePrefix(customPubkey.Hex())): "custom-pass",
	}
	writeCustomKeystore(t, dataDir, "custom.json", customPriv, "m/12381/3600/0/0/0", "custom-pass", passwords)

	spy := &spyRecoveryWallet{}
	res, err := recoverPubkeys(cfg, []types.ValidatorPubkey{customPubkey}, spy, false, false, 40)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if spy.getCalls != 0 {
		t.Errorf("expected 0 GetValidatorKeys calls when all keys came from custom-keys, got %d", spy.getCalls)
	}
	if len(spy.storedCustom) != 1 || len(res.custom) != 1 {
		t.Errorf("expected 1 stored custom key, got stored=%d result=%d", len(spy.storedCustom), len(res.custom))
	}
}

func TestRecoverPubkeysKeyAtSearchLimitBoundary(t *testing.T) {
	resetActiveRecovery()
	dataDir := t.TempDir()
	cfg := newTestConfig(t, dataDir, true)

	derivedPriv, derivedPubkey := newTestBLSKey(t)
	spy := &spyRecoveryWallet{
		derivedByIndex: map[uint]wallet.ValidatorKey{
			19: {
				PublicKey:      derivedPubkey,
				PrivateKey:     derivedPriv,
				DerivationPath: "m/12381/3600/19/0/0",
				WalletIndex:    19,
			},
		},
	}

	if _, err := recoverPubkeys(cfg, []types.ValidatorPubkey{derivedPubkey}, spy, false, false, 20); err != nil {
		t.Fatalf("expected key at searchLimit-1 to succeed, got: %v", err)
	}
	if len(spy.savedDerived) != 1 || spy.savedDerived[0].WalletIndex != 19 {
		t.Errorf("unexpected saved derived keys: %+v", spy.savedDerived)
	}
}

func TestRecoverPubkeysCustomKeyErrorWritesNothing(t *testing.T) {
	resetActiveRecovery()
	dataDir := t.TempDir()
	cfg := newTestConfig(t, dataDir, true)

	priv1, pub1 := newTestBLSKey(t)
	priv2, pub2 := newTestBLSKey(t)
	passwords := map[string]string{
		strings.ToUpper(hexutils.RemovePrefix(pub1.Hex())): "good-pass",
		strings.ToUpper(hexutils.RemovePrefix(pub2.Hex())): "wrong-pass",
	}
	writeCustomKeystore(t, dataDir, "a-good.json", priv1, "m/12381/3600/0/0/0", "good-pass", passwords)
	writeCustomKeystore(t, dataDir, "b-bad.json", priv2, "m/12381/3600/1/0/0", "real-pass", passwords)

	spy := &spyRecoveryWallet{}
	_, err := recoverPubkeys(cfg, []types.ValidatorPubkey{pub1, pub2}, spy, false, false, 40)
	if err == nil {
		t.Fatal("expected error when second custom keystore password is wrong, got nil")
	}
	if len(spy.storedCustom) != 0 {
		t.Errorf("expected 0 custom keys written when a later custom keystore fails to decrypt, got %d", len(spy.storedCustom))
	}
}
