package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/curvegrid/go-deposit"
	"github.com/stretchr/testify/require"
)

func TestSaveValidatorFiles(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	validator := &deposit.ValidatorKeystore{
		Keystore:     `{"test":"data"}`,
		KeystoreInfo: deposit.KeystoreInfo{PublicKey: "0xabcdef123456"},
	}

	err := saveValidatorFiles(validator, tmpDir)
	require.NoError(t, err)

	keystorePath := filepath.Join(tmpDir, "keystore-abcdef123456.json")
	content, err := os.ReadFile(keystorePath) // nolint:gosec // test code
	require.NoError(t, err)
	require.Equal(t, `{"test":"data"}`, string(content))
}

func TestSaveDepositDataFile(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	depositData := []*deposit.Deposit{
		{PublicKey: "abc123", Amount: 32000000000},
	}

	path, err := saveDepositDataFile(depositData, tmpDir, "deposit_data.json")
	require.NoError(t, err)
	require.Equal(t, filepath.Join(tmpDir, "deposit_data.json"), path)

	content, err := os.ReadFile(path) // nolint:gosec // test code
	require.NoError(t, err)

	var loaded []*deposit.Deposit
	err = json.Unmarshal(content, &loaded)
	require.NoError(t, err)
	require.Len(t, loaded, 1)
	require.Equal(t, "abc123", loaded[0].PublicKey)
	require.Equal(t, uint64(32000000000), loaded[0].Amount)
}

func TestCheckFileExists(t *testing.T) {
	t.Parallel()

	tmpFilePath := filepath.Join(t.TempDir(), "testfile.txt")

	// Check returns no error when file does not exist
	err := checkFileExists(tmpFilePath)
	require.NoError(t, err)

	// Create the file
	err = os.WriteFile(tmpFilePath, []byte("test"), 0600)
	require.NoError(t, err)

	// Check returns error when file exists
	err = checkFileExists(tmpFilePath)
	require.Error(t, err)
}

func TestReadMnemonicFromFile(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		content  string
		wantErr  bool
		expected string
	}{
		{
			name:     "ValidMnemonic",
			content:  "test mnemonic phrase",
			wantErr:  false,
			expected: "test mnemonic phrase",
		},
		{
			name:     "ValidMnemonicWithWhitespace",
			content:  "  test mnemonic phrase  \n",
			wantErr:  false,
			expected: "test mnemonic phrase",
		},
		{
			name:    "EmptyFile",
			wantErr: true,
		},
		{
			name:    "OnlyWhitespace",
			content: "   \n\t  ",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tmpFile := filepath.Join(t.TempDir(), "mnemonic.txt")
			err := os.WriteFile(tmpFile, []byte(tt.content), 0600)
			require.NoError(t, err)

			mnemonic, err := readMnemonicFromFile(tmpFile)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.expected, mnemonic)
		})
	}
}

func TestReadMnemonicFromFile_EdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("FileNotFound", func(t *testing.T) {
		t.Parallel()

		_, err := readMnemonicFromFile("/nonexistent/file.txt")
		require.Error(t, err)
		require.Contains(t, err.Error(), "unable to access mnemonic file")
	})

	t.Run("PermissivePermissions", func(t *testing.T) {
		tmpFile := filepath.Join(t.TempDir(), "mnemonic.txt")
		err := os.WriteFile(tmpFile, []byte("test mnemonic phrase"), 0644) // nolint:gosec // test code
		require.NoError(t, err)

		// Capture stderr
		origStderr := os.Stderr
		r, w, _ := os.Pipe()
		os.Stderr = w

		mnemonic, err := readMnemonicFromFile(tmpFile)

		// Close writer to send EOF, then restore stderr
		_ = w.Close()
		os.Stderr = origStderr

		// Now read captured stderr
		var buf [1024]byte
		n, _ := r.Read(buf[:])
		stderrOutput := string(buf[:n])

		_ = r.Close() // Clean up reader

		require.NoError(t, err)
		require.Equal(t, "test mnemonic phrase", mnemonic)
		require.Contains(t, stderrOutput, "Warning:")
	})
}

func TestReadPasswordFromFile(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		content  string
		wantErr  bool
		expected string
	}{
		{
			name:     "ValidPassword",
			content:  "password123",
			wantErr:  false,
			expected: "password123",
		},
		{
			name:     "PasswordWithWhitespace",
			content:  "  password123  \n",
			wantErr:  false,
			expected: "password123",
		},
		{
			name:    "PasswordTooShort",
			content: "1234567",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tmpFile := filepath.Join(t.TempDir(), "password.txt")
			err := os.WriteFile(tmpFile, []byte(tt.content), 0600)
			require.NoError(t, err)

			password, err := readPasswordFromFile(tmpFile)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.expected, password)
		})
	}
}

func TestReadPasswordFromFile_EdgeCases(t *testing.T) {
	t.Parallel()

	// FileNotFound
	_, err := readPasswordFromFile("/nonexistent/password.txt")
	require.Error(t, err)
	require.Contains(t, err.Error(), "error reading password file")
}

func TestReadFile(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "PlainContent",
			content:  "test content",
			expected: "test content",
		},
		{
			name:     "ContentWithWhitespace",
			content:  "  test content  \n\t",
			expected: "test content",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tmpFile := filepath.Join(t.TempDir(), "test.txt")
			err := os.WriteFile(tmpFile, []byte(tt.content), 0600)
			require.NoError(t, err)

			result, err := readFile(tmpFile)
			require.NoError(t, err)
			require.Equal(t, tt.expected, result)
		})
	}
}

func TestReadFile_EdgeCases(t *testing.T) {
	t.Parallel()

	// FileNotFound
	_, err := readFile("/nonexistent/file.txt")
	require.Error(t, err)
}
