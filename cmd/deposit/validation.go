package main

import (
	"fmt"
	"path/filepath"

	"github.com/curvegrid/go-deposit"
)

// validateWithdrawalType checks if the withdrawal type is compatible with the presence of a withdrawal address
func validateWithdrawalType(withdrawalType deposit.WithdrawalType, withdrawalAddr deposit.Address) error {
	if withdrawalType == deposit.WithdrawTypeBLS && !withdrawalAddr.IsEmpty() {
		return fmt.Errorf("withdrawal type 0 cannot be used with --withdrawal-addr")
	}
	if withdrawalType != deposit.WithdrawTypeBLS && withdrawalAddr.IsEmpty() {
		return fmt.Errorf("withdrawal type %d requires --withdrawal-addr", withdrawalType)
	}
	return nil
}

// validateAndResolveOutputDir validates output directory and resolves it to absolute path
func validateAndResolveOutputDir(outputDir *string) error {
	absPath, err := filepath.Abs(*outputDir)
	if err != nil {
		return fmt.Errorf("error resolving output directory: %v", err)
	}

	depositDataPath := filepath.Join(absPath, depositDataFileName)
	if err := checkFileExists(depositDataPath); err != nil {
		return fmt.Errorf("cannot proceed: %v", err)
	}

	*outputDir = absPath
	return nil
}
