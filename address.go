package deposit

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/spf13/pflag"
)

var _ pflag.Value = (*Address)(nil)

const (
	// AddressLength is the length of a valid Ethereum address
	// Format: "0x" + 40 hex characters
	AddressLength = 42
)

// Address represents an Ethereum address
type Address [20]byte

// Set implements pflag.Value.
func (a *Address) Set(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		*a = Address{}
		return nil
	}

	// Validate address format
	if !strings.HasPrefix(s, "0x") || len(s) != AddressLength {
		return fmt.Errorf("invalid address format: must be 0x followed by 40 hex characters")
	}

	// Validate hex characters
	bytes, err := hex.DecodeString(s[2:])
	if err != nil {
		return fmt.Errorf("invalid address: %v", err)
	}

	*a = Address{}
	copy(a[:], bytes)
	return nil
}

// String implements pflag.Value.
func (a Address) String() string {
	if a.IsEmpty() {
		return ""
	}
	return fmt.Sprintf("0x%s", hex.EncodeToString(a[:]))
}

// Type implements pflag.Value.
func (a Address) Type() string {
	return "address"
}

// IsEmpty returns true if the address is empty
func (a Address) IsEmpty() bool {
	return a == Address{}
}

// MustAddress parses a string to an Address and panics on error
func MustAddress(s string) Address {
	var addr Address
	if err := addr.Set(s); err != nil {
		panic(err)
	}
	return addr
}
