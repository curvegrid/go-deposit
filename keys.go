package deposit

import (
	"fmt"

	"github.com/tyler-smith/go-bip39"
	e2types "github.com/wealdtech/go-eth2-types/v2"
	e2util "github.com/wealdtech/go-eth2-util"
)

const (
	// WithdrawalKeyPath is the derivation path for ETH2.0 validator withdrawal keys
	WithdrawalKeyPath = "m/12381/3600/%d/0"
	// SigningKeyPath is the derivation path for ETH2.0 validator signing keys
	SigningKeyPath = "m/12381/3600/%d/0/0"
)

// Initialize BLS library
func init() {
	if err := e2types.InitBLS(); err != nil {
		panic(fmt.Sprintf("Failed to initialize BLS: %v", err))
	}
}

// DerivedKeys contains validator signing and withdrawal keys
type DerivedKeys struct {
	WithdrawalPrivateKey *e2types.BLSPrivateKey
	SigningPrivateKey    *e2types.BLSPrivateKey
	WithdrawalPublicKey  []byte
	SigningPublicKey     []byte
	Index                int
}

// DeriveKeysFromMnemonic generates keys from a mnemonic using Ethereum 2.0 key derivation
func DeriveKeysFromMnemonic(mnemonic string, index int) (*DerivedKeys, error) {
	// Convert mnemonic to seed
	seed := bip39.NewSeed(mnemonic, "")

	// Derive withdrawal key
	withdrawalPath := fmt.Sprintf(WithdrawalKeyPath, index)
	withdrawalPrivKey, err := e2util.PrivateKeyFromSeedAndPath(seed, withdrawalPath)
	if err != nil {
		return nil, fmt.Errorf("error deriving withdrawal key: %v", err)
	}

	// Derive signing key
	signingPath := fmt.Sprintf(SigningKeyPath, index)
	signingPrivKey, err := e2util.PrivateKeyFromSeedAndPath(seed, signingPath)
	if err != nil {
		return nil, fmt.Errorf("error deriving signing key: %v", err)
	}

	// Get public keys
	withdrawalPubKey := withdrawalPrivKey.PublicKey().Marshal()
	signingPubKey := signingPrivKey.PublicKey().Marshal()

	return &DerivedKeys{
		WithdrawalPrivateKey: withdrawalPrivKey,
		WithdrawalPublicKey:  withdrawalPubKey,
		SigningPrivateKey:    signingPrivKey,
		SigningPublicKey:     signingPubKey,
		Index:                index,
	}, nil
}
