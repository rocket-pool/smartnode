package keystore_test

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"syscall"
	"testing"

	"github.com/google/uuid"
	eth2types "github.com/wealdtech/go-eth2-types/v2"

	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/shared/services/wallet/keystore"
	"github.com/rocket-pool/smartnode/shared/services/wallet/keystore/lighthouse"
	"github.com/rocket-pool/smartnode/shared/services/wallet/keystore/lodestar"
	"github.com/rocket-pool/smartnode/shared/services/wallet/keystore/nimbus"
	"github.com/rocket-pool/smartnode/shared/services/wallet/keystore/teku"
)

// The validator clients read these files directly, so every path, mode, and KDF below is a
// compatibility contract. Expectations are deliberately literals rather than the packages' constants.

const (
	// Secret and pubkey from the EIP-2335 test vectors. Never use these for a real validator.
	testSecretA = "000000000019d6689c085ae165831e934ff763ae46a2a6c172b3f1b60a8ce26f"
	testPubkeyA = "9612d7a727c9d0a22e185a1c768478dfe919cada9266988cb32359c11f2b7b27f4ae4040902382ae2910c15e2b420d07"
	testSecretB = "0000000000000000000000000000000000000000000000000000000000000001"
	testPath    = "m/12381/3600/7/0/0"
)

type client struct {
	name string // Name used in error messages
	dir  string // Directory under the keychain path
	// Paths relative to dir; %s is the 0x-prefixed pubkey
	keyFile    string
	secretFile string
	// What gets deleted along with the key, and how the error describes it
	keyArtifact     string
	keyArtifactDesc string
	kdf             string
	dirMode         fs.FileMode
	fileMode        fs.FileMode
	new             func(path string) keystore.Keystore
}

var clients = []client{
	{
		name: "Lighthouse", dir: "lighthouse",
		keyFile: "validators/%s/voting-keystore.json", secretFile: "secrets/%s",
		keyArtifact: "validators/%s", keyArtifactDesc: "validator key directory",
		kdf: "scrypt", dirMode: 0770, fileMode: 0640,
		new: func(p string) keystore.Keystore { return lighthouse.NewKeystore(p, nil) },
	},
	{
		name: "Lodestar", dir: "lodestar",
		keyFile: "validators/%s/voting-keystore.json", secretFile: "secrets/%s",
		keyArtifact: "validators/%s", keyArtifactDesc: "validator key directory",
		kdf: "scrypt", dirMode: 0700, fileMode: 0600,
		new: func(p string) keystore.Keystore { return lodestar.NewKeystore(p, nil) },
	},
	{
		name: "Nimbus", dir: "nimbus",
		keyFile: "validators/%s/keystore.json", secretFile: "secrets/%s",
		keyArtifact: "validators/%s", keyArtifactDesc: "validator key directory",
		kdf: "pbkdf2", dirMode: 0770, fileMode: 0640,
		new: func(p string) keystore.Keystore { return nimbus.NewKeystore(p, nil) },
	},
	{
		name: "Teku", dir: "teku",
		keyFile: "keys/%s.json", secretFile: "passwords/%s.txt",
		keyArtifact: "keys/%s.json", keyArtifactDesc: "validator key",
		kdf: "scrypt", dirMode: 0770, fileMode: 0640,
		new: func(p string) keystore.Keystore { return teku.NewKeystore(p, nil) },
	},
}

func TestMain(m *testing.M) {
	// Clear the umask so the modes requested by the keystores can be checked exactly
	syscall.Umask(0)
	if err := eth2types.InitBLS(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func forEachClient(t *testing.T, test func(t *testing.T, c client)) {
	t.Helper()
	for _, c := range clients {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			test(t, c)
		})
	}
}

func testKey(t *testing.T, secret string) *eth2types.BLSPrivateKey {
	t.Helper()
	b, err := hex.DecodeString(secret)
	if err != nil {
		t.Fatal(err)
	}
	key, err := eth2types.BLSPrivateKeyFromBytes(b)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func pubkeyOf(key *eth2types.BLSPrivateKey) types.ValidatorPubkey {
	return types.BytesToValidatorPubkey(key.PublicKey().Marshal())
}

func (c client) path(root string, format string, pubkey types.ValidatorPubkey) string {
	return filepath.Join(root, c.dir, fmt.Sprintf(format, "0x"+pubkey.Hex()))
}

// Copies the files written by the original implementation into a temp dir
func copyGolden(t *testing.T, c client) (string, types.ValidatorPubkey) {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, c.dir), os.DirFS(filepath.Join("testdata", c.dir))); err != nil {
		t.Fatal(err)
	}
	pubkey, err := types.HexToValidatorPubkey(testPubkeyA)
	if err != nil {
		t.Fatal(err)
	}
	return root, pubkey
}

