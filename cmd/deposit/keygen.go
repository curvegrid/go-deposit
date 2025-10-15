package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/curvegrid/go-deposit"
	"github.com/spf13/cobra"
)

func generateKeys(cmd *cobra.Command, mnemonic string, cfg *config) error {
	// Ask for password to encrypt keystores
	passphrase, err := getPassword(cmd, cfg, cfg.PasswordReader)
	if err != nil {
		return err
	}

	// Create output directory if it doesn't exist
	if err := os.MkdirAll(cfg.OutputDir, 0750); err != nil {
		return fmt.Errorf("error creating output directory: %v", err)
	}

	// Load network configuration
	netConfig, err := deposit.LoadNetworkConfig(cfg.Chain, cfg.ChainConfigPath)
	if err != nil {
		return fmt.Errorf("error loading network configuration: %v", err)
	}

	// Display chosen withdrawal type
	cmd.Printf("Using withdrawal type: %d\n", cfg.WithdrawalType)

	// Validate the deposit amount
	if cfg.DepositAmount != 0 {
		if cfg.DepositAmount < netConfig.MinDepositAmount {
			return fmt.Errorf("deposit amount %d is less than the minimum required amount %d",
				cfg.DepositAmount, netConfig.MinDepositAmount)
		}

		// Alert the user about upper limits
		if cfg.DepositAmount > netConfig.MaxEffectiveBalanceElectra {
			if !cfg.NonInteractive {
				cmd.Printf("Warning: Deposit amount %d exceeds the max effective balance for Electra %d. Extra amount won't earn rewards.\n",
					cfg.DepositAmount, netConfig.MaxEffectiveBalanceElectra)

				// Ask for confirmation to proceed
				cmd.Print("Continue anyway? (y/n): ")
				confirmation, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
				confirmation = strings.TrimSpace(confirmation)

				if strings.ToLower(confirmation) != "y" && strings.ToLower(confirmation) != "yes" {
					return fmt.Errorf("operation aborted by user")
				}
			} else {
				cmd.Printf("Warning: Deposit amount %d exceeds the max effective balance for Electra %d\n",
					cfg.DepositAmount, netConfig.MaxEffectiveBalanceElectra)
			}
		} else if cfg.DepositAmount > netConfig.MaxEffectiveBalance {
			cmd.Printf("Note: Deposit amount %d exceeds the standard max effective balance %d. This validator will use Electra.\n",
				cfg.DepositAmount, netConfig.MaxEffectiveBalance)
		}
	} else {
		// If deposit amount is not specified, use the minimum activation balance
		cfg.DepositAmount = netConfig.MinActivationBalance
		cmd.Printf("Using default activation balance: %d Gwei\n", cfg.DepositAmount)
	}

	// Display network information
	cmd.Printf("\nNetwork: %s (Chain ID: %d, Fork Version: %x)\n",
		netConfig.ConfigName, netConfig.DepositChainID, netConfig.GenesisForkVersion)
	cmd.Printf("Deposit amount: %d Gwei\n", cfg.DepositAmount)

	cmd.Printf("\nGenerating %d validator keys...\n", cfg.NumValidators)

	// For each validator, generate keys and deposit data
	depositDataSlice := make([]*deposit.Deposit, 0, cfg.NumValidators)

	for i := 0; i < cfg.NumValidators; i++ {
		cmd.Printf("Generating validator %d of %d...\n", i+1, cfg.NumValidators)

		// Derive keys from mnemonic
		keys, err := deposit.DeriveKeysFromMnemonic(mnemonic, i)
		if err != nil {
			return fmt.Errorf("error deriving keys for validator %d: %v", i, err)
		}

		// Generate withdrawal credentials
		withdrawalCredential, err := deposit.GenerateWithdrawalCredential(keys.WithdrawalPublicKey, cfg.WithdrawalType, cfg.WithdrawalAddr)
		if err != nil {
			return fmt.Errorf("error generating withdrawal credentials for validator %d: %v", i, err)
		}

		// Generate validator data
		depositData, keystore, err := deposit.GenerateDepositData(keys, deposit.SignDepositData, deposit.CreateKeystore, withdrawalCredential, passphrase, netConfig, cfg.DepositAmount)
		if err != nil {
			return fmt.Errorf("error generating validator %d: %v", i, err)
		}

		// Save validator files
		if err := saveValidatorFiles(keystore, cfg.OutputDir); err != nil {
			return fmt.Errorf("error saving validator %d files: %v", i, err)
		}

		// Add to deposit data list
		depositData.DepositCLIVersion = version
		depositDataSlice = append(depositDataSlice, depositData)
	}

	// Save deposit data file
	depositDataPath, err := saveDepositDataFile(depositDataSlice, cfg.OutputDir, depositDataFileName)
	if err != nil {
		return fmt.Errorf("error saving deposit data: %v", err)
	}

	cmd.Printf("\n✓ %d validator keys generated and saved to %s\n", cfg.NumValidators, cfg.OutputDir)
	cmd.Printf("✓ Deposit data saved to %s\n", depositDataPath)
	cmd.Printf("✓ Network: %s (Chain ID: %d)\n", netConfig.ConfigName, netConfig.DepositChainID)
	cmd.Printf("✓ Deposit amount: %d Gwei\n", cfg.DepositAmount)

	cmd.Println("\nNext steps:")
	cmd.Println("1. Import your keystores into your preferred Ethereum validator client")
	cmd.Println("2. Upload the deposit_data.json file to the Ethereum launchpad")
	cmd.Println("3. Follow the instructions on the launchpad to complete your deposit")

	return nil
}
