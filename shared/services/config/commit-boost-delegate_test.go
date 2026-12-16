package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cloudflare/circl/sign/bls"
	eth2ks "github.com/wealdtech/go-eth2-wallet-encryptor-keystorev4"
)

func TestImageNeedsDelegateKey(t *testing.T) {
	tests := []struct {
		image string
		want  bool
	}{
		{image: "ghcr.io/commit-boost/commit-boost:v0.11.1@sha256:11ae52e0", want: false},
		{image: "ghcr.io/commit-boost/commit-boost:v0.12.0-rc1@sha256:09600093", want: false},
		{image: "ghcr.io/commit-boost/commit-boost:v0.12.1-rc1@sha256:39ceacb1", want: true},
		{image: "v0.13.0", want: true},
		{image: "v1.0.0", want: true},
		{image: "custom-tag", want: false},
		{image: "example.com/v0.12.1/commit-boost:latest", want: false},
	}
	for _, tt := range tests {
		cfg := &CommitBoostConfig{}
		cfg.ContainerTag.Value = tt.image
		if got := cfg.ImageNeedsDelegateKey(); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.image, got, tt.want)
		}
	}
}

func TestEnsureDelegateKeyCreatesAndReuses(t *testing.T) {
	cfg := &CommitBoostConfig{}
	dir := t.TempDir()

	created, err := cfg.EnsureDelegateKey(dir)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !created {
		t.Fatal("expected a new key")
	}
	pubkey := cfg.GetDelegatePubkey()
	if !strings.HasPrefix(pubkey, "0x") || len(pubkey) != 98 {
		t.Fatalf("pubkey %q", pubkey)
	}

	keystorePath := filepath.Join(dir, commitBoostDelegateKeystore)
	passwordPath := filepath.Join(dir, commitBoostDelegatePassword)
	keystoreBytes, err := os.ReadFile(keystorePath)
	if err != nil {
		t.Fatal(err)
	}
	passwordBytes, err := os.ReadFile(passwordPath)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(passwordBytes, []byte("\n")) || len(passwordBytes) == 0 {
		t.Fatal("expected a nonempty password without a trailing newline")
	}
	for _, path := range []string{keystorePath, passwordPath} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0600 {
			t.Fatalf("%s mode %o", path, info.Mode().Perm())
		}
	}

	var stored struct {
		Crypto map[string]any `json:"crypto"`
		Pubkey string         `json:"pubkey"`
		Path   string         `json:"path"`
	}
	if err := json.Unmarshal(keystoreBytes, &stored); err != nil {
		t.Fatal(err)
	}
	if stored.Pubkey != strings.TrimPrefix(pubkey, "0x") {
		t.Fatalf("keystore pubkey %s, config %s", stored.Pubkey, pubkey)
	}
	if stored.Path != "" {
		t.Fatalf("path %q", stored.Path)
	}

	encryptor := eth2ks.New(eth2ks.WithCipher("scrypt"))
	secret, err := encryptor.Decrypt(stored.Crypto, string(passwordBytes))
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	var key bls.PrivateKey[bls.KeyG1SigG2]
	if err := key.UnmarshalBinary(secret); err != nil {
		t.Fatal(err)
	}
	derived, err := key.PublicKey().MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("0x%x", derived) != pubkey {
		t.Fatalf("derived pubkey %x, config %s", derived, pubkey)
	}

	again := &CommitBoostConfig{}
	created, err = again.EnsureDelegateKey(dir)
	if err != nil {
		t.Fatalf("reuse: %v", err)
	}
	if created {
		t.Fatal("reused key was reported as created")
	}
	if again.GetDelegatePubkey() != pubkey {
		t.Fatalf("reused pubkey %s, want %s", again.GetDelegatePubkey(), pubkey)
	}
	gotKeystore, err := os.ReadFile(keystorePath)
	if err != nil {
		t.Fatal(err)
	}
	gotPassword, err := os.ReadFile(passwordPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotKeystore, keystoreBytes) || !bytes.Equal(gotPassword, passwordBytes) {
		t.Fatal("existing delegate key was replaced")
	}
}

func TestEnsureDelegateKeyMissingPassword(t *testing.T) {
	dir := t.TempDir()
	keystorePath := filepath.Join(dir, commitBoostDelegateKeystore)
	original := []byte(`{"crypto":{},"path":"","pubkey":"` + strings.Repeat("ab", 48) + `","version":4}`)
	if err := os.WriteFile(keystorePath, original, 0600); err != nil {
		t.Fatal(err)
	}

	cfg := &CommitBoostConfig{}
	created, err := cfg.EnsureDelegateKey(dir)
	if err == nil {
		t.Fatal("expected a missing-password error")
	}
	if created {
		t.Fatal("created a key over an existing keystore")
	}
	got, err := os.ReadFile(keystorePath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, original) {
		t.Fatal("keystore bytes changed")
	}
	if _, err := os.Stat(filepath.Join(dir, commitBoostDelegatePassword)); !os.IsNotExist(err) {
		t.Fatalf("password file: %v", err)
	}
}