// Lists everything under root with its mode
func tree(t *testing.T, root string) map[string]fs.FileMode {
	t.Helper()
	out := map[string]fs.FileMode{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == root {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		out[rel] = info.Mode()
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func mustWrite(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func mustRemove(t *testing.T, path string) {
	t.Helper()
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
}

// Replaces path with a non-empty directory, so it can be neither read nor removed as a file
func blockWithDir(t *testing.T, path string) {
	t.Helper()
	mustRemove(t, path)
	mustWrite(t, filepath.Join(path, "blocker"), nil)
}

// Creates a link that reads as a missing file, but can't be written through
func danglingLink(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(t.TempDir(), "missing", "target"), path); err != nil {
		t.Fatal(err)
	}
}

func assertExists(t *testing.T, path string, want bool) {
	t.Helper()
	_, err := os.Lstat(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if got := err == nil; got != want {
		t.Errorf("%s: exists = %t, want %t", path, got, want)
	}
}

func assertLoads(t *testing.T, ks keystore.Keystore, want *eth2types.BLSPrivateKey) {
	t.Helper()
	got, err := ks.LoadValidatorKey(pubkeyOf(want))
	if err != nil {
		t.Fatalf("LoadValidatorKey: %v", err)
	}
	if got == nil {
		t.Fatal("LoadValidatorKey found no key")
	}
	if !bytes.Equal(got.Marshal(), want.Marshal()) {
		t.Fatal("LoadValidatorKey returned a different private key")
	}
}

func assertNotFound(t *testing.T, ks keystore.Keystore, pubkey types.ValidatorPubkey) {
	t.Helper()
	got, err := ks.LoadValidatorKey(pubkey)
	if err != nil {
		t.Errorf("LoadValidatorKey: %v", err)
	}
	if got != nil {
		t.Error("LoadValidatorKey returned a key, want nil")
	}
}

func assertErrorPrefix(t *testing.T, err error, prefix string) {
	t.Helper()
	if err == nil {
		t.Fatalf("got no error, want %q", prefix)
	}
	if !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("got error %q, want prefix %q", err, prefix)
	}
}

func TestExportedConfig(t *testing.T) {
	type config struct {
		dir, secrets, validators, keyFile string
		dirMode, fileMode                 fs.FileMode
	}
	tests := map[string]struct{ got, want config }{
		"Lighthouse": {
			config{lighthouse.KeystoreDir, lighthouse.SecretsDir, lighthouse.ValidatorsDir, lighthouse.KeyFileName, lighthouse.DirMode, lighthouse.FileMode},
			config{"lighthouse", "secrets", "validators", "voting-keystore.json", 0770, 0640},
		},
		"Lodestar": {
			config{lodestar.KeystoreDir, lodestar.SecretsDir, lodestar.ValidatorsDir, lodestar.KeyFileName, lodestar.DirMode, lodestar.FileMode},
			config{"lodestar", "secrets", "validators", "voting-keystore.json", 0700, 0600},
		},
		"Nimbus": {
			config{nimbus.KeystoreDir, nimbus.SecretsDir, nimbus.ValidatorsDir, nimbus.KeyFileName, nimbus.DirMode, nimbus.FileMode},
			config{"nimbus", "secrets", "validators", "keystore.json", 0770, 0640},
		},
		"Teku": {
			config{teku.KeystoreDir, teku.SecretsDir, teku.ValidatorsDir, "", teku.DirMode, teku.FileMode},
			config{"teku", "passwords", "keys", "", 0770, 0640},
		},
	}
	for name, test := range tests {
		if test.got != test.want {
			t.Errorf("%s: got %+v, want %+v", name, test.got, test.want)
		}
	}
}

func TestGetKeystoreDir(t *testing.T) {
	forEachClient(t, func(t *testing.T, c client) {
		want := filepath.Join("/some/keychain", c.dir)
		if got := c.new("/some/keychain").GetKeystoreDir(); got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	})
}

// Keys already on users' disks must stay readable. testdata was written by the separate
// per-client implementations that predate the shared one; do not regenerate it.
func TestLoadGolden(t *testing.T) {
	forEachClient(t, func(t *testing.T, c client) {
		root, _ := copyGolden(t, c)
		before := tree(t, root)
		assertLoads(t, c.new(root), testKey(t, testSecretA))
		if after := tree(t, root); !reflect.DeepEqual(before, after) {
			t.Errorf("loading changed the files on disk: before %v, after %v", before, after)
		}
	})
}

func TestStoreLayoutAndContents(t *testing.T) {
	forEachClient(t, func(t *testing.T, c client) {
		root := t.TempDir()
		key := testKey(t, testSecretA)
		pubkey := pubkeyOf(key)
		if err := c.new(root).StoreValidatorKey(key, testPath); err != nil {
			t.Fatal(err)
		}

		// Exactly the expected files and directories, with the expected modes
		want := map[string]fs.FileMode{}
		for _, f := range []string{c.keyFile, c.secretFile} {
			rel, err := filepath.Rel(root, c.path(root, f, pubkey))
			if err != nil {
				t.Fatal(err)
			}
			want[rel] = c.fileMode
			for dir := filepath.Dir(rel); dir != "."; dir = filepath.Dir(dir) {
				want[dir] = c.dirMode | fs.ModeDir
			}
		}
		if got := tree(t, root); !reflect.DeepEqual(got, want) {
			t.Errorf("got tree %v, want %v", got, want)
		}

		// The secret is the bare password, without a trailing newline
		secret := mustRead(t, c.path(root, c.secretFile, pubkey))
		if len(secret) != 32 || !bytes.Equal(secret, bytes.TrimSpace(secret)) {
			t.Errorf("secret should be a bare 32 character password, got %d bytes", len(secret))
		}

		// Key file fields
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(mustRead(t, c.path(root, c.keyFile, pubkey)), &fields); err != nil {
			t.Fatal(err)
		}
		names := make([]string, 0, len(fields))
		for name := range fields {
			names = append(names, name)
		}
		sort.Strings(names)
		if want := []string{"crypto", "path", "pubkey", "uuid", "version"}; !reflect.DeepEqual(names, want) {
			t.Errorf("got fields %v, want %v", names, want)
		}
		for name, want := range map[string]string{
			"version": "4",
			"path":    `"` + testPath + `"`,
			"pubkey":  `"` + testPubkeyA + `"`,
		} {
			if got := string(fields[name]); got != want {
				t.Errorf("%s: got %s, want %s", name, got, want)
			}
		}
		var id uuid.UUID
		if err := json.Unmarshal(fields["uuid"], &id); err != nil || id == uuid.Nil {
			t.Errorf("invalid uuid %s: %v", fields["uuid"], err)
		}

		// Crypto
		var crypto struct {
			KDF struct {
				Function string         `json:"function"`
				Params   map[string]any `json:"params"`
			} `json:"kdf"`
			Checksum struct {
				Function string `json:"function"`
			} `json:"checksum"`
			Cipher struct {
				Function string `json:"function"`
				Message  string `json:"message"`
			} `json:"cipher"`
		}
		if err := json.Unmarshal(fields["crypto"], &crypto); err != nil {
			t.Fatal(err)
		}
		if crypto.KDF.Function != c.kdf || crypto.Checksum.Function != "sha256" || crypto.Cipher.Function != "aes-128-ctr" {
			t.Errorf("unexpected crypto functions: %s, %s, %s", crypto.KDF.Function, crypto.Checksum.Function, crypto.Cipher.Function)
		}
		wantParams := map[string]any{"dklen": 32.0, "n": 262144.0, "r": 8.0, "p": 1.0}
		if c.kdf == "pbkdf2" {
			wantParams = map[string]any{"dklen": 32.0, "c": 262144.0, "prf": "hmac-sha256"}
		}
		if salt, _ := crypto.KDF.Params["salt"].(string); len(salt) != 64 {
			t.Errorf("got salt %q, want 32 bytes of hex", salt)
		}
		delete(crypto.KDF.Params, "salt")
		if !reflect.DeepEqual(crypto.KDF.Params, wantParams) {
			t.Errorf("got KDF params %v, want %v", crypto.KDF.Params, wantParams)
		}
		if crypto.Cipher.Message == testSecretA {
			t.Error("private key was stored in plaintext")
		}

		// A fresh instance can read it back
		assertLoads(t, c.new(root), key)
	})
}

// Rewriting a working key risks an interruption leaving a secret that doesn't match it
func TestStoreLeavesWorkingKeyUntouched(t *testing.T) {
	forEachClient(t, func(t *testing.T, c client) {
		root, pubkey := copyGolden(t, c)
		paths := []string{c.path(root, c.keyFile, pubkey), c.path(root, c.secretFile, pubkey)}
		var before [][]byte
		for _, p := range paths {
			before = append(before, mustRead(t, p))
		}
		if err := c.new(root).StoreValidatorKey(testKey(t, testSecretA), testPath); err != nil {
			t.Fatal(err)
		}
		for i, p := range paths {
			if !bytes.Equal(before[i], mustRead(t, p)) {
				t.Errorf("%s was rewritten", p)
			}
		}
		assertLoads(t, c.new(root), testKey(t, testSecretA))
	})
}

// Includes every state that an interrupted store can leave behind
func TestStoreReplacesUnusableKey(t *testing.T) {
	forEachClient(t, func(t *testing.T, c client) {
		tests := map[string]func(keyFile, secretFile string){
			"missing key":       func(keyFile, _ string) { mustRemove(t, keyFile) },
			"empty key":         func(keyFile, _ string) { mustWrite(t, keyFile, nil) },
			"truncated key":     func(keyFile, _ string) { mustWrite(t, keyFile, mustRead(t, keyFile)[:100]) },
			"missing secret":    func(_, secretFile string) { mustRemove(t, secretFile) },
			"empty secret":      func(_, secretFile string) { mustWrite(t, secretFile, nil) },
			"mismatched secret": func(_, secretFile string) { mustWrite(t, secretFile, []byte("wrong")) },
		}
		for name, setup := range tests {
			t.Run(name, func(t *testing.T) {
				root, pubkey := copyGolden(t, c)
				setup(c.path(root, c.keyFile, pubkey), c.path(root, c.secretFile, pubkey))
				if err := c.new(root).StoreValidatorKey(testKey(t, testSecretA), testPath); err != nil {
					t.Fatal(err)
				}
				assertLoads(t, c.new(root), testKey(t, testSecretA))
			})
		}
		t.Run("key for another validator", func(t *testing.T) {
			root, pubkeyA := copyGolden(t, c)
			keyB := testKey(t, testSecretB)
			for _, f := range []string{c.keyFile, c.secretFile} {
				mustWrite(t, c.path(root, f, pubkeyOf(keyB)), mustRead(t, c.path(root, f, pubkeyA)))
			}
			if err := c.new(root).StoreValidatorKey(keyB, testPath); err != nil {
				t.Fatal(err)
			}
			assertLoads(t, c.new(root), keyB)
		})
	})
}

// Files that can't be read may still hold a working key, so they must not be overwritten
func TestStorePreservesUnreadableKey(t *testing.T) {
	forEachClient(t, func(t *testing.T, c client) {
		const prefix = "Could not check for an existing validator key: "
		root, pubkey := copyGolden(t, c)
		secretFile := c.path(root, c.secretFile, pubkey)
		before := mustRead(t, secretFile)
		blockWithDir(t, c.path(root, c.keyFile, pubkey))
		assertErrorPrefix(t, c.new(root).StoreValidatorKey(testKey(t, testSecretA), testPath), prefix)
		if !bytes.Equal(before, mustRead(t, secretFile)) {
			t.Error("the secret was overwritten")
		}

		root, _ = copyGolden(t, c)
		keyFile := c.path(root, c.keyFile, pubkey)
		before = mustRead(t, keyFile)
		blockWithDir(t, c.path(root, c.secretFile, pubkey))
		assertErrorPrefix(t, c.new(root).StoreValidatorKey(testKey(t, testSecretA), testPath), prefix)
		if !bytes.Equal(before, mustRead(t, keyFile)) {
			t.Error("the key was overwritten")
		}
	})
}

func TestStoreErrors(t *testing.T) {
	forEachClient(t, func(t *testing.T, c client) {
		key := testKey(t, testSecretA)
		pubkey := pubkeyOf(key)
		tests := []struct {
			name   string
			setup  func(root string)
			prefix string
			// The secret is written before the key
			secretWritten bool
		}{
			{"secrets folder", func(root string) {
				mustWrite(t, filepath.Dir(c.path(root, c.secretFile, pubkey)), nil)
			}, "Could not create validator secrets folder: ", false},
			{"secret", func(root string) {
				blockWithDir(t, c.path(root, c.secretFile, pubkey))
			}, "Could not write validator secret to disk: ", false},
			{"key folder", func(root string) {
				danglingLink(t, filepath.Dir(c.path(root, c.keyFile, pubkey)))
			}, "Could not create validator key folder: ", true},
			{"key", func(root string) {
				danglingLink(t, c.path(root, c.keyFile, pubkey))
			}, "Could not write validator key to disk: ", true},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				root := t.TempDir()
				test.setup(root)
				assertErrorPrefix(t, c.new(root).StoreValidatorKey(key, testPath), test.prefix)
				info, err := os.Stat(c.path(root, c.secretFile, pubkey))
				if got := err == nil && info.Mode().IsRegular(); got != test.secretWritten {
					t.Errorf("secret written = %t, want %t", got, test.secretWritten)
				}
			})
		}
	})
}

func TestLoadMissing(t *testing.T) {
	forEachClient(t, func(t *testing.T, c client) {
		root, pubkey := copyGolden(t, c)
		assertNotFound(t, c.new(t.TempDir()), pubkey)
		assertNotFound(t, c.new(root), pubkeyOf(testKey(t, testSecretB)))

		mustRemove(t, c.path(root, c.secretFile, pubkey))
		assertNotFound(t, c.new(root), pubkey)

		root, _ = copyGolden(t, c)
		mustRemove(t, c.path(root, c.keyFile, pubkey))
		assertNotFound(t, c.new(root), pubkey)
	})
}

func TestLoadErrors(t *testing.T) {
	forEachClient(t, func(t *testing.T, c client) {
		pubkeyB := pubkeyOf(testKey(t, testSecretB))
		tests := []struct {
			name  string
			setup func(root, keyFile, secretFile string)
			load  string // Pubkey to load, if not the golden one
			want  string // Error prefix
		}{
			{"unopenable key", func(_, keyFile, _ string) {
				parent := filepath.Dir(keyFile)
				mustRemove(t, parent)
				mustWrite(t, parent, nil)
			}, "", "couldn't open the " + c.name + " keystore for pubkey " + testPubkeyA + ": "},
			{"unreadable key", func(_, keyFile, _ string) {
				blockWithDir(t, keyFile)
			}, "", "couldn't read the " + c.name + " keystore for pubkey " + testPubkeyA + ": "},
			{"malformed key", func(_, keyFile, _ string) {
				mustWrite(t, keyFile, []byte("{"))
			}, "", "error deserializing " + c.name + " keystore for pubkey " + testPubkeyA + ": "},
			{"unopenable secret", func(_, _, secretFile string) {
				parent := filepath.Dir(secretFile)
				mustRemove(t, parent)
				mustWrite(t, parent, nil)
			}, "", "couldn't open the " + c.name + " secret for pubkey " + testPubkeyA + ": "},
			{"unreadable secret", func(_, _, secretFile string) {
				blockWithDir(t, secretFile)
			}, "", "couldn't read the " + c.name + " secret for pubkey " + testPubkeyA + ": "},
			{"wrong password", func(_, _, secretFile string) {
				mustWrite(t, secretFile, []byte("wrong"))
			}, "", "couldn't decrypt keystore for pubkey " + testPubkeyA + ": "},
			// Returning the wrong key here could get a validator slashed
			{"key for another validator", func(root, keyFile, secretFile string) {
				mustWrite(t, c.path(root, c.keyFile, pubkeyB), mustRead(t, keyFile))
				mustWrite(t, c.path(root, c.secretFile, pubkeyB), mustRead(t, secretFile))
			}, pubkeyB.Hex(), "private keystore file "},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				root, pubkey := copyGolden(t, c)
				test.setup(root, c.path(root, c.keyFile, pubkey), c.path(root, c.secretFile, pubkey))
				want := test.want
				if test.load != "" {
					pubkey = pubkeyB
					want = fmt.Sprintf("private keystore file %s claims to be for validator %s but it's for validator %s",
						c.path(root, c.keyFile, pubkeyB), pubkeyB.Hex(), testPubkeyA)
				}
				key, err := c.new(root).LoadValidatorKey(pubkey)
				if key != nil {
					t.Error("a key was returned along with the error")
				}
				assertErrorPrefix(t, err, want)
			})
		}
	})
}

