package main

import "github.com/curvegrid/go-deposit"

// config holds all CLI flag values
type config struct {
	NumValidators   int
	WithdrawalAddr  deposit.Address
	WithdrawalType  deposit.WithdrawalType
	Chain           string
	ChainConfigPath string
	OutputDir       string
	DepositAmount   uint64
	PasswordFile    string
	NonInteractive  bool
	MnemonicFile    string

	// Optional custom functions
	PasswordReader    PasswordReader               // Keystore password reader function
	MnemonicGenerator func([]byte) (string, error) // BIP39 mnemonic generator function
}

type configModifier func(*config)

func setPasswordReader(reader PasswordReader) configModifier {
	return func(cfg *config) {
		cfg.PasswordReader = reader
	}
}

func setMnemonicGenerator(generator func([]byte) (string, error)) configModifier {
	return func(cfg *config) {
		cfg.MnemonicGenerator = generator
	}
}

const (
	depositDataFileName = "deposit_data.json"
	mnemonicFileName    = "mnemonic.txt"
)
