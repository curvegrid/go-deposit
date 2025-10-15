package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/curvegrid/go-deposit"
	"github.com/curvegrid/go-deposit/internal/test"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateKeys(t *testing.T) {
	validPassword := "godeposit"

	tests := []generateKeysTest{
		{
			name:     "SingleValidator",
			mnemonic: test.Mnemonic,
			cfg: &config{
				NumValidators:  1,
				WithdrawalAddr: deposit.MustAddress(test.Account1Address),
				WithdrawalType: deposit.WithdrawTypeETH1,
				Chain:          "mainnet",
				DepositAmount:  32000000000,
				NonInteractive: true,
			},
			password: validPassword,
			outputs: []string{
				"Using withdrawal type: 1",
				"Network: mainnet",
				"Deposit amount: 32000000000 Gwei",
				"Generating 1 validator keys",
				"1 validator keys generated",
			},
			validate: func(t *testing.T, outputDir string) {
				assertValidatorFilesExist(t, outputDir, 1)
			},
		},
		{
			name:     "MultipleValidators",
			mnemonic: test.Mnemonic,
			cfg: &config{
				NumValidators:  3,
				WithdrawalAddr: deposit.MustAddress(test.Account1Address),
				WithdrawalType: deposit.WithdrawTypeETH1,
				Chain:          "mainnet",
				DepositAmount:  32000000000,
				NonInteractive: true,
			},
			password: validPassword,
			outputs: []string{
				"Using withdrawal type: 1",
				"Generating 3 validator keys",
				"3 validator keys generated",
			},
			validate: func(t *testing.T, outputDir string) {
				assertValidatorFilesExist(t, outputDir, 3)
			},
		},
		{
			name:     "InvalidChain",
			mnemonic: test.Mnemonic,
			cfg: &config{
				NumValidators:  1,
				WithdrawalAddr: deposit.MustAddress(test.Account1Address),
				WithdrawalType: deposit.WithdrawTypeETH1,
				Chain:          "invalid-chain",
				DepositAmount:  32000000000,
				NonInteractive: true,
			},
			password: validPassword,
			wantErr:  "error loading network configuration",
		},
		{
			name:     "ShortPassword",
			mnemonic: test.Mnemonic,
			cfg: &config{
				NumValidators:  1,
				WithdrawalAddr: deposit.MustAddress(test.Account1Address),
				WithdrawalType: deposit.WithdrawTypeETH1,
				Chain:          "mainnet",
				DepositAmount:  32000000000,
				NonInteractive: true,
			},
			wantErr: "must be provided via --password-file",
		},
		{
			name:     "DepositAmountTooLow",
			mnemonic: test.Mnemonic,
			cfg: &config{
				NumValidators:  1,
				WithdrawalAddr: deposit.MustAddress(test.Account1Address),
				WithdrawalType: deposit.WithdrawTypeETH1,
				Chain:          "mainnet",
				DepositAmount:  100, // Less than minimum (1000000000)
				NonInteractive: true,
			},
			password: validPassword,
			wantErr:  "is less than the minimum required amount",
		},
		{
			name:     "DefaultDepositAmount",
			mnemonic: test.Mnemonic,
			cfg: &config{
				NumValidators:  1,
				WithdrawalAddr: deposit.MustAddress(test.Account1Address),
				WithdrawalType: deposit.WithdrawTypeETH1,
				Chain:          "mainnet",
				DepositAmount:  0, // Use default
				NonInteractive: true,
			},
			password: validPassword,
			outputs: []string{
				"Using default activation balance:",
			},
			validate: func(t *testing.T, outputDir string) {
				assertValidatorFilesExist(t, outputDir, 1)
			},
		},
		{
			name:     "DepositAmountExceedsMaxEffectiveBalance",
			mnemonic: test.Mnemonic,
			cfg: &config{
				NumValidators:  1,
				WithdrawalAddr: deposit.MustAddress(test.Account1Address),
				WithdrawalType: deposit.WithdrawTypeETH1,
				Chain:          "mainnet",
				DepositAmount:  33000000000, // 33 ETH (exceeds 32 ETH but not Electra limit)
				NonInteractive: true,
			},
			password: validPassword,
			outputs: []string{
				"Note: Deposit amount 33000000000 exceeds the standard max effective balance",
				"This validator will use Electra",
			},
			validate: func(t *testing.T, outputDir string) {
				assertValidatorFilesExist(t, outputDir, 1)
			},
		},
		{
			name:     "DepositAmountExceedsMaxEffectiveBalanceElectra",
			mnemonic: test.Mnemonic,
			cfg: &config{
				NumValidators:  1,
				WithdrawalAddr: deposit.MustAddress(test.Account1Address),
				WithdrawalType: deposit.WithdrawTypeETH1,
				Chain:          "mainnet",
				DepositAmount:  2050000000000, // 2050 ETH (exceeds Electra limit of 2048)
				NonInteractive: true,
			},
			password: validPassword,
			outputs: []string{
				"Warning: Deposit amount 2050000000000 exceeds the max effective balance for Electra",
			},
			validate: func(t *testing.T, outputDir string) {
				assertValidatorFilesExist(t, outputDir, 1)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runGenerateKeysTest(t, tt)
		})
	}
}

