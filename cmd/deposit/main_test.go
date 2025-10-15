package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/curvegrid/go-deposit/internal/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCommand(t *testing.T) {
	passwordFileDir := t.TempDir()
	passwordFile := filepath.Join(passwordFileDir, "password.txt")
	writeFile(t, passwordFile, "test-password-123")

	tests := []cmdTest{
		{
			name:    "NonInteractive",
			args:    []string{"new", "--non-interactive", "--password-file", passwordFile, "--output-dir", "{tmpDir}"},
			outputs: []string{"validator keys generated"},
			mocks: mocks{
				mnemonic: func([]byte) (string, error) { return test.Mnemonic, nil },
			},
			validate: func(t *testing.T, tmpDir string) {
				assert.FileExists(t, filepath.Join(tmpDir, "deposit_data.json"))
				assertFileContains(t, filepath.Join(tmpDir, "mnemonic.txt"), test.Mnemonic)
			},
		},
		{
			name:    "Interactive",
			args:    []string{"new", "--output-dir", "{tmpDir}"},
			outputs: []string{"Your mnemonic recovery phrase", "validator keys generated"},
			mocks: mocks{
				mnemonic: func([]byte) (string, error) { return test.Mnemonic, nil },
				password: func() ([]byte, error) { return []byte("test-password-123"), nil },
				stdin:    []string{"y"},
			},
			validate: func(t *testing.T, tmpDir string) {
				assert.FileExists(t, filepath.Join(tmpDir, "deposit_data.json"))
				assert.NoFileExists(t, filepath.Join(tmpDir, "mnemonic.txt"))
			},
		},
		{
			name:    "AbortMnemonicConfirmation",
			args:    []string{"new", "--output-dir", "{tmpDir}"},
			outputs: []string{"Your mnemonic recovery phrase", "operation aborted"},
			wantErr: true,
			mocks: mocks{
				mnemonic: func([]byte) (string, error) { return test.Mnemonic, nil },
				stdin:    []string{"n"},
			},
		},
		{
			name:    "NonInteractive_MnemonicFileExists",
			args:    []string{"new", "--non-interactive", "--password-file", passwordFile, "--output-dir", "{tmpDir}"},
			outputs: []string{"cannot proceed", "already exists"},
			wantErr: true,
			mocks: mocks{
				mnemonic: func([]byte) (string, error) { return test.Mnemonic, nil },
			},
			setup: func(t *testing.T, tmpDir string) {
				// Pre-create mnemonic.txt file to trigger the error
				mnemonicPath := filepath.Join(tmpDir, "mnemonic.txt")
				writeFile(t, mnemonicPath, "existing mnemonic")
			},
		},
		{
			name:    "ErrorGeneratingMnemonic",
			args:    []string{"new", "--non-interactive", "--password-file", passwordFile, "--output-dir", "{tmpDir}"},
			outputs: []string{"error generating mnemonic"},
			wantErr: true,
			mocks: mocks{
				mnemonic: func([]byte) (string, error) {
					return "", fmt.Errorf("error")
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCommandTest(t, tt)
		})
	}
}

func TestExistingCommand(t *testing.T) {
	passwordFileDir := t.TempDir()
	passwordFile := filepath.Join(passwordFileDir, "password.txt")
	writeFile(t, passwordFile, "test-password-123")

	mnemonicFileDir := t.TempDir()
	mnemonicFile := filepath.Join(mnemonicFileDir, "mnemonic.txt")
	writeFile(t, mnemonicFile, test.Mnemonic)

	tests := []cmdTest{
		{
			name:    "NonInteractive_EnvVar",
			args:    []string{"existing", "--non-interactive", "--password-file", passwordFile, "--output-dir", "{tmpDir}"},
			outputs: []string{"validator keys generated"},
			mocks: mocks{
				env: map[string]string{"DEPOSIT_MNEMONIC": test.Mnemonic},
			},
			validate: func(t *testing.T, tmpDir string) {
				assert.FileExists(t, filepath.Join(tmpDir, "deposit_data.json"))
			},
		},
		{
			name:    "NonInteractive_MnemonicFile",
			args:    []string{"existing", "--non-interactive", "--password-file", passwordFile, "--mnemonic-file", mnemonicFile, "--output-dir", "{tmpDir}"},
			outputs: []string{"validator keys generated"},
			validate: func(t *testing.T, tmpDir string) {
				assert.FileExists(t, filepath.Join(tmpDir, "deposit_data.json"))
			},
		},
		{
			name:    "Interactive",
			args:    []string{"existing", "--output-dir", "{tmpDir}"},
			outputs: []string{"Please enter your mnemonic phrase", "validator keys generated"},
			mocks: mocks{
				password: func() ([]byte, error) { return []byte("test-password-123"), nil },
				stdin:    []string{test.Mnemonic},
			},
			validate: func(t *testing.T, tmpDir string) {
				assert.FileExists(t, filepath.Join(tmpDir, "deposit_data.json"))
			},
		},
		{
			name:    "NonInteractive_NoMnemonicSource",
			args:    []string{"existing", "--non-interactive", "--password-file", passwordFile, "--output-dir", "{tmpDir}"},
			outputs: []string{"mnemonic must be provided via"},
			wantErr: true,
		},
		{
			name:    "InvalidMnemonic",
			args:    []string{"existing", "--non-interactive", "--password-file", passwordFile, "--output-dir", "{tmpDir}"},
			outputs: []string{"invalid mnemonic"},
			wantErr: true,
			mocks: mocks{
				env: map[string]string{"DEPOSIT_MNEMONIC": "invalid mnemonic phrase"},
			},
		},
		{
			name:    "MnemonicFileNotFound",
			args:    []string{"existing", "--non-interactive", "--password-file", passwordFile, "--mnemonic-file", "/nonexistent/mnemonic.txt", "--output-dir", "{tmpDir}"},
			outputs: []string{"error"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCommandTest(t, tt)
		})
	}
}

// cmdTest defines a test case for CLI commands
type cmdTest struct {
	name     string
	args     []string
	mocks    mocks
	wantErr  bool
	outputs  []string // expected substrings in output (stderr/stdout)
	setup    func(t *testing.T, tmpDir string)
	validate func(t *testing.T, tmpDir string)
}

type mocks struct {
	mnemonic func([]byte) (string, error)
	password func() ([]byte, error)
	stdin    []string
	env      map[string]string
}

// runCommandTest runs the command test with given arguments
func runCommandTest(t *testing.T, test cmdTest) {
	t.Helper()

	configModifiers := []configModifier{}
	if test.mocks.mnemonic != nil {
		configModifiers = append(configModifiers, setMnemonicGenerator(test.mocks.mnemonic))
	}
	if test.mocks.password != nil {
		configModifiers = append(configModifiers, setPasswordReader(test.mocks.password))
	}

	if test.mocks.env != nil {
		for k, v := range test.mocks.env {
			t.Setenv(k, v)
		}
	}

	tmpDir := t.TempDir()
	for i, arg := range test.args {
		test.args[i] = strings.ReplaceAll(arg, "{tmpDir}", tmpDir)
	}

	// Run setup if provided
	if test.setup != nil {
		test.setup(t, tmpDir)
	}

	capturedOutput := &bytes.Buffer{}

	// Create and execute command
	cmd := newRootCommand(configModifiers...)
	cmd.SetArgs(test.args)
	cmd.SetOut(capturedOutput)
	cmd.SetErr(capturedOutput)

	// Setup stdin if provided
	if test.mocks.stdin != nil {
		input := strings.Join(test.mocks.stdin, "\n") + "\n"
		cmd.SetIn(strings.NewReader(input))
	}

	err := cmd.Execute()

	// Check output
	for _, substr := range test.outputs {
		assert.Contains(t, capturedOutput.String(), substr)
	}

	// Check error
	if test.wantErr {
		require.Error(t, err)
		return
	}
	require.NoError(t, err)

	// Custom validation
	if test.validate != nil {
		test.validate(t, tmpDir)
	}
}

func writeFile(t *testing.T, file, content string) {
	t.Helper()
	dir := filepath.Dir(file)
	if err := os.MkdirAll(dir, 0750); err != nil {
		t.Fatalf("failed to create directory: %v", err)
	}
	if err := os.WriteFile(file, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}
}

func assertFileContains(t *testing.T, file, substr string) {
	t.Helper()
	content, err := os.ReadFile(file) // nolint:gosec // test code
	require.NoError(t, err, "failed to read file %s", file)
	assert.Contains(t, string(content), substr)
}