func TestDeleteRemovesOnlyTheGivenKey(t *testing.T) {
	forEachClient(t, func(t *testing.T, c client) {
		root, pubkeyA := copyGolden(t, c)
		ks := c.new(root)
		keyB := testKey(t, testSecretB)
		if err := ks.StoreValidatorKey(keyB, testPath); err != nil {
			t.Fatal(err)
		}

		// Deleting twice is fine
		for range 2 {
			if err := ks.DeleteValidatorKey(pubkeyA); err != nil {
				t.Fatal(err)
			}
			assertExists(t, c.path(root, c.keyArtifact, pubkeyA), false)
			assertExists(t, c.path(root, c.secretFile, pubkeyA), false)
			assertNotFound(t, ks, pubkeyA)
		}
		assertLoads(t, ks, keyB)
	})
}

func TestDeletePartialAndEmpty(t *testing.T) {
	forEachClient(t, func(t *testing.T, c client) {
		root, pubkey := copyGolden(t, c)
		if err := c.new(t.TempDir()).DeleteValidatorKey(pubkey); err != nil {
			t.Errorf("empty keystore: %v", err)
		}

		mustRemove(t, c.path(root, c.keyArtifact, pubkey))
		if err := c.new(root).DeleteValidatorKey(pubkey); err != nil {
			t.Errorf("only secret: %v", err)
		}
		assertExists(t, c.path(root, c.secretFile, pubkey), false)

		root, _ = copyGolden(t, c)
		mustRemove(t, c.path(root, c.secretFile, pubkey))
		if err := c.new(root).DeleteValidatorKey(pubkey); err != nil {
			t.Errorf("only key: %v", err)
		}
		assertExists(t, c.path(root, c.keyArtifact, pubkey), false)
	})
}

