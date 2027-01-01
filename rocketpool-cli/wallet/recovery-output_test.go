package wallet

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/shared/services/config"
)

func testCLIKey(b byte) types.ValidatorPubkey {
	var pk types.ValidatorPubkey
	pk[0] = b
	return pk
}

func newTestCLIConfig(t *testing.T, dataDir string, isNativeMode bool) *config.RocketPoolConfig {
	t.Helper()
	cfg, err := config.NewRocketPoolConfig(t.TempDir(), isNativeMode)
	if err != nil {
		t.Fatalf("NewRocketPoolConfig failed: %v", err)
	}
	cfg.Smartnode.DataPath.Value = dataDir
	return cfg
}

func TestWriteRecoveredValidatorKeysSimpleAllDerived(t *testing.T) {
	cfg := newTestCLIConfig(t, "/home/rp/data", false)
	pk := testCLIKey(0x01)

	var buf bytes.Buffer
	writeRecoveredValidatorKeys(&buf, cfg, []types.ValidatorPubkey{pk}, nil, nil, false)
	out := buf.String()

	if !strings.Contains(out, "Validator keys:\n"+pk.Hex()) {
		t.Errorf("expected simple validator keys output, got:\n%s", out)
	}
	if strings.Contains(out, "WARNING") {
		t.Errorf("unexpected warning when no custom or missing keys exist, got:\n%s", out)
	}
}

func TestWriteRecoveredValidatorKeysNoneFound(t *testing.T) {
	cfg := newTestCLIConfig(t, "/home/rp/data", false)

	var buf bytes.Buffer
	writeRecoveredValidatorKeys(&buf, cfg, nil, nil, nil, false)
	if got := strings.TrimSpace(buf.String()); got != "No validator keys were found." {
		t.Errorf("expected no-keys message, got %q", got)
	}
}

func TestWriteRecoveredValidatorKeysTestRecoveryCustomKeysBackupWarning(t *testing.T) {
	cfg := newTestCLIConfig(t, "/home/rp/data", false)
	pkDerived := testCLIKey(0x01)
	pkCustom := testCLIKey(0x02)

	var buf bytes.Buffer
	writeRecoveredValidatorKeys(&buf, cfg, []types.ValidatorPubkey{pkDerived, pkCustom}, []types.ValidatorPubkey{pkCustom}, nil, true)
	out := buf.String()

	for _, want := range []string{
		"Validator keys recoverable from node wallet (1):",
		pkDerived.Hex(),
		"Validator keys found in custom-keys (1):",
		pkCustom.Hex(),
		"cannot be recovered from its mnemonic",
		"securely backed up",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected test-recovery output to contain %q, got:\n%s", want, out)
		}
	}
	if strings.Contains(out, "could NOT be recovered") {
		t.Errorf("unexpected missing-keys section when none are missing, got:\n%s", out)
	}
}

func TestWriteRecoveredValidatorKeysTestRecoveryWithMissing(t *testing.T) {
	dataDir := "/home/rp/smartnode-data"
	cfg := newTestCLIConfig(t, dataDir, false)
	pkDerived := testCLIKey(0x01)
	pkCustom := testCLIKey(0x02)
	pkMissing := testCLIKey(0x03)

	var buf bytes.Buffer
	writeRecoveredValidatorKeys(&buf, cfg, []types.ValidatorPubkey{pkDerived, pkCustom}, []types.ValidatorPubkey{pkCustom}, []types.ValidatorPubkey{pkMissing}, true)
	out := buf.String()

	for _, want := range []string{
		"Validator keys recoverable from node wallet (1):",
		pkDerived.Hex(),
		"Validator keys found in custom-keys (1):",
		pkCustom.Hex(),
		"Validator keys that could NOT be recovered (1):",
		pkMissing.Hex(),
		"Did you migrate a solo validator",
		"securely backed up",
		filepath.Join(dataDir, "custom-keys"),
		"--allow-partial-recover",
		"rocketpool minipool import-key",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected test-recovery failure output to contain %q, got:\n%s", want, out)
		}
	}
	if strings.Contains(out, config.DaemonDataPath) {
		t.Errorf("output must not expose container path %q, got:\n%s", config.DaemonDataPath, out)
	}
}

func TestWriteRecoveredValidatorKeysPartialRecoverOutput(t *testing.T) {
	dataDir := "/home/rp/smartnode-data"
	cfg := newTestCLIConfig(t, dataDir, false)
	pkDerived := testCLIKey(0x01)
	pkMissing := testCLIKey(0x03)

	var buf bytes.Buffer
	writeRecoveredValidatorKeys(&buf, cfg, []types.ValidatorPubkey{pkDerived}, nil, []types.ValidatorPubkey{pkMissing}, false)
	out := buf.String()

	for _, want := range []string{
		"Validator keys recovered from node wallet (1):",
		pkDerived.Hex(),
		"Validator keys that could NOT be recovered (1):",
		pkMissing.Hex(),
		"Did you migrate a solo validator",
		filepath.Join(dataDir, "custom-keys"),
		"rocketpool wallet rebuild",
		"rocketpool minipool import-key",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected partial-recover output to contain %q, got:\n%s", want, out)
		}
	}
}

func TestWriteValidatorRestartReminder(t *testing.T) {
	keys := []types.ValidatorPubkey{testCLIKey(0x01)}
	tests := []struct {
		name              string
		native            bool
		recovered, custom []types.ValidatorPubkey
		testOnly          bool
		want              string // Empty if there should be no reminder
	}{
		{"docker", false, keys, nil, false, "docker restart rocketpool_validator\n"},
		{"native", true, keys, nil, false, "systemctl restart"},
		{"custom keys only", false, nil, keys, false, "docker restart rocketpool_validator\n"},
		{"no keys", false, nil, nil, false, ""},
		{"test recovery", false, keys, nil, true, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg := newTestCLIConfig(t, "/home/rp/data", test.native)
			var buf bytes.Buffer
			writeValidatorRestartReminder(&buf, cfg, test.recovered, test.custom, test.testOnly)
			out := buf.String()
			if test.want == "" {
				if out != "" {
					t.Errorf("expected no reminder, got:\n%s", out)
				}
				return
			}
			for _, want := range []string{test.want, "must be restarted", "slashed"} {
				if !strings.Contains(out, want) {
					t.Errorf("expected reminder to contain %q, got:\n%s", want, out)
				}
			}
		})
	}
}
