package test

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/mysteriumnetwork/payments/v3/bindings"
	pclient "github.com/mysteriumnetwork/payments/v3/client"
	"github.com/stretchr/testify/assert"
)

func TestDeployHermesImplementation(t *testing.T) {
	address, privateKey, err := GetKeyPair(privateKey0)
	assert.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	chainID, err := client.ChainID(ctx)
	assert.NoError(t, err)

	hermesImplementationAddress, err := DeployHermesImplementation(GetTransactOpts(address, privateKey, chainID), client, 10*time.Second)
	assert.NoError(t, err)
	assert.NotEqual(t, (common.Address{}).Hex(), hermesImplementationAddress.Hex())

	hermesImplementationCaller, err := bindings.NewHermesImplementation(hermesImplementationAddress, client)
	assert.NoError(t, err)

	owner, err := hermesImplementationCaller.Owner(nil)
	assert.NoError(t, err)
	assert.Equal(t, (common.Address{}).Hex(), owner.Hex())
}

func TestChangeHermesOperator(t *testing.T) {
	address, privateKey, err := GetKeyPair(privateKey0)
	assert.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	chainID, err := client.ChainID(ctx)
	assert.NoError(t, err)

	topts := GetTransactOpts(address, privateKey, chainID)
	contracts, err := DeployHermesWithDependencies(topts, client, 10*time.Second, RegistryOpts{
		DexAddress:         common.HexToAddress("0x1"),
		MinimalHermesStake: big.NewInt(100),
	}, RegisterHermesOpts{
		Operator:        address,
		HermesStake:     big.NewInt(100),
		HermesFee:       200,
		MinChannelStake: big.NewInt(0),
		MaxChannelStake: big.NewInt(1000),
		Url:             "https://hermes.mysterium.network",
	})
	assert.NoError(t, err)

	identity, identityPrivateKey, err := GenerateKeyPair()
	assert.NoError(t, err)
	err = RegisterIdentityWithPrivateKey(topts, contracts.RegistryAddress, client, 10*time.Second, contracts.HermesAddress, big.NewInt(0), big.NewInt(0), common.HexToAddress("0x5"), identityPrivateKey, chainID.Int64())
	assert.NoError(t, err)

	registry, err := bindings.NewRegistry(contracts.RegistryAddress, client)
	assert.NoError(t, err)
	channelAddress, err := registry.GetChannelAddress(nil, identity, contracts.HermesAddress)
	assert.NoError(t, err)

	bc := pclient.NewBlockchain(pclient.NewDefaultEthClientGetter(client), 10*time.Second)
	assertOperator := func(expected common.Address) {
		operator, err := bc.GetHermesOperator(contracts.HermesAddress)
		assert.NoError(t, err)
		assert.Equal(t, expected.Hex(), operator.Hex())

		channelHermes, err := bc.GetConsumerChannelsHermes(channelAddress)
		assert.NoError(t, err)
		assert.Equal(t, expected.Hex(), channelHermes.Operator.Hex())
		assert.Equal(t, contracts.HermesAddress.Hex(), channelHermes.ContractAddress.Hex())
		assert.Equal(t, "0", channelHermes.Settled.String())
	}
	assertOperator(address)

	newOperator, _, err := GenerateKeyPair()
	assert.NoError(t, err)
	hermes, err := bindings.NewHermesImplementation(contracts.HermesAddress, client)
	assert.NoError(t, err)
	topts.Context = ctx
	tx, err := hermes.SetOperator(topts, newOperator)
	assert.NoError(t, err)
	_, err = bind.WaitMined(ctx, client, tx)
	assert.NoError(t, err)
	assertOperator(newOperator)

	// Registry remembers only the first operator
	registered, err := bc.GetHermes(contracts.RegistryAddress, contracts.HermesAddress)
	assert.NoError(t, err)
	assert.Equal(t, address.Hex(), registered.Operator.Hex())
}
