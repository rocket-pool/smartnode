package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/blang/semver/v4"
	"github.com/cloudflare/circl/sign/bls"
	"github.com/google/uuid"
	eth2ks "github.com/wealdtech/go-eth2-wallet-encryptor-keystorev4"

	"github.com/rocket-pool/smartnode/shared/types/config"
)

const (
	commitBoostDelegateKeystore     = "keystore.json"
	commitBoostDelegatePassword     = "password.txt"
	commitBoostDelegateContainerDir = "/etc/commit-boost/delegate"
)

var commitBoostDelegateMinVersion = semver.MustParse("0.12.1-rc1")

type commitBoostDelegateKeystoreFile struct {
	Crypto      map[string]any `json:"crypto"`
	Description string         `json:"description"`
	Pubkey      string         `json:"pubkey"`
	Path        string         `json:"path"`
	UUID        string         `json:"uuid"`
	Version     uint           `json:"version"`
}

// ImageNeedsDelegateKey reports whether the configured Commit-Boost image
// requires an ePBS delegate key (v0.12.1-rc1 and later).
func (cfg *CommitBoostConfig) ImageNeedsDelegateKey() bool {
	tag := extractImageTag(cfg.GetContainerTag())
	if tag == "" {
		return false
	}
	v, err := semver.ParseTolerant(tag)
	if err != nil {
		return false
	}
	return v.GTE(commitBoostDelegateMinVersion)
}

func extractImageTag(image string) string {
	ref, _, _ := strings.Cut(strings.TrimSpace(image), "@")
	if ref == "" {
		return ""
	}
	lastSlash := strings.LastIndex(ref, "/")
	lastSegment := ref[lastSlash+1:]
	if _, tag, hasColon := strings.Cut(lastSegment, ":"); hasColon {
		return tag
	}
	if lastSlash == -1 {
		return ref
	}
	return ""
}

// EnsureDelegateKey loads an existing EIP-2335 BLS delegate key from dir or
// creates a new one if neither keystore.json nor password.txt exists. It never
// overwrites a partial pair.
func (cfg *CommitBoostConfig) EnsureDelegateKey(dir string) (bool, error) {
	keystorePath := filepath.Join(dir, commitBoostDelegateKeystore)
	passwordPath := filepath.Join(dir, commitBoostDelegatePassword)

	keystoreExists, err := fileExists(keystorePath)
	if err != nil {
		return false, fmt.Errorf("could not stat Commit-Boost delegate keystore %s: %w", keystorePath, err)
	}
	passwordExists, err := fileExists(passwordPath)
	if err != nil {
		return false, fmt.Errorf("could not stat Commit-Boost delegate password %s: %w", passwordPath, err)
	}

	switch {
	case keystoreExists && !passwordExists:
		return false, fmt.Errorf("Commit-Boost delegate keystore %s exists without password file %s; restore the password file or remove both files to generate a new delegate key", keystorePath, passwordPath)
	case !keystoreExists && passwordExists:
		return false, fmt.Errorf("Commit-Boost delegate password %s exists without keystore file %s; restore the keystore file or remove both files to generate a new delegate key", passwordPath, keystorePath)
	case keystoreExists && passwordExists:
		pubkey, err := loadDelegateKey(keystorePath, passwordPath)
		if err != nil {
			return false, err
		}
		cfg.delegatePubkey = pubkey
		return false, nil
	}

	pubkey, err := createDelegateKey(dir, keystorePath, passwordPath)
	if err != nil {
		return false, err
	}
	cfg.delegatePubkey = pubkey
	return true, nil
}

// GetContainerUser returns "uid:gid" for the current non-root host user so the
// Commit-Boost container can read 0600 delegate key files without root or sudo.
func (cfg *CommitBoostConfig) GetContainerUser() string {
	uid, gid := os.Getuid(), os.Getgid()
	if uid <= 0 || gid < 0 {
		return ""
	}
	return fmt.Sprintf("%d:%d", uid, gid)
}

// GetDelegatePubkey returns the 0x-prefixed delegate public key for the active
// Commit-Boost mode, or an empty string if none is configured.
func (cfg *CommitBoostConfig) GetDelegatePubkey() string {
	if mode, ok := cfg.Mode.Value.(config.Mode); ok && mode == config.Mode_External {
		raw, _ := cfg.ExternalDelegatePubkey.Value.(string)
		normalized, err := normalizeDelegatePubkey(raw)
		if err != nil {
			return ""
		}
		return normalized
	}
	return cfg.delegatePubkey
}

// HasDelegateKey reports whether a delegate public key is active for Commit-Boost.
func (cfg *CommitBoostConfig) HasDelegateKey() bool {
	return cfg.GetDelegatePubkey() != ""
}

// GetDelegateKeystoreContainerPath returns the in-container path to the delegate keystore.
func (cfg *CommitBoostConfig) GetDelegateKeystoreContainerPath() string {
	return commitBoostDelegateContainerDir + "/" + commitBoostDelegateKeystore
}

// GetDelegatePasswordContainerPath returns the in-container path to the delegate password file.
func (cfg *CommitBoostConfig) GetDelegatePasswordContainerPath() string {
	return commitBoostDelegateContainerDir + "/" + commitBoostDelegatePassword
}

// ValidateExternalDelegatePubkey validates the optional external delegate pubkey setting.
func (cfg *CommitBoostConfig) ValidateExternalDelegatePubkey() error {
	raw, _ := cfg.ExternalDelegatePubkey.Value.(string)
	_, err := normalizeDelegatePubkey(raw)
	return err
}

