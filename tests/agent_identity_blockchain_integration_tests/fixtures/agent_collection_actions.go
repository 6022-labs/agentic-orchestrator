package fixtures

import (
	"context"
	"math/big"

	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/container_builders"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// MintedAgentDefaultImage is the default image value MintAgent mints with.
const MintedAgentDefaultImage = "bafybeibsulc7sgpck3w7ur7eqa6fwaazcsswn3dg3rfl65zka3knajx43i"

// MintedAgentRole is the "role" attribute value MintAgent mints with.
const MintedAgentRole = "facilitator"

// TransferAgent moves a token from the anvil account to another address.
func TransferAgent(
	ctx context.Context,
	client *ethclient.Client,
	anvilAccountSettings container_builders.AnvilAccountSettings,
	collection common.Address,
	tokenId *big.Int,
	to common.Address,
) error {
	deployer, boundCollection, err := bindCollection(ctx, client, anvilAccountSettings, collection)
	if err != nil {
		return err
	}
	return deployer.Transact(boundCollection, "transferFrom", deployer.Address, to, tokenId)
}

// SetAgentAttribute adds or updates one attribute of a minted agent.
func SetAgentAttribute(
	ctx context.Context,
	client *ethclient.Client,
	anvilAccountSettings container_builders.AnvilAccountSettings,
	collection common.Address,
	tokenId *big.Int,
	key, value string,
) error {
	deployer, boundCollection, err := bindCollection(ctx, client, anvilAccountSettings, collection)
	if err != nil {
		return err
	}
	return deployer.Transact(boundCollection, "addOrUpdateAgentAttribute", tokenId, key, value)
}

// SetAgentImage adds or updates one image of a minted agent.
func SetAgentImage(
	ctx context.Context,
	client *ethclient.Client,
	anvilAccountSettings container_builders.AnvilAccountSettings,
	collection common.Address,
	tokenId *big.Int,
	key, value string,
) error {
	deployer, boundCollection, err := bindCollection(ctx, client, anvilAccountSettings, collection)
	if err != nil {
		return err
	}
	return deployer.Transact(boundCollection, "addOrUpdateAgentImage", tokenId, keyValue{Key: key, Value: value})
}

// RemoveAgentImage removes a non-default image of a minted agent.
func RemoveAgentImage(
	ctx context.Context,
	client *ethclient.Client,
	anvilAccountSettings container_builders.AnvilAccountSettings,
	collection common.Address,
	tokenId *big.Int,
	key string,
) error {
	deployer, boundCollection, err := bindCollection(ctx, client, anvilAccountSettings, collection)
	if err != nil {
		return err
	}
	return deployer.Transact(boundCollection, "removeAgentImage", tokenId, key)
}

// AddAgentAddress attaches one more address to a minted agent.
func AddAgentAddress(
	ctx context.Context,
	client *ethclient.Client,
	anvilAccountSettings container_builders.AnvilAccountSettings,
	collection common.Address,
	tokenId *big.Int,
	addressType, value string,
) error {
	deployer, boundCollection, err := bindCollection(ctx, client, anvilAccountSettings, collection)
	if err != nil {
		return err
	}
	return deployer.Transact(boundCollection, "addAgentAddress", tokenId, addressType, value)
}

// RemoveAgentAddress detaches an address from a minted agent.
func RemoveAgentAddress(
	ctx context.Context,
	client *ethclient.Client,
	anvilAccountSettings container_builders.AnvilAccountSettings,
	collection common.Address,
	tokenId *big.Int,
	addressType, value string,
) error {
	deployer, boundCollection, err := bindCollection(ctx, client, anvilAccountSettings, collection)
	if err != nil {
		return err
	}
	return deployer.Transact(boundCollection, "removeAgentAddress", tokenId, addressType, value)
}

// RefuseMintProposal drops a pending mint proposal.
func RefuseMintProposal(
	ctx context.Context,
	client *ethclient.Client,
	anvilAccountSettings container_builders.AnvilAccountSettings,
	collection common.Address,
	proposalId *big.Int,
) error {
	deployer, boundCollection, err := bindCollection(ctx, client, anvilAccountSettings, collection)
	if err != nil {
		return err
	}
	return deployer.Transact(boundCollection, "refuseMintProposal", proposalId)
}
