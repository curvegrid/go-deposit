package main

import (
	"fmt"
	"strings"

	"github.com/curvegrid/go-deposit"
	"github.com/spf13/cobra"
)

func newRootCommand(modifiers ...configModifier) *cobra.Command {
	cfg := &config{}

	// Apply any provided config modifiers (e.g., for testing)
	for _, modifier := range modifiers {
		modifier(cfg)
	}

	rootCmd := &cobra.Command{
		Use:          "deposit",
		Short:        "Ethereum staking deposit CLI",
		Long:         `CLI tool to generate validator keys and deposit data for Ethereum and compatible networks.`,
		Version:      version,
		SilenceUsage: true,
		CompletionOptions: cobra.CompletionOptions{
			HiddenDefaultCmd: true,
		},
		PersistentPreRunE: func(_ *cobra.Command, _ []string) error {
			if err := validateWithdrawalType(cfg.WithdrawalType, cfg.WithdrawalAddr); err != nil {
				return err
			}
			return validateAndResolveOutputDir(&cfg.OutputDir)
		},
	}

	// Get available networks for help text
	networks := strings.Join(deposit.GetBuiltinNetworks(), ", ")

	// Bind flags to local variables
	rootCmd.PersistentFlags().IntVar(&cfg.NumValidators, "num-validators", 1, "Number of validators to generate")
	rootCmd.PersistentFlags().Var(&cfg.WithdrawalAddr, "withdrawal-addr", "Ethereum address for withdrawals (highly recommended)")
	rootCmd.PersistentFlags().Var(&cfg.WithdrawalType, "withdrawal-type", "Withdrawal type (0=BLS locked, 1=execution address, 2=compounding); required when --withdrawal-addr is set")
	rootCmd.PersistentFlags().StringVar(&cfg.Chain, "chain", "mainnet", fmt.Sprintf("Built-in network preset to use (%s)", networks))
	rootCmd.PersistentFlags().StringVar(&cfg.ChainConfigPath, "chain-config", "", "Path to a custom network configuration file (overrides --chain)")
	rootCmd.PersistentFlags().StringVar(&cfg.OutputDir, "output-dir", ".", "Output directory for validator keys")
	rootCmd.PersistentFlags().Uint64Var(&cfg.DepositAmount, "amount", 0, "Deposit amount in Gwei (defaults to MIN_ACTIVATION_BALANCE from config)")
	rootCmd.PersistentFlags().StringVar(&cfg.PasswordFile, "password-file", "", "Path to file containing the password for encrypting keystores")
	rootCmd.PersistentFlags().BoolVar(&cfg.NonInteractive, "non-interactive", false, "Run in non-interactive mode")
	rootCmd.PersistentFlags().StringVar(&cfg.MnemonicFile, "mnemonic-file", "", "Path to file containing the mnemonic phrase")

	// Hide help command to simplify output
	rootCmd.SetHelpCommand(&cobra.Command{Hidden: true})

	// New mnemonic command - closure captures local variables
	newCmd := &cobra.Command{
		Use:   "new",
		Short: "Generate a new mnemonic and validator keys",
		RunE: func(cmd *cobra.Command, args []string) error {
			return generateNewMnemonic(cmd, args, cfg)
		},
	}

	// Existing mnemonic command - closure captures local variables
	existingCmd := &cobra.Command{
		Use:   "existing",
		Short: "Use an existing mnemonic to generate validator keys",
		RunE: func(cmd *cobra.Command, args []string) error {
			return useExistingMnemonic(cmd, args, cfg)
		},
	}

	rootCmd.AddCommand(newCmd)
	rootCmd.AddCommand(existingCmd)

	return rootCmd
}