func normalizeDelegatePubkey(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if !strings.HasPrefix(trimmed, "0x") && !strings.HasPrefix(trimmed, "0X") {
		return "", fmt.Errorf("Commit-Boost external delegate pubkey must be a 0x-prefixed 48-byte hex BLS public key")
	}
	hexPart := trimmed[2:]
	if len(hexPart) != 96 {
		return "", fmt.Errorf("Commit-Boost external delegate pubkey must be 48 bytes (96 hex characters) after 0x")
	}
	if _, err := hex.DecodeString(hexPart); err != nil {
		return "", fmt.Errorf("Commit-Boost external delegate pubkey contains invalid hex: %w", err)
	}
	return "0x" + strings.ToLower(hexPart), nil
}

func fileExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err == nil {
		if info.IsDir() {
			return false, fmt.Errorf("%s is a directory, expected a file", path)
		}
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func loadDelegateKey(keystorePath, passwordPath string) (string, error) {
	keystoreBytes, err := os.ReadFile(keystorePath)
	if err != nil {
		return "", fmt.Errorf("could not read Commit-Boost delegate keystore %s: %w", keystorePath, err)
	}
	passwordBytes, err := os.ReadFile(passwordPath)
	if err != nil {
		return "", fmt.Errorf("could not read Commit-Boost delegate password %s: %w", passwordPath, err)
	}

	var stored commitBoostDelegateKeystoreFile
	if err := json.Unmarshal(keystoreBytes, &stored); err != nil {
		return "", fmt.Errorf("could not parse Commit-Boost delegate keystore %s: %w", keystorePath, err)
	}
	if len(stored.Crypto) == 0 {
		return "", fmt.Errorf("Commit-Boost delegate keystore %s is missing crypto section", keystorePath)
	}

	encryptor := eth2ks.New()
	secret, err := encryptor.Decrypt(stored.Crypto, string(passwordBytes))
	if err != nil {
		// Commit-Boost (via lh_eth2_keystore) strips trailing newlines from password files.
		trimmedPassword := strings.TrimRight(string(passwordBytes), "\r\n")
		if trimmedPassword != string(passwordBytes) {
			secret, err = encryptor.Decrypt(stored.Crypto, trimmedPassword)
		}
		if err != nil {
			return "", fmt.Errorf("could not decrypt Commit-Boost delegate keystore %s with password %s: %w", keystorePath, passwordPath, err)
		}
	}

	var key bls.PrivateKey[bls.KeyG1SigG2]
	if err := key.UnmarshalBinary(secret); err != nil {
		return "", fmt.Errorf("Commit-Boost delegate keystore %s does not hold a valid BLS private key: %w", keystorePath, err)
	}
	pubBytes, err := key.PublicKey().MarshalBinary()
	if err != nil {
		return "", fmt.Errorf("could not derive Commit-Boost delegate public key: %w", err)
	}
	derivedHex := hex.EncodeToString(pubBytes)

	if stored.Pubkey != "" {
		storedHex := strings.ToLower(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(stored.Pubkey), "0x"), "0X"))
		if storedHex != derivedHex {
			return "", fmt.Errorf("Commit-Boost delegate keystore %s pubkey mismatch: file lists 0x%s, key derives 0x%s", keystorePath, storedHex, derivedHex)
		}
	}

	return "0x" + derivedHex, nil
}

func createDelegateKey(dir, keystorePath, passwordPath string) (string, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("could not create Commit-Boost delegate directory %s: %w", dir, err)
	}

	ikm := make([]byte, 32)
	if _, err := rand.Read(ikm); err != nil {
		return "", fmt.Errorf("could not generate randomness for Commit-Boost delegate key: %w", err)
	}
	privKey, err := bls.KeyGen[bls.KeyG1SigG2](ikm, nil, nil)
	if err != nil {
		return "", fmt.Errorf("could not generate Commit-Boost delegate BLS key: %w", err)
	}
	secretBytes, err := privKey.MarshalBinary()
	if err != nil {
		return "", fmt.Errorf("could not marshal Commit-Boost delegate secret key: %w", err)
	}
	pubBytes, err := privKey.PublicKey().MarshalBinary()
	if err != nil {
		return "", fmt.Errorf("could not marshal Commit-Boost delegate public key: %w", err)
	}
	pubkeyHex := hex.EncodeToString(pubBytes)

	passwordRaw := make([]byte, 32)
	if _, err := rand.Read(passwordRaw); err != nil {
		return "", fmt.Errorf("could not generate Commit-Boost delegate keystore password: %w", err)
	}
	password := hex.EncodeToString(passwordRaw)

	encryptor := eth2ks.New(eth2ks.WithCipher("scrypt"))
	cryptoObj, err := encryptor.Encrypt(secretBytes, password)
	if err != nil {
		return "", fmt.Errorf("could not encrypt Commit-Boost delegate keystore: %w", err)
	}

	ksFile := commitBoostDelegateKeystoreFile{
		Crypto:      cryptoObj,
		Description: "Commit-Boost ePBS delegate key",
		Pubkey:      pubkeyHex,
		Path:        "",
		UUID:        uuid.New().String(),
		Version:     encryptor.Version(),
	}
	ksBytes, err := json.MarshalIndent(ksFile, "", "  ")
	if err != nil {
		return "", fmt.Errorf("could not encode Commit-Boost delegate keystore: %w", err)
	}

	if err := writeFileAtomic(passwordPath, []byte(password), 0600); err != nil {
		return "", fmt.Errorf("could not write Commit-Boost delegate password %s: %w", passwordPath, err)
	}
	if err := writeFileAtomic(keystorePath, ksBytes, 0600); err != nil {
		_ = os.Remove(passwordPath)
		return "", fmt.Errorf("could not write Commit-Boost delegate keystore %s: %w", keystorePath, err)
	}

	return "0x" + pubkeyHex, nil
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
