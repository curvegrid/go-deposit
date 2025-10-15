package deposit_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/curvegrid/go-deposit"
	"github.com/stretchr/testify/require"
)

func TestGetBuiltinNetworks(t *testing.T) {
	t.Parallel()

	networks := deposit.GetBuiltinNetworks()

	require.Len(t, networks, 4)
	require.Contains(t, networks, "mainnet")
	require.Contains(t, networks, "sepolia")
	require.Contains(t, networks, "holesky")
	require.Contains(t, networks, "hoodi")
}

func TestIsBuiltinNetwork(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		network  string
		expected bool
	}{
		{"Mainnet", "mainnet", true},
		{"Sepolia", "sepolia", true},
		{"Holesky", "holesky", true},
		{"Hoodi", "hoodi", true},
		{"Unknown", "unknown", false},
		{"Empty", "", false},
		{"Custom", "custom-network", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := deposit.IsBuiltinNetwork(tt.network)
			require.Equal(t, tt.expected, result)
		})
	}
}

func TestLoadNetworkConfig_BuiltinNetworks(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		chain   string
		wantErr bool
	}{
		{"Mainnet", "mainnet", false},
		{"Sepolia", "sepolia", false},
		{"Holesky", "holesky", false},
		{"Hoodi", "hoodi", false},
		{"Unknown", "unknown", true},
		{"Empty", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			config, err := deposit.LoadNetworkConfig(tt.chain, "")
			if tt.wantErr {
				require.Error(t, err)
				require.Nil(t, config)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, config)
		})
	}
}

func TestLoadNetworkConfig_CustomConfig(t *testing.T) {
	// Not parallel - params.LoadChainConfigFile modifies global state

	createValidConfig := func(configName, versionSuffix string) string {
		return `# Test config
PRESET_BASE: mainnet
CONFIG_NAME: ` + configName + `
DEPOSIT_CHAIN_ID: 999999
DEPOSIT_NETWORK_ID: 999999
DEPOSIT_CONTRACT_ADDRESS: 0x4242424242424242424242424242424242424242
GENESIS_FORK_VERSION: 0x0000` + versionSuffix + `
ALTAIR_FORK_VERSION: 0x0100` + versionSuffix + `
ALTAIR_FORK_EPOCH: 0
BELLATRIX_FORK_VERSION: 0x0200` + versionSuffix + `
BELLATRIX_FORK_EPOCH: 0
CAPELLA_FORK_VERSION: 0x0300` + versionSuffix + `
CAPELLA_FORK_EPOCH: 0
DENEB_FORK_VERSION: 0x0400` + versionSuffix + `
DENEB_FORK_EPOCH: 0
ELECTRA_FORK_VERSION: 0x0500` + versionSuffix + `
ELECTRA_FORK_EPOCH: 0
FULU_FORK_VERSION: 0x0600` + versionSuffix + `
FULU_FORK_EPOCH: 18446744073709551615
MIN_ACTIVATION_BALANCE: 32000000000
MAX_EFFECTIVE_BALANCE: 32000000000
SECONDS_PER_SLOT: 12
`
	}

	t.Run("ValidConfigAbs", func(t *testing.T) {
		tmpFile := filepath.Join(t.TempDir(), "config.yaml")
		content := createValidConfig("test-network-abs", "99ff")
		err := os.WriteFile(tmpFile, []byte(content), 0600)
		require.NoError(t, err)

		config, err := deposit.LoadNetworkConfig("", tmpFile)
		require.NoError(t, err)
		require.Equal(t, "test-network-abs", config.ConfigName)
	})

	t.Run("ValidConfigRel", func(t *testing.T) {
		tmpFile := filepath.Join(t.TempDir(), "config.yaml")
		content := createValidConfig("test-network-rel", "99ee")
		err := os.WriteFile(tmpFile, []byte(content), 0600)
		require.NoError(t, err)

		// Convert to relative path
		pwd, err := os.Getwd()
		require.NoError(t, err)

		tmpFile, err = filepath.Rel(pwd, tmpFile)
		require.NoError(t, err)

		config, err := deposit.LoadNetworkConfig("", tmpFile)
		require.NoError(t, err)
		require.Equal(t, "test-network-rel", config.ConfigName)
	})

	t.Run("FileNotFound", func(t *testing.T) {
		_, err := deposit.LoadNetworkConfig("", "/nonexistent/config.yaml")
		require.Error(t, err)
		require.Contains(t, err.Error(), "config file not found")
	})

	t.Run("InvalidYAML", func(t *testing.T) {
		tmpFile := filepath.Join(t.TempDir(), "invalid.yaml")
		err := os.WriteFile(tmpFile, []byte("invalid: yaml: content: [[["), 0600)
		require.NoError(t, err)

		_, err = deposit.LoadNetworkConfig("", tmpFile)
		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to load config file")
	})

	t.Run("EmptyFile", func(t *testing.T) {
		tmpFile := filepath.Join(t.TempDir(), "empty.yaml")
		err := os.WriteFile(tmpFile, []byte(""), 0600)
		require.NoError(t, err)

		_, err = deposit.LoadNetworkConfig("", tmpFile)
		require.Error(t, err)
	})
}
