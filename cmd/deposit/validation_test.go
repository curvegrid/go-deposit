package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/curvegrid/go-deposit"
	"github.com/curvegrid/go-deposit/internal/test"
	"github.com/stretchr/testify/require"
)

func TestValidateWithdrawalType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		withdrawalType deposit.WithdrawalType
		withdrawalAddr deposit.Address
		wantErr        bool
	}{
		{
			name:           "BLSWithoutAddress",
			withdrawalType: deposit.WithdrawTypeBLS,
			wantErr:        false,
		},
		{
			name:           "BLSWithAddress",
			withdrawalType: deposit.WithdrawTypeBLS,
			withdrawalAddr: deposit.MustAddress(test.Account1Address),
			wantErr:        true,
		},
		{
			name:           "NonBLSWithoutAddress",
			withdrawalType: deposit.WithdrawTypeETH1,
			wantErr:        true,
		},
		{
			name:           "NonBLSWithAddress",
			withdrawalType: deposit.WithdrawTypeETH1,
			withdrawalAddr: deposit.MustAddress(test.Account1Address),
			wantErr:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := validateWithdrawalType(tt.withdrawalType, tt.withdrawalAddr)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestValidateAndResolveOutputDir(t *testing.T) {
	tmpDir := t.TempDir()
	outputDir := tmpDir

	// Validate succeeds when deposit_data.json does not exist
	err := validateAndResolveOutputDir(&outputDir)
	require.NoError(t, err)
	require.True(t, filepath.IsAbs(outputDir))

	// Create deposit_data.json
	depositDataPath := filepath.Join(tmpDir, depositDataFileName)
	err = os.WriteFile(depositDataPath, []byte("{}"), 0600)
	require.NoError(t, err)

	// Validate returns error when deposit_data.json exists
	err = validateAndResolveOutputDir(&outputDir)
	require.Error(t, err)
	require.Contains(t, err.Error(), "file already exists")
}
