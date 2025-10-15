package deposit

import (
	"crypto/sha256"
	"fmt"
	"strconv"

	"github.com/spf13/pflag"
)

var _ pflag.Value = (*WithdrawalType)(nil)

// WithdrawalType represents the type of withdrawal credential
type WithdrawalType uint8

const (
	// WithdrawTypeBLS (0x00) - BLS withdrawal credentials
	WithdrawTypeBLS WithdrawalType = iota
	// WithdrawTypeETH1 (0x01) - Regular validator withdrawal credentials with an ETH1 address
	WithdrawTypeETH1
	// WithdrawTypeCompounding (0x02) - Compounding validator withdrawal credentials with an ETH1 address
	WithdrawTypeCompounding
)

// Set implements pflag.Value.
func (w *WithdrawalType) Set(s string) error {
	val, err := strconv.ParseUint(s, 10, 8)
	if err != nil {
		return fmt.Errorf("invalid withdrawal type: %s", s)
	}
	wt, err := ParseWithdrawalType(uint8(val))
	if err != nil {
		return err
	}
	*w = wt
	return nil
}

// String implements pflag.Value.
func (w WithdrawalType) String() string {
	return fmt.Sprintf("%d", w)
}

// Type implements pflag.Value.
func (w WithdrawalType) Type() string {
	return "withdrawal-type"
}

// ParseWithdrawalType parses a uint8 to a valid WithdrawalType
func ParseWithdrawalType(value uint8) (WithdrawalType, error) {
	switch wt := WithdrawalType(value); wt {
	case WithdrawTypeBLS, WithdrawTypeETH1, WithdrawTypeCompounding:
		return wt, nil
	default:
		return 0, fmt.Errorf("invalid withdrawal type: %d", value)
	}
}

// GenerateWithdrawalCredential is the default implementation for generating withdrawal credentials
func GenerateWithdrawalCredential(pubkey []byte, withdrawalType WithdrawalType, withdrawalAddr Address) ([32]byte, error) {
	var credentials [32]byte

	switch withdrawalType {
	case WithdrawTypeBLS:
		// BLS withdrawal credentials - hash the public key
		hash := sha256.Sum256(pubkey)
		credentials[0] = 0x00 // BLS withdrawal prefix
		copy(credentials[1:], hash[1:])

	case WithdrawTypeETH1, WithdrawTypeCompounding:
		// Set withdrawal credentials (prefix + 11 zero bytes + address)
		credentials[0] = byte(withdrawalType)
		copy(credentials[12:], withdrawalAddr[:]) // Last 20 bytes are the address

	default:
		return [32]byte{}, fmt.Errorf("invalid withdrawal type: %d", withdrawalType)
	}

	return credentials, nil
}
