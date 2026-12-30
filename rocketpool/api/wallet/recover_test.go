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

func TestMissingKeysErrorUsesHostPathAndNoPasswordFile(t *testing.T) {
	hostDataDir := "/home/rp/smartnode-data"
	dockerCfg := newTestConfig(t, hostDataDir, false)

	// Confirm the daemon path is indeed DaemonDataPath in Docker mode so this test
	// catches any regression back to GetCustomKeyPath().
	if got := dockerCfg.Smartnode.GetCustomKeyPath(); !strings.HasPrefix(got, config.DaemonDataPath) {
		t.Fatalf("expected Docker-mode GetCustomKeyPath() to use DaemonDataPath, got %q", got)
	}

	var pkA, pkB types.ValidatorPubkey
	pkA[0] = 0x0a
	pkB[0] = 0xbb
	missing := map[types.ValidatorPubkey]bool{
		pkB: true,
		pkA: true,
	}

	err := missingKeysError(missing, dockerCfg, false, 2000)
	msg := err.Error()

	if !strings.Contains(msg, "2 validator key(s) were not found") {
		t.Errorf("expected missing count in error, got: %s", msg)
	}
	if !strings.Contains(msg, "so no validator keys were written") {
		t.Errorf("expected no-writes assurance when testOnly=false, got: %s", msg)
	}
	wantCustomDir := filepath.Join(hostDataDir, "custom-keys")
	if !strings.Contains(msg, wantCustomDir) {
		t.Errorf("expected host custom-keys path %q, got: %s", wantCustomDir, msg)
	}
	if strings.Contains(msg, config.DaemonDataPath) {
		t.Errorf("error must not expose container-internal DaemonDataPath %q, got: %s", config.DaemonDataPath, msg)
	}
	if strings.Contains(msg, "custom-key-passwords") {
		t.Errorf("error must not instruct users to write custom-key-passwords, got: %s", msg)
	}
	if idxA, idxB := strings.Index(msg, pkA.Hex()), strings.Index(msg, pkB.Hex()); idxA == -1 || idxB == -1 || idxA >= idxB {
		t.Errorf("expected missing pubkeys sorted (%s before %s), got: %s", pkA.Hex(), pkB.Hex(), msg)
	}

	// test-recovery (dry run) should omit "so no validator keys were written"
	testErr := missingKeysError(missing, dockerCfg, true, 2000)
	if strings.Contains(testErr.Error(), "so no validator keys were written") {
		t.Errorf("dry-run error should not say keys were not written, got: %s", testErr.Error())
	}

	// Native mode should also point to <DataPath>/custom-keys
	nativeCfg := newTestConfig(t, "/srv/rocketpool/data", true)
	nativeErr := missingKeysError(missing, nativeCfg, false, 2000)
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

	derivedPriv, derivedPubkey := newTestBLSKey(t)
	_, missingPubkey := newTestBLSKey(t)

	spy := &spyRecoveryWallet{
		derivedByIndex: map[uint]wallet.ValidatorKey{
			2: {
				PublicKey:      derivedPubkey,
				PrivateKey:     derivedPriv,
				DerivationPath: "m/12381/3600/2/0/0",
				WalletIndex:    2,
			},
		},
	}

	err := recoverPubkeys(cfg, []types.ValidatorPubkey{customPubkey, derivedPubkey, missingPubkey}, spy, false, 40)
	if err == nil {
		t.Fatal("expected error when a validator key cannot be found, got nil")
	}

	msg := err.Error()
	if !strings.Contains(msg, missingPubkey.Hex()) {
		t.Errorf("expected error to list missing pubkey %s, got: %s", missingPubkey.Hex(), msg)
	}
	if strings.Contains(msg, customPubkey.Hex()) || strings.Contains(msg, derivedPubkey.Hex()) {
		t.Errorf("expected error to list only missing pubkeys, got: %s", msg)
	}
	if len(spy.storedCustom) != 0 {
		t.Errorf("expected 0 custom keys stored on failed recovery, got %d", len(spy.storedCustom))
	}
	if len(spy.savedDerived) != 0 {
		t.Errorf("expected 0 derived keys saved on failed recovery, got %d", len(spy.savedDerived))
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

	if err := recoverPubkeys(cfg, []types.ValidatorPubkey{customPubkey, derivedPubkey0, derivedPubkey25}, spy, false, 40); err != nil {
		t.Fatalf("unexpected error: %v", err)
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

	if err := recoverPubkeys(cfg, []types.ValidatorPubkey{customPubkey, derivedPubkey}, spy, true, 40); err != nil {
		t.Fatalf("unexpected error: %v", err)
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
	if err := recoverPubkeys(cfg, []types.ValidatorPubkey{customPubkey}, spy, false, 40); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if spy.getCalls != 0 {
		t.Errorf("expected 0 GetValidatorKeys calls when all keys came from custom-keys, got %d", spy.getCalls)
	}
	if len(spy.storedCustom) != 1 {
		t.Errorf("expected 1 stored custom key, got %d", len(spy.storedCustom))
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

	if err := recoverPubkeys(cfg, []types.ValidatorPubkey{derivedPubkey}, spy, false, 20); err != nil {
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
	err := recoverPubkeys(cfg, []types.ValidatorPubkey{pub1, pub2}, spy, false, 40)
	if err == nil {
		t.Fatal("expected error when second custom keystore password is wrong, got nil")
	}
	if len(spy.storedCustom) != 0 {
		t.Errorf("expected 0 custom keys written when a later custom keystore fails to decrypt, got %d", len(spy.storedCustom))
	}
}
