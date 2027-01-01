package teku

import (
	eth2ks "github.com/wealdtech/go-eth2-wallet-encryptor-keystorev4"

	"github.com/rocket-pool/smartnode/shared/services/passwords"
	"github.com/rocket-pool/smartnode/shared/services/wallet/keystore"
)

// Config
const (
	KeystoreDir   = "teku"
	SecretsDir    = "passwords"
	ValidatorsDir = "keys"
	DirMode       = 0770
	FileMode      = 0640
)

// Teku keystore
type Keystore = keystore.FileKeystore

// Create new teku keystore
func NewKeystore(keystorePath string, _ *passwords.PasswordManager) *Keystore {
	return keystore.NewFileKeystore(keystorePath, keystore.FileKeystoreConfig{
		ClientName:    "Teku",
		KeystoreDir:   KeystoreDir,
		SecretsDir:    SecretsDir,
		ValidatorsDir: ValidatorsDir,
		SecretFileExt: ".txt",
		DirMode:       DirMode,
		FileMode:      FileMode,
		Encryptor:     eth2ks.New(eth2ks.WithCipher("scrypt")),
	})
}