// Validator clients leave files such as locks next to the key. Those go away with a per-key
// directory, but Teku's directory is shared between keys so its other files must survive.
func TestDeleteSiblingFiles(t *testing.T) {
	forEachClient(t, func(t *testing.T, c client) {
		root, pubkey := copyGolden(t, c)
		lock := c.path(root, c.keyFile, pubkey) + ".lock"
		mustWrite(t, lock, nil)
		if err := c.new(root).DeleteValidatorKey(pubkey); err != nil {
			t.Fatal(err)
		}
		assertExists(t, lock, c.name == "Teku")
	})
}

// A failure to delete one half must be reported without preventing deletion of the other
func TestDeleteErrors(t *testing.T) {
	forEachClient(t, func(t *testing.T, c client) {
		t.Run("secret", func(t *testing.T) {
			root, pubkey := copyGolden(t, c)
			blockWithDir(t, c.path(root, c.secretFile, pubkey))
			err := c.new(root).DeleteValidatorKey(pubkey)
			assertErrorPrefix(t, err, "could not delete "+c.name+" validator secret for "+testPubkeyA+": ")
			assertExists(t, c.path(root, c.keyArtifact, pubkey), false)
		})
		t.Run("key", func(t *testing.T) {
			root, pubkey := copyGolden(t, c)
			parent := filepath.Dir(c.path(root, c.keyArtifact, pubkey))
			if c.name == "Teku" {
				blockWithDir(t, c.path(root, c.keyArtifact, pubkey))
			} else {
				// RemoveAll handles non-empty directories, so deny writes to the parent instead
				if os.Geteuid() == 0 {
					t.Skip("root ignores directory permissions")
				}
				if err := os.Chmod(parent, 0500); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(parent, 0700) })
			}
			err := c.new(root).DeleteValidatorKey(pubkey)
			assertErrorPrefix(t, err, "could not delete "+c.name+" "+c.keyArtifactDesc+" for "+testPubkeyA+": ")
			assertExists(t, c.path(root, c.secretFile, pubkey), false)
		})
	})
}

// All of the keystores live under the same keychain path
func TestClientsAreIsolated(t *testing.T) {
	root := t.TempDir()
	key := testKey(t, testSecretA)
	for _, c := range clients {
		if err := c.new(root).StoreValidatorKey(key, testPath); err != nil {
			t.Fatal(err)
		}
	}
	for i, c := range clients {
		if err := c.new(root).DeleteValidatorKey(pubkeyOf(key)); err != nil {
			t.Fatal(err)
		}
		assertNotFound(t, c.new(root), pubkeyOf(key))
		for _, other := range clients[i+1:] {
			assertLoads(t, other.new(root), key)
		}
	}
}
