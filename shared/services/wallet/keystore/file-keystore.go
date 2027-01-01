package keystore

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/goccy/go-json"
	"github.com/google/uuid"
	eth2types "github.com/wealdtech/go-eth2-types/v2"
	eth2ks "github.com/wealdtech/go-eth2-wallet-encryptor-keystorev4"

	"github.com/rocket-pool/smartnode/bindings/types"

	hexutil "github.com/rocket-pool/smartnode/shared/hex"
)

// Describes how a validator client expects its keys to be laid out on disk.
// The clients read these files directly, so changing any of these values for a
// client will stop it (and the Smartnode) from finding existing keys.
type FileKeystoreConfig struct {
	ClientName    string // Used in error messages
	KeystoreDir   string
	SecretsDir    string
	ValidatorsDir string

	// If set, each key is stored as <ValidatorsDir>/<pubkey>/<KeyFileName>.
	// Otherwise, each key is stored as <ValidatorsDir>/<pubkey>.json.
	KeyFileName string

	// Appended to the pubkey to get the name of the secret file
	SecretFileExt string

	DirMode   os.FileMode
	FileMode  os.FileMode
	Encryptor *eth2ks.Encryptor
}

// Keystore that stores each validator key in its own EIP-2335 file, with the
// password for it in a separate secret file
type FileKeystore struct {
	keystorePath string
	config       FileKeystoreConfig
}

// Encrypted validator key store, as defined by EIP-2335
type validatorKey struct {
	Crypto  map[string]interface{} `json:"crypto"`
	Version uint                   `json:"version"`
	UUID    uuid.UUID              `json:"uuid"`
	Path    string                 `json:"path"`
	Pubkey  types.ValidatorPubkey  `json:"pubkey"`
}

// Contents of a validator's key and secret files
type keyFiles struct {
	keystore []byte
	secret   []byte
}

// Create a new file keystore
func NewFileKeystore(keystorePath string, config FileKeystoreConfig) *FileKeystore {
	return &FileKeystore{
		keystorePath: keystorePath,
		config:       config,
	}
}

// Get the keystore directory
func (ks *FileKeystore) GetKeystoreDir() string {
	return filepath.Join(ks.keystorePath, ks.config.KeystoreDir)
}

// Store a validator key.
// If the key is already stored and can be decrypted, its files are left untouched. The secret and
// the key can't be replaced in one step, so an interruption partway through would otherwise leave
// a secret that doesn't match the key.
func (ks *FileKeystore) StoreValidatorKey(key *eth2types.BLSPrivateKey, derivationPath string) error {

	// Get validator pubkey
	pubkey := types.BytesToValidatorPubkey(key.PublicKey().Marshal())

	// Check for an existing key. Don't overwrite files that can't be read, since they may be fine.
	files, err := ks.readKeyFiles(pubkey)
	if err != nil {
		return fmt.Errorf("Could not check for an existing validator key: %w", err)
	}
	if files != nil {
		// On error the existing files are unusable, so there's nothing to lose by replacing them
		if _, err := ks.decryptKeyFiles(pubkey, files); err == nil {
			return nil
		}
	}

	// Create a new password
	password, err := GenerateRandomPassword()
	if err != nil {
		return fmt.Errorf("Could not generate random password: %w", err)
	}

	// Encrypt key
	encryptedKey, err := ks.config.Encryptor.Encrypt(key.Marshal(), password)
	if err != nil {
		return fmt.Errorf("Could not encrypt validator key: %w", err)
	}

	// Create key store
	keyStore := validatorKey{
		Crypto:  encryptedKey,
		Version: ks.config.Encryptor.Version(),
		UUID:    uuid.New(),
		Path:    derivationPath,
		Pubkey:  pubkey,
	}

	// Encode key store
	keyStoreBytes, err := json.Marshal(keyStore)
	if err != nil {
		return fmt.Errorf("Could not encode validator key: %w", err)
	}

	// Get secret file path
	secretFilePath := ks.secretFilePath(pubkey)

	// Create secrets dir
	if err := os.MkdirAll(filepath.Dir(secretFilePath), ks.config.DirMode); err != nil {
		return fmt.Errorf("Could not create validator secrets folder: %w", err)
	}

	// Write secret to disk
	if err := os.WriteFile(secretFilePath, []byte(password), ks.config.FileMode); err != nil {
		return fmt.Errorf("Could not write validator secret to disk: %w", err)
	}

	// Get key file path
	keyFilePath := ks.keyFilePath(pubkey)

	// Create key dir
	if err := os.MkdirAll(filepath.Dir(keyFilePath), ks.config.DirMode); err != nil {
		return fmt.Errorf("Could not create validator key folder: %w", err)
	}

	// Write key store to disk
	if err := os.WriteFile(keyFilePath, keyStoreBytes, ks.config.FileMode); err != nil {
		return fmt.Errorf("Could not write validator key to disk: %w", err)
	}

	// Return
	return nil

}

