package rocketpool

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"golang.org/x/sync/errgroup"

	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/shared/services/config"
)

// Config
const (
	FileMode fs.FileMode = 0644
)

// Checks if the fee recipient file exists and has the correct distributor address in it.
// The first return value is for file existence, the second is for validation of the fee recipient address inside.
func CheckFeeRecipientFile(feeRecipient common.Address, cfg *config.RocketPoolConfig) (bool, bool, error) {

	// Check if the file exists
	path := cfg.Smartnode.GetGlobalFeeRecipientFilePath()
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false, false, nil
	} else if err != nil {
		return false, false, err
	}

	// Compare the file contents with the expected string
	expectedString := getGlobalFeeRecipientFileContents(feeRecipient, cfg)
	bytes, err := os.ReadFile(path)
	if err != nil {
		return false, false, fmt.Errorf("error reading fee recipient file: %w", err)
	}
	existingString := string(bytes)
	if existingString != expectedString {
		// If it wrote properly, indicate a success but that the file needed to be updated
		return true, false, nil
	}

	// The file existed and had the expected address, all set.
	return true, true, nil
}

// Writes the given address to the globalfee recipient file. The VC should be restarted to pick up the new file.
func UpdateGlobalFeeRecipientFile(feeRecipient common.Address, cfg *config.RocketPoolConfig) error {

	// Create the distributor address string for the node
	expectedString := getGlobalFeeRecipientFileContents(feeRecipient, cfg)
	bytes := []byte(expectedString)

	// Write the file
	globalPath := cfg.Smartnode.GetGlobalFeeRecipientFilePath()
	err := os.WriteFile(globalPath, bytes, FileMode)
	if err != nil {
		return fmt.Errorf("error writing global fee recipient file: %w", err)
	}
	return nil

}

// Iterates pubkeys making keymanager API calls updating the fee recipient.
// The validator client persists these overrides, and they take precedence over the global fee recipient.
// Keys the validator client hasn't loaded can't propose, so they are skipped.
func UpdateFeeRecipientPerKey(pubkeys []types.ValidatorPubkey, feeRecipient common.Address, cfg *config.RocketPoolConfig) error {
	if len(pubkeys) == 0 {
		return nil
	}

	// Get the keymanager API URL
	keymanagerPort := cfg.KeymanagerApiPort()
	var keymanagerHost string
	if cfg.IsNativeMode {
		keymanagerHost = "127.0.0.1"
	} else {
		// Create the hostname string (example: rocketpool_validator)
		projectName := cfg.Smartnode.ProjectName.Value.(string)
		keymanagerHost = fmt.Sprintf("%s_validator", projectName)
	}
	keymanagerURL := fmt.Sprintf("http://%s:%d", keymanagerHost, keymanagerPort)

	token, err := readKeymanagerToken(cfg)
	if err != nil {
		return err
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	var wg errgroup.Group
	var skippedNotFound atomic.Int64
	// Iterate through megapool pubkeys and update the fee recipient for each
	for _, pubkey := range pubkeys {
		// start a goroutine for each pubkey
		wg.Go(func() error {

			pubkeyHex := fmt.Sprintf("0x%s", pubkey.Hex())

			endpoint := fmt.Sprintf("%s/eth/v1/validator/%s/feerecipient", keymanagerURL, pubkeyHex)

			getRequest, err := http.NewRequest("GET", endpoint, nil)
			if err != nil {
				return fmt.Errorf("error creating request for pubkey %s: %w", pubkeyHex, err)
			}

			getRequest.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

			resp, err := client.Do(getRequest)
			if err != nil {
				return fmt.Errorf("error making GET request for pubkey %s: %w", pubkeyHex, err)
			}
			currentRecipient, err := readFeeRecipientResponse(resp)
			var notFound validatorNotFoundError
			if errors.As(err, &notFound) {
				skippedNotFound.Add(1)
				fmt.Printf("skipping fee recipient update for key %s: %s\n", pubkeyHex, notFound.Error())
				return nil
			}
			if err != nil {
				return fmt.Errorf("error reading fee recipient for pubkey %s: %w", pubkeyHex, err)
			}

			if !strings.EqualFold(currentRecipient, feeRecipient.Hex()) {
				fmt.Printf("updating fee recipient for key: %s old recipient %s\n", pubkey.Hex(), currentRecipient)
				postBody := map[string]string{
					"ethaddress": feeRecipient.Hex(),
				}
				jsonBody, err := json.Marshal(postBody)
				if err != nil {
					return fmt.Errorf("error marshaling request body for pubkey %s: %w", pubkeyHex, err)
				}

				postRequest, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonBody))
				if err != nil {
					return fmt.Errorf("error creating request for pubkey %s: %w", pubkeyHex, err)
				}

				postRequest.Header.Set("Content-Type", "application/json")
				postRequest.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

				resp, err := client.Do(postRequest)
				if err != nil {
					return fmt.Errorf("error making request for pubkey %s: %w", pubkeyHex, err)
				}
				defer func() {
					_ = resp.Body.Close()
				}()

				if resp.StatusCode < 200 || resp.StatusCode >= 300 {
					bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
					return fmt.Errorf("keymanager API error for pubkey %s (%s): %s", pubkeyHex, resp.Status, strings.TrimSpace(string(bodyBytes)))
				}
			}
			return nil
		})

	}
	if err := wg.Wait(); err != nil {
		return err
	}
	if int(skippedNotFound.Load()) == len(pubkeys) {
		fmt.Printf("WARNING: none of the %d megapool validator key(s) were found by the keymanager API at %s; verify that your validator client has loaded the keys and its Keymanager API is enabled\n", len(pubkeys), keymanagerURL)
	}
	return nil
}

// readKeymanagerToken reads the bearer token written by start-vc.sh.
func readKeymanagerToken(cfg *config.RocketPoolConfig) (string, error) {
	path := cfg.Smartnode.GetKeymanagerTokenFilePath()
	tokenBytes, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("error reading keymanager token file: %w", err)
	}
	token := strings.TrimSpace(string(tokenBytes))
	if token == "" {
		return "", fmt.Errorf("keymanager token file %s is empty", path)
	}
	return token, nil
}

type validatorNotFoundError struct {
	body string
}

func (e validatorNotFoundError) Error() string {
	if e.body != "" {
		return fmt.Sprintf("not found in validator client (HTTP 404: %s)", e.body)
	}
	return "not found in validator client (HTTP 404)"
}

func readFeeRecipientResponse(resp *http.Response) (string, error) {
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode == http.StatusNotFound {
		body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if err != nil {
			return "", fmt.Errorf("keymanager API returned %s; reading error body: %w", resp.Status, err)
		}
		msg := strings.TrimSpace(string(body))
		if len(msg) > 256 {
			msg = msg[:256] + "..."
		}
		return "", validatorNotFoundError{body: msg}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if err != nil {
			return "", fmt.Errorf("keymanager API returned %s; reading error body: %w", resp.Status, err)
		}
		return "", fmt.Errorf("keymanager API returned %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}

	var result struct {
		Data struct {
			Ethaddress string `json:"ethaddress"`
		} `json:"data"`
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading fee recipient response: %w", err)
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("decoding fee recipient response: %w", err)
	}
	return result.Data.Ethaddress, nil
}

// Gets the expected contents of the fee recipient file
func getGlobalFeeRecipientFileContents(feeRecipient common.Address, cfg *config.RocketPoolConfig) string {
	if !cfg.IsNativeMode {
		// Docker mode
		return feeRecipient.Hex()
	}

	// Native mode
	return fmt.Sprintf("FEE_RECIPIENT=%s", feeRecipient.Hex())
}
