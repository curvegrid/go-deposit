package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/curvegrid/go-deposit"
)

// saveValidatorFiles saves validator keystore to disk
func saveValidatorFiles(validator *deposit.ValidatorKeystore, outputDir string) error {
	// Save validator keystore
	keystorePath := filepath.Join(outputDir, fmt.Sprintf("keystore-%s.json", validator.KeystoreInfo.PublicKey[2:]))
	err := os.WriteFile(keystorePath, []byte(validator.Keystore), 0600)
	if err != nil {
		return fmt.Errorf("failed to save keystore file: %v", err)
	}

	return nil
}

// saveDepositDataFile saves deposit data to a JSON file
func saveDepositDataFile(depositData []*deposit.Deposit, outputDir, filename string) (string, error) {
	// Create output directory if it doesn't exist
	if err := os.MkdirAll(outputDir, 0750); err != nil {
		return "", fmt.Errorf("error creating output directory: %v", err)
	}

	// Generate file path with fixed filename
	depositDataPath := filepath.Join(outputDir, filename)

	// Marshal to JSON
	jsonData, err := json.MarshalIndent(depositData, "", "  ")
	if err != nil {
		return "", fmt.Errorf("error marshaling deposit data: %v", err)
	}

	// Write to file (existence check is handled early in main.go)
	err = os.WriteFile(depositDataPath, jsonData, 0600)
	if err != nil {
		return "", fmt.Errorf("error writing deposit data: %v", err)
	}

	return depositDataPath, nil
}

// readMnemonicFromFile reads a mnemonic from a file and validates file permissions
func readMnemonicFromFile(filePath string) (string, error) {
	// Get file info to check permissions
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return "", fmt.Errorf("unable to access mnemonic file: %v", err)
	}

	// Check file permissions and warn if too permissive
	mode := fileInfo.Mode()
	if mode&0077 != 0 { // Check if group/other have any permissions
		fmt.Fprintf(os.Stderr, "⚠️  Warning: Mnemonic file '%s' has permissive permissions (%s). Consider setting permissions to 0600 for better security.\n", filePath, mode)
	}

	// Read and trim the file
	mnemonic, err := readFile(filePath)
	if err != nil {
		return "", fmt.Errorf("error reading mnemonic file: %v", err)
	}

	if mnemonic == "" {
		return "", fmt.Errorf("mnemonic file is empty")
	}

	return mnemonic, nil
}

// readPasswordFromFile reads a password from a file and validates it
func readPasswordFromFile(filePath string) (string, error) {
	// Read and trim the file
	password, err := readFile(filePath)
	if err != nil {
		return "", fmt.Errorf("error reading password file: %v", err)
	}

	if len(password) < 8 {
		return "", fmt.Errorf("password in file must be at least 8 characters long")
	}

	return password, nil
}

// readFile reads a file, cleans the path, and trims whitespace
func readFile(filePath string) (string, error) {
	filePath = filepath.Clean(filePath)
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(content)), nil
}

// checkFileExists checks if a file exists and returns an error if it does
func checkFileExists(filePath string) error {
	if _, err := os.Stat(filePath); err == nil {
		return fmt.Errorf("file already exists: %s", filePath)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("error checking file existence: %v", err)
	}
	return nil
}
