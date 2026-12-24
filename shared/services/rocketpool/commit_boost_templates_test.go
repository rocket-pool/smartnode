package rocketpool

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rocket-pool/smartnode/shared/services/config"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool/template"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

func TestCommitBoostTemplatesTestnetDelegateKey(t *testing.T) {
	rpDir := t.TempDir()
	cfg, err := config.NewRocketPoolConfig(rpDir, false)
	if err != nil {
		t.Fatalf("NewRocketPoolConfig: %v", err)
	}
	cfg.ChangeNetwork("testnet")
	cfg.Smartnode.DataPath.Value = filepath.Join(rpDir, "data")
	cfg.EnableMevBoost.Value = false
	cfg.EnableCommitBoost.Value = true
	cfg.CommitBoost.Mode.Value = cfgtypes.Mode_Local

	if !cfg.CommitBoost.ImageNeedsDelegateKey() {
		t.Fatalf("expected testnet Commit-Boost image %q to require a delegate key", cfg.CommitBoost.GetContainerTag())
	}

	delegateDir := cfg.Smartnode.GetCommitBoostDelegatePath()
	created, err := cfg.CommitBoost.EnsureDelegateKey(delegateDir)
	if err != nil {
		t.Fatalf("EnsureDelegateKey: %v", err)
	}
	if !created {
		t.Fatal("expected delegate key to be created")
	}
	pubkey := cfg.CommitBoost.GetDelegatePubkey()

	outDir := t.TempDir()

	// Render cb_config.toml
	cbConfigOut := filepath.Join(outDir, "cb_config.toml")
	cbConfigTmpl := template.Template{
		Src: filepath.Join("assets", "install", "templates", "commit-boost-config.tmpl"),
		Dst: cbConfigOut,
	}
	if err := cbConfigTmpl.Write(cfg); err != nil {
		t.Fatalf("render commit-boost-config.tmpl: %v", err)
	}
	cbConfigBytes, err := os.ReadFile(cbConfigOut)
	if err != nil {
		t.Fatal(err)
	}
	cbConfigStr := string(cbConfigBytes)
	for _, want := range []string{
		"[pbs.delegate_key]",
		`pubkey = "` + pubkey + `"`,
		`keystore = "/etc/commit-boost/delegate/keystore.json"`,
		`password = "/etc/commit-boost/delegate/password.txt"`,
	} {
		if !strings.Contains(cbConfigStr, want) {
			t.Errorf("cb_config.toml missing %q:\n%s", want, cbConfigStr)
		}
	}

	// Render commit-boost.yml
	cbComposeOut := filepath.Join(outDir, "commit-boost.yml")
	cbComposeTmpl := template.Template{
		Src: filepath.Join("assets", "install", "templates", "commit-boost.tmpl"),
		Dst: cbComposeOut,
	}
	if err := cbComposeTmpl.Write(cfg); err != nil {
		t.Fatalf("render commit-boost.tmpl: %v", err)
	}
	cbComposeBytes, err := os.ReadFile(cbComposeOut)
	if err != nil {
		t.Fatal(err)
	}
	cbComposeStr := string(cbComposeBytes)
	if strings.Contains(cbComposeStr, "user: root") {
		t.Errorf("commit-boost.yml must not run as root:\n%s", cbComposeStr)
	}
	if user := cfg.CommitBoost.GetContainerUser(); user != "" {
		wantUser := `user: "` + user + `"`
		if !strings.Contains(cbComposeStr, wantUser) {
			t.Errorf("commit-boost.yml missing %q:\n%s", wantUser, cbComposeStr)
		}
	}
	wantMount := filepath.Join(rpDir, "data") + "/commit-boost/delegate:/etc/commit-boost/delegate:ro"
	if !strings.Contains(cbComposeStr, wantMount) {
		t.Errorf("commit-boost.yml missing %q:\n%s", wantMount, cbComposeStr)
	}

	// Render validator.yml
	validatorOut := filepath.Join(outDir, "validator.yml")
	validatorTmpl := template.Template{
		Src: filepath.Join("assets", "install", "templates", "validator.tmpl"),
		Dst: validatorOut,
	}
	if err := validatorTmpl.Write(cfg); err != nil {
		t.Fatalf("render validator.tmpl: %v", err)
	}
	validatorBytes, err := os.ReadFile(validatorOut)
	if err != nil {
		t.Fatal(err)
	}
	validatorStr := string(validatorBytes)
	for _, want := range []string{
		"EPBS_COMMIT_BOOST_URL=http://commit-boost:18550",
		"EPBS_COMMIT_BOOST_AUTH_DATA=" + pubkey,
	} {
		if !strings.Contains(validatorStr, want) {
			t.Errorf("validator.yml missing %q:\n%s", want, validatorStr)
		}
	}
}

