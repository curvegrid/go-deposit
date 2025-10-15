package deposit_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/curvegrid/go-deposit"
	"github.com/curvegrid/go-deposit/internal/test"
	"github.com/stretchr/testify/require"
)

func TestWithdrawalCredentialGenerate(t *testing.T) {
	t.Parallel()

	// Test public key for BLS credentials
	testPubkey, err := hex.DecodeString(test.PublicKey)
	require.NoError(t, err)

	sha256Sum := sha256.Sum256(testPubkey)
	withdrawalAddr := deposit.MustAddress(test.Account1Address)

	// Expected credentials for each withdrawal type
	var (
		expectedCred0x00 [32]byte
		expectedCred0x01 [32]byte
		expectedCred0x02 [32]byte
	)

	// BLS withdrawal credentials
	copy(expectedCred0x00[:], []byte{0x00})
	copy(expectedCred0x00[1:], sha256Sum[1:])

	// Execution withdrawal credentials
	addr := deposit.MustAddress(test.Account1Address)
	require.NoError(t, err)
	copy(expectedCred0x01[:], []byte{0x01})
	copy(expectedCred0x01[12:], addr[:]) // last 20 bytes are the address

	// Compounding withdrawal credentials
	copy(expectedCred0x02[:], []byte{0x02})
	copy(expectedCred0x02[12:], addr[:]) // last 20 bytes are the address

	for _, tc := range []struct {
		name           string
		withdrawalAddr deposit.Address
		withdrawalType deposit.WithdrawalType
		expected       [32]byte
		expectedError  string
	}{
		{
			name:           "BLSWithdrawalType",
			withdrawalType: deposit.WithdrawTypeBLS,
			expected:       expectedCred0x00,
		},
		{
			name:           "ETH1WithdrawalType",
			withdrawalAddr: withdrawalAddr,
			withdrawalType: deposit.WithdrawTypeETH1,
			expected:       expectedCred0x01,
		},
		{
			name:           "CompoundingWithdrawalType",
			withdrawalAddr: withdrawalAddr,
			withdrawalType: deposit.WithdrawTypeCompounding,
			expected:       expectedCred0x02,
		},
		{
			name:           "WrongWithdrawalType",
			withdrawalAddr: deposit.MustAddress(test.Account1Address),
			withdrawalType: 3, // Invalid type
			expectedError:  "invalid withdrawal type: 3",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cred, err := deposit.GenerateWithdrawalCredential(testPubkey, tc.withdrawalType, tc.withdrawalAddr)

			if tc.expectedError != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), tc.expectedError)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.expected, cred)
		})
	}
}

func TestParseWithdrawalType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		value   uint8
		want    deposit.WithdrawalType
		wantErr bool
	}{
		{name: "BLS", value: 0, want: deposit.WithdrawTypeBLS},
		{name: "ETH1", value: 1, want: deposit.WithdrawTypeETH1},
		{name: "Compounding", value: 2, want: deposit.WithdrawTypeCompounding},
		{name: "Invalid", value: 3, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := deposit.ParseWithdrawalType(tt.value)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestWithdrawalType_Set(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   string
		want    deposit.WithdrawalType
		wantErr bool
	}{
		{name: "ValidBLS", input: "0", want: deposit.WithdrawTypeBLS},
		{name: "ValidETH1", input: "1", want: deposit.WithdrawTypeETH1},
		{name: "ValidCompounding", input: "2", want: deposit.WithdrawTypeCompounding},
		{name: "InvalidValue", input: "3", wantErr: true},
		{name: "InvalidString", input: "invalid", wantErr: true},
		{name: "EmptyString", input: "", wantErr: true},
		{name: "NegativeNumber", input: "-1", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var wt deposit.WithdrawalType
			err := wt.Set(tt.input)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, wt)
		})
	}
}

func TestWithdrawalType_String(t *testing.T) {
	t.Parallel()
	require.Equal(t, "0", deposit.WithdrawTypeBLS.String())
	require.Equal(t, "1", deposit.WithdrawTypeETH1.String())
	require.Equal(t, "2", deposit.WithdrawTypeCompounding.String())
}

func TestWithdrawalType_Type(t *testing.T) {
	t.Parallel()
	var wt deposit.WithdrawalType
	require.Equal(t, "withdrawal-type", wt.Type())
}