// Load a private key
func (ks *FileKeystore) LoadValidatorKey(pubkey types.ValidatorPubkey) (*eth2types.BLSPrivateKey, error) {

	files, err := ks.readKeyFiles(pubkey)
	if err != nil {
		return nil, err
	}
	if files == nil {
		return nil, nil
	}
	return ks.decryptKeyFiles(pubkey, files)

}

// Read a validator's key and secret files. Returns nil if either doesn't exist.
func (ks *FileKeystore) readKeyFiles(pubkey types.ValidatorPubkey) (*keyFiles, error) {

	// Get key file path
	keyFilePath := ks.keyFilePath(pubkey)

	// Read the key file
	_, err := os.Stat(keyFilePath)
	if os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("couldn't open the %s keystore for pubkey %s: %w", ks.config.ClientName, pubkey.Hex(), err)
	}
	keystoreBytes, err := os.ReadFile(keyFilePath)
	if err != nil {
		return nil, fmt.Errorf("couldn't read the %s keystore for pubkey %s: %w", ks.config.ClientName, pubkey.Hex(), err)
	}

	// Get secret file path
	secretFilePath := ks.secretFilePath(pubkey)

	// Read secret from disk
	_, err = os.Stat(secretFilePath)
	if os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("couldn't open the %s secret for pubkey %s: %w", ks.config.ClientName, pubkey.Hex(), err)
	}
	secretBytes, err := os.ReadFile(secretFilePath)
	if err != nil {
		return nil, fmt.Errorf("couldn't read the %s secret for pubkey %s: %w", ks.config.ClientName, pubkey.Hex(), err)
	}

	return &keyFiles{
		keystore: keystoreBytes,
		secret:   secretBytes,
	}, nil

}

// Decrypt a validator's key, and verify that it belongs to the validator
func (ks *FileKeystore) decryptKeyFiles(pubkey types.ValidatorPubkey, files *keyFiles) (*eth2types.BLSPrivateKey, error) {

	// Unmarshal the keystore
	var keystore validatorKey
	err := json.Unmarshal(files.keystore, &keystore)
	if err != nil {
		return nil, fmt.Errorf("error deserializing %s keystore for pubkey %s: %w", ks.config.ClientName, pubkey.Hex(), err)
	}

	// Decrypt key
	password := string(files.secret)
	decryptedKey, err := ks.config.Encryptor.Decrypt(keystore.Crypto, password)
	if err != nil {
		return nil, fmt.Errorf("couldn't decrypt keystore for pubkey %s: %w", pubkey.Hex(), err)
	}
	privateKey, err := eth2types.BLSPrivateKeyFromBytes(decryptedKey)
	if err != nil {
		return nil, fmt.Errorf("error recreating private key for validator %s: %w", keystore.Pubkey.Hex(), err)
	}

	// Verify the private key matches the public key
	reconstructedPubkey := types.BytesToValidatorPubkey(privateKey.PublicKey().Marshal())
	if reconstructedPubkey != pubkey {
		return nil, fmt.Errorf("private keystore file %s claims to be for validator %s but it's for validator %s", ks.keyFilePath(pubkey), pubkey.Hex(), reconstructedPubkey.Hex())
	}

	return privateKey, nil

}

// Delete a validator key and its secret file if present
func (ks *FileKeystore) DeleteValidatorKey(pubkey types.ValidatorPubkey) error {

	var keyErr error
	if ks.config.KeyFileName != "" {
		// The key has its own directory, so remove it along with anything the client left there
		if err := os.RemoveAll(filepath.Dir(ks.keyFilePath(pubkey))); err != nil {
			keyErr = fmt.Errorf("could not delete %s validator key directory for %s: %w", ks.config.ClientName, pubkey.Hex(), err)
		}
	} else if err := os.Remove(ks.keyFilePath(pubkey)); err != nil && !errors.Is(err, os.ErrNotExist) {
		keyErr = fmt.Errorf("could not delete %s validator key for %s: %w", ks.config.ClientName, pubkey.Hex(), err)
	}

	var secretErr error
	if err := os.Remove(ks.secretFilePath(pubkey)); err != nil && !errors.Is(err, os.ErrNotExist) {
		secretErr = fmt.Errorf("could not delete %s validator secret for %s: %w", ks.config.ClientName, pubkey.Hex(), err)
	}

	return errors.Join(keyErr, secretErr)

}

// Get the path of a validator's key file
func (ks *FileKeystore) keyFilePath(pubkey types.ValidatorPubkey) string {
	validatorsPath := filepath.Join(ks.GetKeystoreDir(), ks.config.ValidatorsDir)
	pubkeyHex := hexutil.AddPrefix(pubkey.Hex())
	if ks.config.KeyFileName != "" {
		return filepath.Join(validatorsPath, pubkeyHex, ks.config.KeyFileName)
	}
	return filepath.Join(validatorsPath, pubkeyHex+".json")
}

// Get the path of a validator's secret file
func (ks *FileKeystore) secretFilePath(pubkey types.ValidatorPubkey) string {
	return filepath.Join(ks.GetKeystoreDir(), ks.config.SecretsDir, hexutil.AddPrefix(pubkey.Hex())+ks.config.SecretFileExt)
}
