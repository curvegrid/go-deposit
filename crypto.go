package deposit

import (
	"fmt"

	consensus "github.com/umbracle/go-eth-consensus"
	e2types "github.com/wealdtech/go-eth2-types/v2"
)

// ComputeDepositRoot computes the deposit data root
func ComputeDepositRoot(pubkey []byte, withdrawalCredentials [32]byte, amount uint64, signature []byte) ([]byte, error) {
	if len(pubkey) == 0 {
		return nil, fmt.Errorf("public key is empty")
	}

	var pubkeyBytes [48]byte
	copy(pubkeyBytes[:], pubkey)

	var signatureBytes [96]byte
	copy(signatureBytes[:], signature)

	depositData := &consensus.DepositData{
		Pubkey:                pubkeyBytes,
		WithdrawalCredentials: withdrawalCredentials,
		Amount:                amount,
		Signature:             signatureBytes,
	}

	root, err := depositData.HashTreeRoot()
	if err != nil {
		return nil, fmt.Errorf("failed to compute deposit data root: %v", err)
	}

	return root[:], nil
}

var _ Signer = SignDepositData

// SignDepositData signs deposit data with the given parameters
func SignDepositData(
	privateKey *e2types.BLSPrivateKey,
	pubkey []byte,
	withdrawalCredentials [32]byte,
	amount uint64,
	forkVersion [4]byte,
) ([]byte, []byte, error) {
	// Create domain for signature
	domainType := [4]byte{0x03, 0x00, 0x00, 0x00}

	// Compute signing root
	var pubkeyBytes [48]byte
	copy(pubkeyBytes[:], pubkey)

	depositMessage := &consensus.DepositMessage{
		Pubkey:                pubkeyBytes,
		WithdrawalCredentials: withdrawalCredentials,
		Amount:                amount,
	}
	depositMessageRoot, err := depositMessage.HashTreeRoot()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to compute deposit message root: %v", err)
	}

	// Create domain
	var domain [32]byte

	forkData := consensus.ForkData{
		CurrentVersion:        forkVersion,
		GenesisValidatorsRoot: [32]byte{}, // Zero for genesis
	}
	forkDataRoot, err := forkData.HashTreeRoot()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to compute fork data root: %v", err)
	}

	// Create domain by combining domain type and first 28 bytes of fork data root
	copy(domain[0:4], domainType[:])
	copy(domain[4:32], forkDataRoot[:28])

	// Create signing data
	signingData := &consensus.SigningData{
		ObjectRoot: depositMessageRoot,
		Domain:     domain,
	}
	signingDataRoot, err := signingData.HashTreeRoot()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to compute signing data root: %v", err)
	}

	signature := privateKey.Sign(signingDataRoot[:]).Marshal()

	return depositMessageRoot[:], signature, nil
}
