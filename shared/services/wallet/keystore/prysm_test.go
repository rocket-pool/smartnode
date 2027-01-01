package keystore_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/rocket-pool/smartnode/shared/services/wallet/keystore/prysm"
)

const testSecretC = "0000000000000000000000000000000000000000000000000000000000000002"

// Prysm keeps every key in a single file, so losing that file loses all of them.
// The files in testdata hold keys A and B, and were written before writes became atomic.
var prysmClient = client{name: "Prysm", dir: "prysm-non-hd"}

func prysmPaths(root string) (accounts, keystoreFile, secretFile, configFile string) {
	wallet := filepath.Join(root, "prysm-non-hd", "direct")
	accounts = filepath.Join(wallet, "accounts")
	return accounts, filepath.Join(accounts, "all-accounts.keystore.json"), filepath.Join(accounts, "secret"), filepath.Join(wallet, "keymanageropts.json")
}

func skipIfRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root ignores file permissions")
	}
}

func chmod(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

func assertFileNames(t *testing.T, dir string, want ...string) {
	t.Helper()
	got := tree(t, dir)
	for _, name := range want {
		if _, ok := got[name]; !ok {
			t.Errorf("%s is missing from %s", name, dir)
		}
		delete(got, name)
	}
	if len(got) != 0 {
		t.Errorf("unexpected files in %s: %v", dir, got)
	}
}

func TestPrysmLoadGolden(t *testing.T) {
	t.Parallel()
	root, _ := copyGolden(t, prysmClient)
	ks := prysm.NewKeystore(root, nil)
	assertLoads(t, ks, testKey(t, testSecretA))
	assertLoads(t, ks, testKey(t, testSecretB))
	assertNotFound(t, ks, pubkeyOf(testKey(t, testSecretC)))
}

func TestPrysmStoreNew(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := prysm.NewKeystore(root, nil).StoreValidatorKey(testKey(t, testSecretA), testPath); err != nil {
		t.Fatal(err)
	}
	assertLoads(t, prysm.NewKeystore(root, nil), testKey(t, testSecretA))

	accounts, keystoreFile, secretFile, configFile := prysmPaths(root)
	assertFileNames(t, accounts, "all-accounts.keystore.json", "secret")
	for _, p := range []string{keystoreFile, secretFile, configFile} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode() != 0640 {
			t.Errorf("%s: got mode %v, want 0640", p, info.Mode())
		}
	}
	if got := string(mustRead(t, configFile)); got != `{"direct_eip_version":"EIP-2335"}` {
		t.Errorf("unexpected wallet config %s", got)
	}
}

// A hard link keeps pointing at the original file. If its contents never change, then the
// keystore was replaced in one step, and there was no point at which it was partially written.
func TestPrysmReplacesKeystoreAtomically(t *testing.T) {
	t.Parallel()
	a, b, c := testKey(t, testSecretA), testKey(t, testSecretB), testKey(t, testSecretC)
	tests := map[string]func(ks *prysm.Keystore) error{
		"store":  func(ks *prysm.Keystore) error { return ks.StoreValidatorKey(c, testPath) },
		"delete": func(ks *prysm.Keystore) error { return ks.DeleteValidatorKey(pubkeyOf(b)) },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root, _ := copyGolden(t, prysmClient)
			accounts, keystoreFile, _, _ := prysmPaths(root)
			chmod(t, keystoreFile, 0604) // Existing modes must be kept
			before := mustRead(t, keystoreFile)
			link := filepath.Join(root, "link")
			if err := os.Link(keystoreFile, link); err != nil {
				t.Fatal(err)
			}

			if err := change(prysm.NewKeystore(root, nil)); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, mustRead(t, link)) {
				t.Error("the keystore was modified in place")
			}
			if info, err := os.Stat(keystoreFile); err != nil || info.Mode() != 0604 {
				t.Errorf("the mode wasn't kept: %v, %v", info, err)
			}
			assertFileNames(t, accounts, "all-accounts.keystore.json", "secret")

			ks := prysm.NewKeystore(root, nil)
			assertLoads(t, ks, a)
			if name == "store" {
				assertLoads(t, ks, b)
				assertLoads(t, ks, c)
			} else {
				assertNotFound(t, ks, pubkeyOf(b))
			}
		})
	}
}

// A failed write must leave the keystore alone, and must not be remembered as if it succeeded
func TestPrysmFailedWrite(t *testing.T) {
	skipIfRoot(t)
	t.Parallel()
	root, _ := copyGolden(t, prysmClient)
	accounts, keystoreFile, _, _ := prysmPaths(root)
	before := mustRead(t, keystoreFile)
	b, c := testKey(t, testSecretB), testKey(t, testSecretC)
	ks := prysm.NewKeystore(root, nil)

	chmod(t, accounts, 0500)
	t.Cleanup(func() { _ = os.Chmod(accounts, 0700) })
	assertErrorPrefix(t, ks.StoreValidatorKey(c, testPath), "Could not write keystore to disk: ")
	assertNotFound(t, ks, pubkeyOf(c))
	assertErrorPrefix(t, ks.DeleteValidatorKey(pubkeyOf(b)), "Could not write keystore to disk: ")
	assertLoads(t, ks, b)
	if !bytes.Equal(before, mustRead(t, keystoreFile)) {
		t.Error("the keystore was modified")
	}

	chmod(t, accounts, 0700)
	if err := ks.StoreValidatorKey(c, testPath); err != nil {
		t.Fatal(err)
	}
	assertLoads(t, prysm.NewKeystore(root, nil), c)
}

// Treating an unreadable keystore as an empty one would replace all of its keys
func TestPrysmPreservesUnreadableKeystore(t *testing.T) {
	skipIfRoot(t)
	t.Parallel()
	root, pubkeyA := copyGolden(t, prysmClient)
	_, keystoreFile, _, _ := prysmPaths(root)
	before := mustRead(t, keystoreFile)
	chmod(t, keystoreFile, 0200)
	ks := prysm.NewKeystore(root, nil)
	const prefix = "Could not read validator keystore: "
	assertErrorPrefix(t, ks.StoreValidatorKey(testKey(t, testSecretC), testPath), prefix)
	assertErrorPrefix(t, ks.DeleteValidatorKey(pubkeyA), prefix)
	_, err := ks.LoadValidatorKey(pubkeyA)
	assertErrorPrefix(t, err, prefix)
	chmod(t, keystoreFile, 0600)
	if !bytes.Equal(before, mustRead(t, keystoreFile)) {
		t.Error("the keystore was overwritten")
	}
}

func TestPrysmKeepsSymlink(t *testing.T) {
	t.Parallel()
	root, _ := copyGolden(t, prysmClient)
	_, keystoreFile, _, _ := prysmPaths(root)
	target := filepath.Join(root, "elsewhere.json")
	if err := os.Rename(keystoreFile, target); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, keystoreFile); err != nil {
		t.Fatal(err)
	}
	if err := prysm.NewKeystore(root, nil).StoreValidatorKey(testKey(t, testSecretC), testPath); err != nil {
		t.Fatal(err)
	}
	if got, err := os.Readlink(keystoreFile); err != nil || got != target {
		t.Errorf("the symlink was replaced: %s, %v", got, err)
	}
	assertLoads(t, prysm.NewKeystore(root, nil), testKey(t, testSecretC))
}