func TestCommitBoostTemplatesMainnetNoDelegateKey(t *testing.T) {
	rpDir := t.TempDir()
	cfg, err := config.NewRocketPoolConfig(rpDir, false)
	if err != nil {
		t.Fatalf("NewRocketPoolConfig: %v", err)
	}
	cfg.ChangeNetwork("mainnet")
	cfg.Smartnode.DataPath.Value = filepath.Join(rpDir, "data")
	cfg.EnableMevBoost.Value = false
	cfg.EnableCommitBoost.Value = true
	cfg.CommitBoost.Mode.Value = cfgtypes.Mode_Local

	if cfg.CommitBoost.ImageNeedsDelegateKey() {
		t.Fatalf("expected mainnet Commit-Boost image %q not to require a delegate key", cfg.CommitBoost.GetContainerTag())
	}

	outDir := t.TempDir()

	cbConfigOut := filepath.Join(outDir, "cb_config.toml")
	if err := (template.Template{
		Src: filepath.Join("assets", "install", "templates", "commit-boost-config.tmpl"),
		Dst: cbConfigOut,
	}).Write(cfg); err != nil {
		t.Fatalf("render commit-boost-config.tmpl: %v", err)
	}
	cbConfigBytes, err := os.ReadFile(cbConfigOut)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cbConfigBytes), "[pbs.delegate_key]") {
		t.Errorf("mainnet cb_config.toml should not include [pbs.delegate_key]:\n%s", string(cbConfigBytes))
	}

	cbComposeOut := filepath.Join(outDir, "commit-boost.yml")
	if err := (template.Template{
		Src: filepath.Join("assets", "install", "templates", "commit-boost.tmpl"),
		Dst: cbComposeOut,
	}).Write(cfg); err != nil {
		t.Fatalf("render commit-boost.tmpl: %v", err)
	}
	cbComposeBytes, err := os.ReadFile(cbComposeOut)
	if err != nil {
		t.Fatal(err)
	}
	cbComposeStr := string(cbComposeBytes)
	if strings.Contains(cbComposeStr, "/etc/commit-boost/delegate") {
		t.Errorf("mainnet commit-boost.yml should not mount delegate dir:\n%s", cbComposeStr)
	}
	if strings.Contains(cbComposeStr, "user: root") {
		t.Errorf("mainnet commit-boost.yml must not run as root:\n%s", cbComposeStr)
	}

	validatorOut := filepath.Join(outDir, "validator.yml")
	if err := (template.Template{
		Src: filepath.Join("assets", "install", "templates", "validator.tmpl"),
		Dst: validatorOut,
	}).Write(cfg); err != nil {
		t.Fatalf("render validator.tmpl: %v", err)
	}
	validatorBytes, err := os.ReadFile(validatorOut)
	if err != nil {
		t.Fatal(err)
	}
	validatorStr := string(validatorBytes)
	if !strings.Contains(validatorStr, "EPBS_COMMIT_BOOST_URL=\n") {
		t.Errorf("mainnet validator.yml should have empty EPBS_COMMIT_BOOST_URL:\n%s", validatorStr)
	}
	if !strings.Contains(validatorStr, "EPBS_COMMIT_BOOST_AUTH_DATA=\n") {
		t.Errorf("mainnet validator.yml should have empty EPBS_COMMIT_BOOST_AUTH_DATA:\n%s", validatorStr)
	}
}
