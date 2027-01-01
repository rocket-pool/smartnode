package lodestar

import (
	eth2ks "github.com/wealdtech/go-eth2-wallet-encryptor-keystorev4"

	"github.com/rocket-pool/smartnode/shared/services/passwords"
	"github.com/rocket-pool/smartnode/shared/services/wallet/keystore"
)

// Config
const (
	KeystoreDir   = "lodestar"
	SecretsDir    = "secrets"
	ValidatorsDir = "validators"
	KeyFileName   = "voting-keystore.json"
	DirMode       = 0700
	FileMode      = 0600
)

// Lodestar keystore
type Keystore = keystore.FileKeystore

// Create new lodestar keystore
func NewKeystore(keystorePath string, _ *passwords.PasswordManager) *Keystore {
	return keystore.NewFileKeystore(keystorePath, keystore.FileKeystoreConfig{
		ClientName:    "Lodestar",
		KeystoreDir:   KeystoreDir,
		SecretsDir:    SecretsDir,
		ValidatorsDir: ValidatorsDir,
		KeyFileName:   KeyFileName,
		DirMode:       DirMode,
		FileMode:      FileMode,
		Encryptor:     eth2ks.New(eth2ks.WithCipher("scrypt")),
	})
}