func TestGenerateKeysDepositLimitConfirmation(t *testing.T) {
	validPassword := "godeposit"
	tests := []generateKeysTest{
		{
			name:     "ConfirmYes",
			mnemonic: test.Mnemonic,
			cfg: &config{
				NumValidators:  1,
				WithdrawalAddr: deposit.MustAddress(test.Account1Address),
				WithdrawalType: deposit.WithdrawTypeETH1,
				Chain:          "mainnet",
				DepositAmount:  2050000000000, // Exceeds Electra limit
				NonInteractive: false,
			},
			password: validPassword,
			stdin:    "y\n",
			outputs: []string{
				"Warning: Deposit amount 2050000000000 exceeds the max effective balance for Electra",
				"Extra amount won't earn rewards",
				"Continue anyway? (y/n):",
			},
			validate: func(t *testing.T, outputDir string) {
				assertValidatorFilesExist(t, outputDir, 1)
			},
		},
		{
			name:     "ConfirmYesWord",
			mnemonic: test.Mnemonic,
			cfg: &config{
				NumValidators:  1,
				WithdrawalAddr: deposit.MustAddress(test.Account1Address),
				WithdrawalType: deposit.WithdrawTypeETH1,
				Chain:          "mainnet",
				DepositAmount:  2050000000000, // Exceeds Electra limit
				NonInteractive: false,
			},
			password: validPassword,
			stdin:    "yes\n",
			outputs: []string{
				"Continue anyway? (y/n):",
			},
			validate: func(t *testing.T, outputDir string) {
				assertValidatorFilesExist(t, outputDir, 1)
			},
		},
		{
			name:     "ConfirmNo",
			mnemonic: test.Mnemonic,
			cfg: &config{
				NumValidators:  1,
				WithdrawalAddr: deposit.MustAddress(test.Account1Address),
				WithdrawalType: deposit.WithdrawTypeETH1,
				Chain:          "mainnet",
				DepositAmount:  2050000000000, // Exceeds Electra limit
				NonInteractive: false,
			},
			password: validPassword,
			stdin:    "n\n",
			outputs: []string{
				"Continue anyway? (y/n):",
			},
			wantErr: "operation aborted by user",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runGenerateKeysTest(t, tt)
		})
	}
}

func assertValidatorFilesExist(t *testing.T, outputDir string, numValidators int) {
	t.Helper()
	depositDataPath := filepath.Join(outputDir, "deposit_data.json")
	require.FileExists(t, depositDataPath)

	files, err := filepath.Glob(filepath.Join(outputDir, "keystore-*.json"))
	require.NoError(t, err)
	assert.Len(t, files, numValidators)

	data, err := os.ReadFile(depositDataPath) // nolint:gosec // test code
	require.NoError(t, err)

	var depositData []deposit.Deposit
	err = json.Unmarshal(data, &depositData)
	require.NoError(t, err)
	assert.Len(t, depositData, numValidators)
}

type generateKeysTest struct {
	name     string
	mnemonic string
	cfg      *config
	password string
	stdin    string
	outputs  []string
	wantErr  string
	validate func(t *testing.T, outputDir string)
}

func runGenerateKeysTest(t *testing.T, tt generateKeysTest) {
	t.Helper()

	// Setup tmpDir and password
	tmpDir := t.TempDir()
	tt.cfg.OutputDir = tmpDir
	if tt.password != "" {
		t.Setenv("DEPOSIT_PASSWORD", tt.password)
	}

	// Run command
	cmd := &cobra.Command{}
	outputBuf := &bytes.Buffer{}
	cmd.SetOut(outputBuf)

	// Setup stdin if needed
	if tt.stdin != "" {
		cmd.SetIn(strings.NewReader(tt.stdin))
	}

	err := generateKeys(cmd, tt.mnemonic, tt.cfg)

	// Check outputs
	output := outputBuf.String()
	for _, substr := range tt.outputs {
		assert.Contains(t, output, substr)
	}

	// Check error
	if tt.wantErr != "" {
		require.Error(t, err)
		assert.Contains(t, err.Error(), tt.wantErr)
		return
	}
	require.NoError(t, err)

	// Custom validation
	if tt.validate != nil {
		tt.validate(t, tmpDir)
	}
}
