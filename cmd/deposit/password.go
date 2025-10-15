package main

import (
	"fmt"
	"os"
	"syscall"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// PasswordReader is a function type for reading passwords
type PasswordReader func() ([]byte, error)

func getPassword(cmd *cobra.Command, cfg *config, reader PasswordReader) (string, error) {
	if reader == nil {
		reader = readPasswordFromStdin
	}

	// Check environment variable first
	if envPass := os.Getenv("DEPOSIT_PASSWORD"); envPass != "" {
		if len(envPass) < 8 {
			return "", fmt.Errorf("password from environment variable must be at least 8 characters long")
		}
		return envPass, nil
	}

	// Check password file path from flag
	if cfg.PasswordFile != "" {
		return readPasswordFromFile(cfg.PasswordFile)
	}

	if cfg.NonInteractive {
		return "", fmt.Errorf("password file must be provided via --password-file flag or password via DEPOSIT_PASSWORD environment variable in non-interactive mode")
	}

	// Interactive password prompt
	cmd.Print("\nEnter password to encrypt your validator keystores (min 8 characters): ")
	pass, err := reader()
	if err != nil {
		return "", fmt.Errorf("error reading password: %v", err)
	}
	cmd.Println()

	// Validate password length
	if len(pass) < 8 {
		return "", fmt.Errorf("password must be at least 8 characters long")
	}

	// Confirm password in interactive mode
	cmd.Print("Confirm password: ")
	confirmPass, err := reader()
	if err != nil {
		return "", fmt.Errorf("error reading password confirmation: %v", err)
	}
	cmd.Println()

	// Check if passwords match
	if string(pass) != string(confirmPass) {
		return "", fmt.Errorf("passwords do not match")
	}

	return string(pass), nil
}

func readPasswordFromStdin() ([]byte, error) {
	return term.ReadPassword(int(syscall.Stdin))
}
