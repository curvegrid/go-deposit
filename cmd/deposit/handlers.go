package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tyler-smith/go-bip39"
)

func generateNewMnemonic(cmd *cobra.Command, _ []string, cfg *config) error {
	// In non-interactive mode, also check if mnemonic.txt already exists
	if cfg.NonInteractive {
		mnemonicPath := filepath.Join(cfg.OutputDir, mnemonicFileName)
		if err := checkFileExists(mnemonicPath); err != nil {
			return fmt.Errorf("cannot proceed: %v", err)
		}
	}

	// Generate new entropy (256 bits = 32 bytes = 24 word mnemonic)
	entropy, err := bip39.NewEntropy(256)
	if err != nil {
		return fmt.Errorf("error generating entropy: %v", err)
	}

	// Convert entropy to mnemonic
	mnemonicGenerator := bip39.NewMnemonic
	if cfg.MnemonicGenerator != nil {
		mnemonicGenerator = cfg.MnemonicGenerator
	}
	mnemonic, err := mnemonicGenerator(entropy)
	if err != nil {
		return fmt.Errorf("error generating mnemonic: %v", err)
	}

	if !cfg.NonInteractive {
		cmd.Println("\n🔐 Your mnemonic recovery phrase:")
		cmd.Printf("\n%s\n\n", mnemonic)
		cmd.Println("⚠️  IMPORTANT: This mnemonic is the ONLY way to recover your validator keys.")
		cmd.Println("⚠️  Please write it down and store it safely in multiple secure locations.")
		cmd.Println("⚠️  DO NOT SHARE your mnemonic, it's a secret!")

		// Ask for confirmation that user has written down the mnemonic
		cmd.Print("\nPlease confirm you've written down your mnemonic (y/n): ")
		confirmation, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
		confirmation = strings.TrimSpace(confirmation)

		if strings.ToLower(confirmation) != "y" && strings.ToLower(confirmation) != "yes" {
			return fmt.Errorf("operation aborted: user chose not to confirm mnemonic storage")
		}
	} else {
		// In non-interactive mode, write mnemonic to file and print to stdout
		cmd.Println(mnemonic)

		// Create output directory if it doesn't exist
		if err := os.MkdirAll(cfg.OutputDir, 0750); err != nil {
			return fmt.Errorf("error creating output directory: %v", err)
		}

		// Write mnemonic to file with secure permissions (we already checked it doesn't exist)
		mnemonicPath := filepath.Join(cfg.OutputDir, mnemonicFileName)
		if err := os.WriteFile(mnemonicPath, []byte(mnemonic+"\n"), 0600); err != nil {
			return fmt.Errorf("error writing mnemonic file: %v", err)
		}

		cmd.Printf("Mnemonic saved to: %s\n", mnemonicPath)
	}

	// Process the mnemonic to generate validator keys
	return generateKeys(cmd, mnemonic, cfg)
}

func useExistingMnemonic(cmd *cobra.Command, _ []string, cfg *config) error {
	var mnemonic string
	var err error

	// Priority 1: Check for DEPOSIT_MNEMONIC environment variable
	if envMnemonic := os.Getenv("DEPOSIT_MNEMONIC"); envMnemonic != "" {
		mnemonic = strings.TrimSpace(envMnemonic)
	} else if cfg.MnemonicFile != "" {
		// Priority 2: Read from mnemonic file
		mnemonic, err = readMnemonicFromFile(cfg.MnemonicFile)
		if err != nil {
			return fmt.Errorf("error: %v", err)
		}
	} else if cfg.NonInteractive {
		// Priority 3: Error in non-interactive mode if no other input methods provided
		return fmt.Errorf("in non-interactive mode, mnemonic must be provided via: 1. DEPOSIT_MNEMONIC environment variable, or 2. --mnemonic-file flag")
	} else {
		// Priority 4: Interactive prompt (only in interactive mode)
		cmd.Print("Please enter your mnemonic phrase: ")
		var input string
		input, err = bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
		if err != nil {
			return fmt.Errorf("error reading mnemonic: %v", err)
		}
		mnemonic = strings.TrimSpace(input)
	}

	// Validate mnemonic
	if !bip39.IsMnemonicValid(mnemonic) {
		return fmt.Errorf("invalid mnemonic provided")
	}

	// Process the mnemonic to generate validator keys
	return generateKeys(cmd, mnemonic, cfg)
}
