package wallet

import (
	"fmt"
	"os"

	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/color"
	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
)

func rebuildWallet(allowPartial bool, yes bool) error {

	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return err
	}
	defer rp.Close()

	// Load the config
	cfg, _, err := rp.LoadConfig()
	if err != nil {
		return err
	}

	// Bail out early if the daemon is still working on an earlier recovery
	running, err := checkForRunningKeyRecovery(rp, cfg)
	if err != nil {
		return err
	}
	if running {
		return nil
	}

	// Get & check wallet status
	status, err := rp.WalletStatus()
	if err != nil {
		return err
	}
	if !status.WalletInitialized {
		fmt.Println("The node wallet is not initialized.")
		return nil
	}

	// Explain what this does and confirm
	effects := []string{
		"Re-derive the validator keys for every validator on this node from your existing node wallet",
		"Regenerate the validator keystores for all supported Validator Clients, overwriting the current ones",
		"Leave your node wallet and mnemonic phrase untouched",
	}
	if allowPartial {
		effects = append(effects, "Save all validator keys that can be found even if some are missing (--allow-partial-recover was set)")
	}
	if !confirmRecoveryOperation(yes, "You are about to rebuild your validator keystores.", effects) {
		return nil
	}

	// Check for custom keys
	customKeyPasswordFile, err := promptForCustomKeyPasswords(rp, cfg, false)
	if err != nil {
		return err
	}
	if customKeyPasswordFile != "" {
		// Defer deleting the custom keystore password file
		defer func(customKeyPasswordFile string) {
			_, err := os.Stat(customKeyPasswordFile)
			if os.IsNotExist(err) {
				return
			}

			err = os.Remove(customKeyPasswordFile)
			if err != nil {
				fmt.Printf("*** WARNING ***\nAn error occurred while removing the custom keystore password file: %s\n\nThis file contains the passwords to your custom validator keys.\nYou *must* delete it manually as soon as possible so nobody can read it.\n\nThe file is located here:\n\n\t%s\n\n", err.Error(), customKeyPasswordFile)
			}
		}(customKeyPasswordFile)
	}

	// Log
	fmt.Println("Rebuilding node validator keystores...")

	// Rebuild wallet
	stopProgress := startRecoveryProgressReporter(rp)
	response, err := rp.RebuildWallet(allowPartial)
	stopProgress()
	if err != nil {
		return err
	}

	// Log & return
	if len(response.MissingValidatorKeys) > 0 {
		color.YellowPrintln("The node wallet was partially rebuilt, but some validator keys could not be found (--allow-partial-recover).")
	} else {
		fmt.Println("The node wallet was successfully rebuilt.")
	}
	printRecoveredValidatorKeys(cfg, response.ValidatorKeys, response.CustomValidatorKeys, response.MissingValidatorKeys, false)
	return nil

}