func TestEnsureDelegateKeyMissingKeystore(t *testing.T) {
	dir := t.TempDir()
	passwordPath := filepath.Join(dir, commitBoostDelegatePassword)
	original := []byte("secret-password")
	if err := os.WriteFile(passwordPath, original, 0600); err != nil {
		t.Fatal(err)
	}

	cfg := &CommitBoostConfig{}
	created, err := cfg.EnsureDelegateKey(dir)
	if err == nil {
		t.Fatal("expected a missing-keystore error")
	}
	if created {
		t.Fatal("created a key over an existing password file")
	}
	got, err := os.ReadFile(passwordPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, original) {
		t.Fatal("password bytes changed")
	}
	if _, err := os.Stat(filepath.Join(dir, commitBoostDelegateKeystore)); !os.IsNotExist(err) {
		t.Fatalf("keystore file: %v", err)
	}
}

func TestEnsureDelegateKeyTrailingNewlinePassword(t *testing.T) {
	dir := t.TempDir()
	cfg := &CommitBoostConfig{}
	if _, err := cfg.EnsureDelegateKey(dir); err != nil {
		t.Fatalf("create: %v", err)
	}
	wantPubkey := cfg.GetDelegatePubkey()

	passwordPath := filepath.Join(dir, commitBoostDelegatePassword)
	pw, err := os.ReadFile(passwordPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(passwordPath, append(pw, '\n'), 0600); err != nil {
		t.Fatal(err)
	}

	reloaded := &CommitBoostConfig{}
	created, err := reloaded.EnsureDelegateKey(dir)
	if err != nil {
		t.Fatalf("reload with trailing newline: %v", err)
	}
	if created {
		t.Fatal("expected reuse, got created")
	}
	if reloaded.GetDelegatePubkey() != wantPubkey {
		t.Fatalf("pubkey %s, want %s", reloaded.GetDelegatePubkey(), wantPubkey)
	}
}

func TestEnsureDelegateKeyWrongPassword(t *testing.T) {
	dir := t.TempDir()
	cfg := &CommitBoostConfig{}
	if _, err := cfg.EnsureDelegateKey(dir); err != nil {
		t.Fatalf("create: %v", err)
	}
	passwordPath := filepath.Join(dir, commitBoostDelegatePassword)
	if err := os.WriteFile(passwordPath, []byte("wrong-password"), 0600); err != nil {
		t.Fatal(err)
	}

	reloaded := &CommitBoostConfig{}
	if _, err := reloaded.EnsureDelegateKey(dir); err == nil {
		t.Fatal("expected decryption failure with wrong password")
	}
}

func TestEpbsCommitBoostGettersAndExternalValidation(t *testing.T) {
	cfg, err := NewRocketPoolConfig(t.TempDir(), false)
	if err != nil {
		t.Fatalf("NewRocketPoolConfig: %v", err)
	}
	cfg.ChangeNetwork("testnet")
	cfg.EnableMevBoost.Value = false
	cfg.EnableCommitBoost.Value = true

	// Without EnsureDelegateKey called, local ePBS getters stay empty.
	if got := cfg.GetEpbsCommitBoostUrl(); got != "" {
		t.Fatalf("expected empty URL without delegate key, got %q", got)
	}
	if got := cfg.GetEpbsCommitBoostAuthData(); got != "" {
		t.Fatalf("expected empty auth_data without delegate key, got %q", got)
	}

	// Local mode with delegate key populated.
	if _, err := cfg.CommitBoost.EnsureDelegateKey(t.TempDir()); err != nil {
		t.Fatalf("EnsureDelegateKey: %v", err)
	}
	if got := cfg.GetEpbsCommitBoostUrl(); got != "http://commit-boost:18550" {
		t.Fatalf("local ePBS URL = %q, want http://commit-boost:18550", got)
	}
	if got := cfg.GetEpbsCommitBoostAuthData(); got != cfg.CommitBoost.GetDelegatePubkey() {
		t.Fatalf("local ePBS auth_data = %q, want %q", got, cfg.CommitBoost.GetDelegatePubkey())
	}

	// External mode with uppercase pubkey gets normalized and passes validation.
	cfg.CommitBoost.Mode.Value = cfg.CommitBoost.Mode.Options[1].Value // external
	cfg.CommitBoost.ExternalUrl.Value = "http://cb.internal:18550"
	upperKey := "0x" + strings.Repeat("AB", 48)
	cfg.CommitBoost.ExternalDelegatePubkey.Value = upperKey
	if err := cfg.CommitBoost.ValidateExternalDelegatePubkey(); err != nil {
		t.Fatalf("valid external pubkey failed: %v", err)
	}
	if got := cfg.GetEpbsCommitBoostUrl(); got != "http://cb.internal:18550" {
		t.Fatalf("external ePBS URL = %q", got)
	}
	wantLower := "0x" + strings.Repeat("ab", 48)
	if got := cfg.GetEpbsCommitBoostAuthData(); got != wantLower {
		t.Fatalf("external ePBS auth_data = %q, want %q", got, wantLower)
	}

	// Invalid external delegate pubkeys are rejected.
	for _, bad := range []string{"abcd", "0x1234", strings.Repeat("ab", 48), "0x" + strings.Repeat("zz", 48)} {
		cfg.CommitBoost.ExternalDelegatePubkey.Value = bad
		if err := cfg.CommitBoost.ValidateExternalDelegatePubkey(); err == nil {
			t.Errorf("expected error for invalid external pubkey %q", bad)
		}
	}
}
