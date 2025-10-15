package deposit

import (
	"encoding/hex"
	"fmt"

	"github.com/OffchainLabs/prysm/v6/config/params"
)

// GenerateDepositData creates deposit data and keystore using provided dependencies
func GenerateDepositData(
	keys *DerivedKeys,
	signer Signer,
	keystoreCreator KeystoreCreator,
	withdrawalCredential [32]byte,
	password string,
	config *params.BeaconChainConfig,
	depositAmount uint64,
) (*Deposit, *ValidatorKeystore, error) {
	// Validate deposit amount against config
	if depositAmount < config.MinDepositAmount {
		return nil, nil, fmt.Errorf("deposit amount must be at least %d", config.MinDepositAmount)
	}

	// Parse fork version
	forkVersion, err := DecodeForkVersion(config.GenesisForkVersion)
	if err != nil {
		return nil, nil, fmt.Errorf("error decoding fork version: %v", err)
	}

	// Sign deposit data
	depositMessageRoot, signature, err := signer(
		keys.SigningPrivateKey,
		keys.SigningPublicKey,
		withdrawalCredential,
		depositAmount,
		forkVersion,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("error signing deposit data: %v", err)
	}

	// Create deposit data
	depositData, err := CreateDepositData(
		keys.SigningPublicKey,
		withdrawalCredential,
		signature,
		depositMessageRoot,
		depositAmount,
		config,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("error creating deposit data: %v", err)
	}

	// Create validator keystore
	keystore, err := keystoreCreator(keys, password)
	if err != nil {
		return nil, nil, fmt.Errorf("error creating validator keystore: %v", err)
	}

	return depositData, keystore, nil
}

// DecodeForkVersion converts a byte slice fork version to bytes array
func DecodeForkVersion(forkVersionBytes []byte) ([4]byte, error) {
	var result [4]byte // Initialize with zero value

	if len(forkVersionBytes) != 4 {
		return result, fmt.Errorf("fork version must be 4 bytes, got %d", len(forkVersionBytes))
	}

	// Convert slice to array
	copy(result[:], forkVersionBytes)

	return result, nil
}

// CreateDepositData creates a deposit data structure
func CreateDepositData(
	pubkey []byte,
	withdrawalCredentials [32]byte,
	signature []byte,
	depositMessageRoot []byte,
	amount uint64,
	config *params.BeaconChainConfig,
) (*Deposit, error) {
	// Calculate deposit data root
	depositDataRoot, err := ComputeDepositRoot(pubkey, withdrawalCredentials, amount, signature)
	if err != nil {
		return nil, err
	}

	// Create deposit data
	depositData := &Deposit{
		PublicKey:             hex.EncodeToString(pubkey),
		WithdrawalCredentials: hex.EncodeToString(withdrawalCredentials[:]),
		Amount:                amount,
		Signature:             hex.EncodeToString(signature),
		DepositMessageRoot:    hex.EncodeToString(depositMessageRoot),
		DepositDataRoot:       hex.EncodeToString(depositDataRoot),
		ForkVersion:           hex.EncodeToString(config.GenesisForkVersion),
		NetworkName:           config.ConfigName,
	}

	return depositData, nil
}
