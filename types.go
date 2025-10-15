package deposit

import (
	"time"

	e2types "github.com/wealdtech/go-eth2-types/v2"
)

// Signer signs deposit data with the given parameters
type Signer func(
	signingPrivateKey *e2types.BLSPrivateKey,
	signingPublicKey []byte,
	withdrawalCredentials [32]byte,
	depositAmount uint64,
	forkVersion [4]byte,
) ([]byte, []byte, error)

// KeystoreCreator creates an encrypted keystore with the given password
type KeystoreCreator func(
	keys *DerivedKeys,
	password string,
) (*ValidatorKeystore, error)

// ValidatorKeystore contains keystore information
type ValidatorKeystore struct {
	Keystore     string       `json:"keystore"`
	KeystoreInfo KeystoreInfo `json:"keystore_info"`
}

// KeystoreInfo represents information about a generated keystore
type KeystoreInfo struct {
	Path              string    `json:"path"`
	PublicKey         string    `json:"pubkey"`
	WithdrawalPK      string    `json:"withdrawal_pk,omitempty"`
	DepositDataPath   string    `json:"deposit_data_path,omitempty"`
	CreationTimestamp time.Time `json:"creation_timestamp"`
}

// Deposit represents the Ethereum 2.0 deposit data structure for JSON output
type Deposit struct {
	PublicKey             string `json:"pubkey"`
	WithdrawalCredentials string `json:"withdrawal_credentials"`
	Amount                uint64 `json:"amount"`
	Signature             string `json:"signature"`
	DepositMessageRoot    string `json:"deposit_message_root"`
	DepositDataRoot       string `json:"deposit_data_root"`
	ForkVersion           string `json:"fork_version"`
	NetworkName           string `json:"network_name"`
	DepositCLIVersion     string `json:"deposit_cli_version"`
}
