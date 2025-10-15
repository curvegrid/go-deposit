package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetPassword(t *testing.T) {
	tmpDir := t.TempDir()

	validFile := filepath.Join(tmpDir, "valid.txt")
	shortFile := filepath.Join(tmpDir, "short.txt")

	validPassword := "valid_password"

	require.NoError(t, os.WriteFile(validFile, []byte(validPassword), 0600))
	require.NoError(t, os.WriteFile(shortFile, []byte("short"), 0600))

	tests := []struct {
		name           string
		env            string
		passwordFile   string
		nonInteractive bool
		passwords      []passwordRead
		want           string
		wantErr        string
	}{
		{
			name: "EnvValid",
			env:  validPassword,
			want: validPassword,
		},
		{
			name:    "EnvTooShort",
			env:     "short",
			wantErr: "must be at least 8 characters",
		},
		{
			name:         "EnvOverridesFile",
			env:          validPassword,
			passwordFile: validFile,
			want:         validPassword,
		},
		{
			name:         "FileValid",
			passwordFile: validFile,
			want:         validPassword,
		},
		{
			name:         "FileTooShort",
			passwordFile: shortFile,
			wantErr:      "must be at least 8 characters",
		},
		{
			name:         "FileNotFound",
			passwordFile: "/no/file",
			wantErr:      "error reading password file",
		},
		{
			name:           "NonInteractiveNoSource",
			nonInteractive: true,
			wantErr:        "must be provided via --password-file",
		},
		{
			name:      "InteractiveValid",
			passwords: []passwordRead{{validPassword, nil}, {validPassword, nil}},
			want:      validPassword,
		},
		{
			name:      "InteractiveTooShort",
			passwords: []passwordRead{{"short", nil}},
			wantErr:   "must be at least 8 characters",
		},
		{
			name:      "InteractiveReadError",
			passwords: []passwordRead{{"", fmt.Errorf("test error")}},
			wantErr:   "error reading password",
		},
		{
			name:      "InteractiveMismatch",
			passwords: []passwordRead{{validPassword, nil}, {"mismatch_pass", nil}},
			wantErr:   "passwords do not match",
		},
		{
			name:      "InteractiveConfirmError",
			passwords: []passwordRead{{validPassword, nil}, {"", fmt.Errorf("test error")}},
			wantErr:   "error reading password confirmation",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.env != "" {
				t.Setenv("DEPOSIT_PASSWORD", tt.env)
			}

			cmd := &cobra.Command{}
			cmd.SetOut(&bytes.Buffer{}) // Discard output to avoid test noise
			cfg := &config{PasswordFile: tt.passwordFile, NonInteractive: tt.nonInteractive}

			got, err := getPassword(cmd, cfg, mockPasswordReader(tt.passwords))

			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

type passwordRead struct {
	pass string
	err  error
}

func mockPasswordReader(reads []passwordRead) func() ([]byte, error) {
	return func() ([]byte, error) {
		if len(reads) == 0 {
			return nil, fmt.Errorf("no more reads configured")
		}
		r := reads[0]
		reads = reads[1:]
		return []byte(r.pass), r.err
	}
}
