package lighthouse

import (
	eth2ks "github.com/wealdtech/go-eth2-wallet-encryptor-keystorev4"

	"github.com/rocket-pool/smartnode/shared/services/passwords"
	"github.com/rocket-pool/smartnode/shared/services/wallet/keystore"
)

// Config
const (
	KeystoreDir   = "lighthouse"
	SecretsDir    = "secrets"
	ValidatorsDir = "validators"
	KeyFileName   = "voting-keystore.json"
	DirMode       = 0770
	FileMode      = 0640
)

// Lighthouse keystore
type Keystore = keystore.FileKeystore

// Create new lighthouse keystore
func NewKeystore(keystorePath string, _ *passwords.PasswordManager) *Keystore {
	return keystore.NewFileKeystore(keystorePath, keystore.FileKeystoreConfig{
		ClientName:    "Lighthouse",
		KeystoreDir:   KeystoreDir,
		SecretsDir:    SecretsDir,
		ValidatorsDir: ValidatorsDir,
		KeyFileName:   KeyFileName,
		DirMode:       DirMode,
		FileMode:      FileMode,
		Encryptor:     eth2ks.New(eth2ks.WithCipher("scrypt")),
	})
}
