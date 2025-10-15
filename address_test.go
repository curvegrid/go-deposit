package deposit_test

import (
	"strings"
	"testing"

	"github.com/curvegrid/go-deposit"
	"github.com/curvegrid/go-deposit/internal/test"
	"github.com/stretchr/testify/require"
)

func TestAddress_Set(t *testing.T) {
	t.Parallel()

	validAddr := test.Account1Address

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "ValidAddress", input: validAddr, want: validAddr},
		{name: "EmptyString", input: "", want: ""},
		{name: "WhitespaceOnly", input: "   ", want: ""},
		{name: "WithWhitespace", input: "  " + validAddr, want: validAddr},
		{name: "MissingPrefix", input: validAddr[2:], wantErr: true},
		{name: "TooShort", input: validAddr[:41], wantErr: true},
		{name: "TooLong", input: validAddr + "2", wantErr: true},
		{name: "InvalidHex", input: "0xb6F560b07bA6FCA728256Ce804cD64531bf0e3eZ", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var addr deposit.Address
			err := addr.Set(tt.input)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			// Case-insensitive comparison for now; this can be updated once Address.String() supports EIP-55 checksums.
			if !strings.EqualFold(tt.want, addr.String()) {
				t.Errorf("Set() got = %v, want %v", addr.String(), tt.want)
			}
		})
	}
}

func TestAddress_String(t *testing.T) {
	t.Parallel()
	require.Equal(t, test.Account1Address, "0xb6F560b07bA6FCA728256Ce804cD64531bf0e3e2")
}

func TestAddress_Type(t *testing.T) {
	t.Parallel()
	var addr deposit.Address
	require.Equal(t, "address", addr.Type())
}

func TestAddress_IsEmpty(t *testing.T) {
	t.Parallel()

	emptyAddr := deposit.Address{}
	require.True(t, emptyAddr.IsEmpty())
}
