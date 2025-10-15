package deposit

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/OffchainLabs/prysm/v6/config/params"
)

// GetBuiltinNetworks returns the list of built-in network names
func GetBuiltinNetworks() []string {
	return []string{"mainnet", "sepolia", "holesky", "hoodi"}
}

// IsBuiltinNetwork checks if a network name is built-in
func IsBuiltinNetwork(name string) bool {
	for _, network := range GetBuiltinNetworks() {
		if network == name {
			return true
		}
	}
	return false
}

// LoadNetworkConfig loads network configuration either from a built-in preset or custom file
func LoadNetworkConfig(chain string, chainConfigPath string) (*params.BeaconChainConfig, error) {
	if chainConfigPath != "" {
		// Load from custom path
		return loadConfigFromFile(chainConfigPath)
	}

	// Use Prysm's built-in network configurations
	switch chain {
	case "mainnet":
		return params.MainnetConfig(), nil
	case "sepolia":
		return params.SepoliaConfig(), nil
	case "holesky":
		return params.HoleskyConfig(), nil
	case "hoodi":
		return params.HoodiConfig(), nil
	default:
		return nil, fmt.Errorf("unknown network: %s", chain)
	}
}

// loadConfigFromFile loads the YAML config from a file using Prysm's LoadChainConfigFile
func loadConfigFromFile(path string) (*params.BeaconChainConfig, error) {
	// Clean and validate the path
	path = filepath.Clean(path)
	if !filepath.IsAbs(path) {
		absPath, err := filepath.Abs(path)
		if err != nil {
			return nil, fmt.Errorf("failed to get absolute path: %v", err)
		}
		path = absPath
	}

	// Check if file exists
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("config file not found: %v", err)
	}

	// Use Prysm's LoadChainConfigFile which handles everything
	err := params.LoadChainConfigFile(path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to load config file: %v", err)
	}

	// Return the now-active config
	return params.BeaconConfig(), nil
}
