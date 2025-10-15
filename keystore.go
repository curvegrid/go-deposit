package deposit

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	encryptor "github.com/wealdtech/go-eth2-wallet-encryptor-keystorev4"
)

// CreateKeystore is the default KeystoreCreator implementation
func CreateKeystore(keys *DerivedKeys, password string) (*ValidatorKeystore, error) {
	// Create path for keystore
	validatorPath := fmt.Sprintf(SigningKeyPath, keys.Index)

	// Generate unique UUID
	id := uuid.New()

	// Create encryptor
	enc := encryptor.New()

	// Encrypt the private key
	encryptedKey, err := enc.Encrypt(keys.SigningPrivateKey.Marshal(), password)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt key: %v", err)
	}

	// KeystoreV4 represents an EIP-2335 keystore file
	keystore := struct {
		Crypto  map[string]interface{} `json:"crypto"`
		Version uint                   `json:"version"`
		UUID    string                 `json:"uuid"`
		Path    string                 `json:"path"`
		Pubkey  string                 `json:"pubkey"`
	}{
		Crypto:  encryptedKey,
		Version: 4, // EIP-2335 version
		UUID:    id.String(),
		Path:    validatorPath,
		Pubkey:  hex.EncodeToString(keys.SigningPublicKey),
	}

	// Marshal to JSON
	keystoreJSON, err := json.Marshal(keystore)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal keystore: %v", err)
	}

	// Create keystore info
	keystoreInfo := KeystoreInfo{
		Path:              validatorPath,
		PublicKey:         "0x" + hex.EncodeToString(keys.SigningPublicKey),
		WithdrawalPK:      "0x" + hex.EncodeToString(keys.WithdrawalPublicKey),
		CreationTimestamp: time.Now(),
	}

	return &ValidatorKeystore{
		Keystore:     string(keystoreJSON),
		KeystoreInfo: keystoreInfo,
	}, nil
}
