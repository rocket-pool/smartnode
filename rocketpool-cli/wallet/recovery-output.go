package wallet

import (
	"fmt"
	"io"
	"os"

	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/color"
	"github.com/rocket-pool/smartnode/shared/services/config"
)

func printRecoveredValidatorKeys(cfg *config.RocketPoolConfig, recovered, custom, missing []types.ValidatorPubkey, testOnly bool) {
	writeRecoveredValidatorKeys(os.Stdout, cfg, recovered, custom, missing, testOnly)
	writeValidatorRestartReminder(os.Stdout, cfg, recovered, custom, testOnly)
}

// Validator clients only reliably load new keys when they start
func writeValidatorRestartReminder(out io.Writer, cfg *config.RocketPoolConfig, recovered, custom []types.ValidatorPubkey, testOnly bool) {
	if testOnly || len(recovered)+len(custom) == 0 {
		return
	}

	_, _ = fmt.Fprintln(out)
	_, _ = fmt.Fprintln(out, color.Yellow("NOTE: Your Validator Client must be restarted before it will use all of these keys."))
	_, _ = fmt.Fprintln(out, color.Yellow("Before restarting it, make sure that they aren't still validating on another machine, or you may be slashed."))
	if cfg.IsNativeMode {
		_, _ = fmt.Fprintln(out, "You are using Native Mode, so restart the service that runs your Validator Client, for example:  sudo systemctl restart <your validator service>")
	} else {
		_, _ = fmt.Fprintf(out, "To restart it, run:  docker restart %s_%s\n", cfg.Smartnode.ProjectName.Value.(string), config.ValidatorContainerName)
	}
}

func writeRecoveredValidatorKeys(out io.Writer, cfg *config.RocketPoolConfig, recovered, custom, missing []types.ValidatorPubkey, testOnly bool) {
	customSet := make(map[types.ValidatorPubkey]bool, len(custom))
	for _, key := range custom {
		customSet[key] = true
	}

	derived := make([]types.ValidatorPubkey, 0, len(recovered))
	for _, key := range recovered {
		if !customSet[key] {
			derived = append(derived, key)
		}
	}

	if len(derived) == 0 && len(custom) == 0 && len(missing) == 0 {
		_, _ = fmt.Fprintln(out, "No validator keys were found.")
		return
	}

	// Keep the simple output when all keys were derived and none were missing.
	if len(custom) == 0 && len(missing) == 0 {
		_, _ = fmt.Fprintln(out, "Validator keys:")
		for _, key := range derived {
			_, _ = fmt.Fprintln(out, key.Hex())
		}
		return
	}

	if len(derived) > 0 {
		if testOnly {
			_, _ = fmt.Fprintf(out, "Validator keys recoverable from node wallet (%d):\n", len(derived))
		} else {
			_, _ = fmt.Fprintf(out, "Validator keys recovered from node wallet (%d):\n", len(derived))
		}
		for _, key := range derived {
			_, _ = fmt.Fprintf(out, "  %s\n", key.Hex())
		}
	}

	if len(custom) > 0 {
		if testOnly {
			_, _ = fmt.Fprintf(out, "Validator keys found in custom-keys (%d):\n", len(custom))
		} else {
			_, _ = fmt.Fprintf(out, "Validator keys imported from custom-keys (%d):\n", len(custom))
		}
		for _, key := range custom {
			_, _ = fmt.Fprintf(out, "  %s\n", key.Hex())
		}
		_, _ = fmt.Fprintln(out)
		_, _ = fmt.Fprintln(out, color.Yellow("WARNING: Validator keys imported from custom-keys were not created by your node wallet and cannot be recovered from its mnemonic. Keep these keystores and their passwords securely backed up."))
	}

	if len(missing) > 0 {
		_, _ = fmt.Fprintln(out)
		_, _ = fmt.Fprintln(out, color.YellowSprintf("Validator keys that could NOT be recovered (%d):", len(missing)))
		for _, key := range missing {
			_, _ = fmt.Fprintf(out, "  %s\n", key.Hex())
		}
		_, _ = fmt.Fprintln(out)
		_, _ = fmt.Fprintln(out, color.Yellow("Did you migrate a solo validator to a minipool? Keys that were not created by this node wallet cannot be recovered from its mnemonic; you must manage them manually and keep them securely backed up."))
		if testOnly {
			_, _ = fmt.Fprintf(out, "To include them in recovery, put their EIP-2335 keystore files in %s and run this command again (you will be prompted for their passwords), or recover the remaining keys with `rocketpool wallet recover --allow-partial-recover` / `rocketpool wallet rebuild --allow-partial-recover` and import solo-migrated minipool keys with `rocketpool minipool import-key`.\n", cfg.Smartnode.GetCustomKeyPathInCLI())
		} else {
			_, _ = fmt.Fprintf(out, "To add the missing keys, put their EIP-2335 keystore files in %s and run `rocketpool wallet rebuild` (you will be prompted for their passwords), or import solo-migrated minipool keys with `rocketpool minipool import-key`.\n", cfg.Smartnode.GetCustomKeyPathInCLI())
		}
	}
}
