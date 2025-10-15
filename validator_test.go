// Package deposit_test contains tests for the deposit package.
package deposit_test

import (
	"encoding/hex"
	"errors"
	"testing"

	"github.com/OffchainLabs/prysm/v6/config/params"
	"github.com/curvegrid/go-deposit"
	"github.com/curvegrid/go-deposit/internal/test"
	"github.com/stretchr/testify/require"
	e2types "github.com/wealdtech/go-eth2-types/v2"
)

func TestGenerateDepositData(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name              string
		beaconChainConfig *params.BeaconChainConfig
		withdrawalType    deposit.WithdrawalType
		withdrawalAddr    deposit.Address
		depositAmount     uint64
		mockSigner        deposit.Signer
		mockKeystore      deposit.KeystoreCreator
		mockKeys          func(t *testing.T) *deposit.DerivedKeys
		expected          *deposit.Deposit
		expectedError     string
	}{
		{
			name:              "BLSWithdrawalCredential",
			beaconChainConfig: params.MainnetConfig(),
			withdrawalType:    deposit.WithdrawTypeBLS,
			depositAmount:     32000000000,
			expected: &deposit.Deposit{
				PublicKey:             "8d1939228e1089d58f38d4699a95931aef89aa49fd73c717470467f994b05750c7dc7659853265e6f0ef1071f30decd0",
				WithdrawalCredentials: "00d6f52cb0501fdc86b925ddedc4bb26173934c692c0b3d91b48fc5d180dcc99",
				Amount:                32000000000,
				Signature:             "aba658fa70dc83a34fa520e9bfefa76d5d9ed2e372765ba3bb708414dad4502875a6291d27054664c0fb8fbeec296dbb07f2550779cb7e0317830a83a37fd783d47e00661df524d03373b957ed5fbed163f06ddd1d65debafe4b5607ceea4216",
				DepositMessageRoot:    "330704b7e8177a62b2df3ba01bebabd37b3e509c0da972f942787575aeaa98f2",
				DepositDataRoot:       "c694bebe41366c323fe205b97297e64fb484d9e47f20e8ed0332fb332f117db9",
				ForkVersion:           "00000000",
				NetworkName:           "mainnet",
			},
		},
		{
			name:              "ETH1WithdrawalCredential",
			beaconChainConfig: params.MainnetConfig(),
			withdrawalType:    deposit.WithdrawTypeETH1,
			withdrawalAddr:    deposit.MustAddress(test.Account1Address),
			depositAmount:     32000000000,
			expected: &deposit.Deposit{
				PublicKey:             "8d1939228e1089d58f38d4699a95931aef89aa49fd73c717470467f994b05750c7dc7659853265e6f0ef1071f30decd0",
				WithdrawalCredentials: "010000000000000000000000b6f560b07ba6fca728256ce804cd64531bf0e3e2",
				Amount:                32000000000,
				Signature:             "b77d33bb8195bb313b26d936e0d6ff6c024f7b89fedda3741f2d919c85ac6ae0900017947945a0d4c8320aac2165d3df024857a0f1a6c89e7e99b66fe62ea658cae64eb75333f19a885a91d2d8372b50383b85be41288c75710fdd331e39a71a",
				DepositMessageRoot:    "64018ec4be00d94f7901746ab4eb844c64771bc79019ced9cebf839eea69ef74",
				DepositDataRoot:       "c51b337b3ac131453b7f208b1c35815a0be699e0007eee6da3502cd090d88289",
				ForkVersion:           "00000000",
				NetworkName:           "mainnet",
			},
		},
		{
			name:              "HoodiNetwork",
			beaconChainConfig: params.HoodiConfig(),
			withdrawalType:    deposit.WithdrawTypeETH1,
			withdrawalAddr:    deposit.MustAddress(test.Account1Address),
			depositAmount:     32000000000,
			expected: &deposit.Deposit{
				PublicKey:             "8d1939228e1089d58f38d4699a95931aef89aa49fd73c717470467f994b05750c7dc7659853265e6f0ef1071f30decd0",
				WithdrawalCredentials: "010000000000000000000000b6f560b07ba6fca728256ce804cd64531bf0e3e2",
				Amount:                32000000000,
				Signature:             "873238a98262c7d7726e5b94c317a592b4c13a4c36a92a57049ea77836fc27c0841f9e84f5015e368d8b6abbd4ccf337055a01f679ae58b02d969686aacfea8162f19f57b94aa40448f6b9371dbfa71ef504a2700603c88f87abd0d1162fb49b",
				DepositMessageRoot:    "64018ec4be00d94f7901746ab4eb844c64771bc79019ced9cebf839eea69ef74",
				DepositDataRoot:       "ad25e43e81686918aabdcdece756928720bcdc5fdebce5887b6deecc457a9054",
				ForkVersion:           "10000910",
				NetworkName:           "hoodi",
			},
		},
		{
			name:              "CompoundingWithdrawalCredential",
			beaconChainConfig: params.MainnetConfig(),
			withdrawalType:    deposit.WithdrawTypeCompounding,
			withdrawalAddr:    deposit.MustAddress(test.Account1Address),
			depositAmount:     32000000000,
			expected: &deposit.Deposit{
				PublicKey:             "8d1939228e1089d58f38d4699a95931aef89aa49fd73c717470467f994b05750c7dc7659853265e6f0ef1071f30decd0",
				WithdrawalCredentials: "020000000000000000000000b6f560b07ba6fca728256ce804cd64531bf0e3e2",
				Amount:                32000000000,
				Signature:             "858187737dc913a8c5ce9c08a613beebf6efec4ddd32049d2f91688c22405cb26d521433620b2621c058aed999bf6d5915eefae462998339aee972a30efacced948fed6ec768a5c9b6ea40fe4cd6f215295d5ac5d94af6dfa2cc48f0d5b68e0f",
				DepositMessageRoot:    "030112817f72b668de5ade479b8f4f4e79901f60f629bbc1ad2f919353dbd5eb",
				DepositDataRoot:       "399ff454dbed0683ff2e14c5c4baabbfbf5b3b9e32952d33d52d8bdd9509981b",
				ForkVersion:           "00000000",
				NetworkName:           "mainnet",
			},
		},
		{
			name:              "InvalidDepositAmountTooLow",
			beaconChainConfig: params.MainnetConfig(),
			withdrawalType:    deposit.WithdrawTypeETH1,
			withdrawalAddr:    deposit.MustAddress(test.Account1Address),
			depositAmount:     1000000000 - 1,
			expectedError:     "deposit amount must be at least 1000000000",
		},
		{
			name:              "InvalidForkVersion",
			beaconChainConfig: &params.BeaconChainConfig{GenesisForkVersion: []byte{0x01, 0x02}}, // invalid length
			withdrawalType:    deposit.WithdrawTypeETH1,
			withdrawalAddr:    deposit.MustAddress(test.Account1Address),
			depositAmount:     32000000000,
			expectedError:     "error decoding fork version",
		},
		{
			name:              "FailedToSignDepositData",
			beaconChainConfig: params.MainnetConfig(),
			withdrawalType:    deposit.WithdrawTypeBLS,
			depositAmount:     32000000000,
			expectedError:     "error signing deposit data",
			mockSigner: func(_ *e2types.BLSPrivateKey, _ []byte, _ [32]byte, _ uint64, _ [4]byte) ([]byte, []byte, error) {
				return nil, nil, errors.New("error")
			},
		},
		{
			name:              "FailedToCreateDepositData",
			beaconChainConfig: params.MainnetConfig(),
			withdrawalType:    deposit.WithdrawTypeBLS,
			depositAmount:     32000000000,
			expectedError:     "error creating deposit data",
			mockKeys: func(t *testing.T) *deposit.DerivedKeys {
				key, err := deposit.DeriveKeysFromMnemonic(test.Mnemonic, 0)
				require.NoError(t, err)
				key.SigningPublicKey = []byte{} // Empty public key causes failure
				return key
			},
		},
		{
			name:              "FailedToCreateKeystore",
			beaconChainConfig: params.MainnetConfig(),
			withdrawalType:    deposit.WithdrawTypeBLS,
			depositAmount:     32000000000,
			expectedError:     "error creating validator keystore",
			mockKeystore: func(_ *deposit.DerivedKeys, _ string) (*deposit.ValidatorKeystore, error) {
				return nil, errors.New("error")
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Use mock keys if provided, otherwise derive from mnemonic
			var derivedKeys *deposit.DerivedKeys
			if tc.mockKeys != nil {
				derivedKeys = tc.mockKeys(t)
			} else {
				var err error
				derivedKeys, err = deposit.DeriveKeysFromMnemonic(test.Mnemonic, 0)
				require.NoError(t, err)
			}

			// Use default implementations unless mocks are provided
			signer := deposit.SignDepositData
			if tc.mockSigner != nil {
				signer = tc.mockSigner
			}

			// Use default keystoreCreator unless mock is provided
			keystoreCreator := deposit.CreateKeystore
			if tc.mockKeystore != nil {
				keystoreCreator = tc.mockKeystore
			}

			// Generate withdrawal credentials
			withdrawalCredential, err := deposit.GenerateWithdrawalCredential(derivedKeys.WithdrawalPublicKey, tc.withdrawalType, tc.withdrawalAddr)
			require.NoError(t, err)

			depositData, keystore, err := deposit.GenerateDepositData(
				derivedKeys,
				signer,
				keystoreCreator,
				withdrawalCredential,
				"testdepo",
				tc.beaconChainConfig,
				tc.depositAmount,
			)

			if tc.expectedError != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), tc.expectedError)
				return
			}

			// No error expected
			require.NoError(t, err)
			require.NotNil(t, depositData)
			require.NotNil(t, keystore)

			// Validate deposit data
			require.Equal(t, tc.expected, depositData)

			// Get withdrawal public key in hex
			withdrawalPublicKeyHex := hex.EncodeToString(derivedKeys.WithdrawalPublicKey)

			// Validate keystore information
			require.Equal(t, "m/12381/3600/0/0/0", keystore.KeystoreInfo.Path)
			require.Equal(t, "0x"+depositData.PublicKey, keystore.KeystoreInfo.PublicKey)
			require.Equal(t, "0x"+withdrawalPublicKeyHex, keystore.KeystoreInfo.WithdrawalPK)
			require.Empty(t, keystore.KeystoreInfo.DepositDataPath)
			require.NotZero(t, keystore.KeystoreInfo.CreationTimestamp)
		})
	}
}
