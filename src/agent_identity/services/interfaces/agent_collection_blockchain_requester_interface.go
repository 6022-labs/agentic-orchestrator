package interfaces

import (
	"context"
	"strings"

	"math/big"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models/enums"
	common_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/ethereum/go-ethereum/common"
)

type KeyValue struct {
	Key   string
	Value string
}

type AgentAddress struct {
	AddressType string
	Value       string
}

// ValidateAndSanitize lowercases evm and bech32 btc values only; base58 and other formats are case-sensitive.
func (a *AgentAddress) ValidateAndSanitize() error {
	addressType := strings.ToLower(strings.TrimSpace(a.AddressType))
	isEvm := addressType == enums.AddressTypeEvm.String()
	if isEvm && (!strings.HasPrefix(a.Value, "0x") || !common.IsHexAddress(a.Value)) {
		return common_errors.NewValidationError("value", "must be a 0x-prefixed hex address")
	}

	if isEvm || (addressType == enums.AddressTypeBtc.String() && a.isBech32()) {
		a.Value = strings.ToLower(a.Value)
	}
	return nil
}

// isBech32 matches the mainnet, testnet and regtest segwit prefixes, which BIP-173 makes case-insensitive.
func (a *AgentAddress) isBech32() bool {
	value := strings.ToLower(a.Value)
	return strings.HasPrefix(value, "bc1") || strings.HasPrefix(value, "tb1") || strings.HasPrefix(value, "bcrt1")
}

type AgentInformation struct {
	Name       string
	Creator    common.Address
	Images     []KeyValue
	Attributes []KeyValue
	// CloneOf is nil unless the agent is a clone.
	CloneOf   *big.Int
	Addresses []AgentAddress
}

type MintProposal struct {
	Id         *big.Int
	Name       string
	Owner      common.Address
	Creator    common.Address
	Images     []KeyValue
	Attributes []KeyValue
	// CloneOf is nil unless the agent is a clone.
	CloneOf   *big.Int
	Addresses []AgentAddress
}

type AgentCollectionBlockchainRequesterInterface interface {
	GetAgentOwner(
		ctx context.Context,
		collectionAddress common.Address,
		collectionTokenId big.Int,
	) (*common.Address, error)
	GetMintProposal(
		ctx context.Context,
		collectionAddress common.Address,
		proposalId *big.Int,
		atBlock uint64,
	) (*MintProposal, error)
	GetAgentInformation(
		ctx context.Context,
		collectionAddress common.Address,
		collectionTokenId big.Int,
	) (*AgentInformation, error)

	GetAgentCollectionV1MintedEvent(
		ctx context.Context,
		from, to uint64,
		fromAddresses []common.Address,
	) ([]*MintedEvent, error)
	GetAgentCollectionV1TransferEvent(
		ctx context.Context,
		from, to uint64,
		fromAddresses []common.Address,
	) ([]*TransferEvent, error)
	GetAgentCollectionV1AgentImageUpdatedEvent(
		ctx context.Context,
		from, to uint64,
		fromAddresses []common.Address,
	) ([]*AgentImageUpdatedEvent, error)
	GetAgentCollectionV1AgentImageRemovedEvent(
		ctx context.Context,
		from, to uint64,
		fromAddresses []common.Address,
	) ([]*AgentImageRemovedEvent, error)
	GetAgentCollectionV1AgentAttributeUpdatedEvent(
		ctx context.Context,
		from, to uint64,
		fromAddresses []common.Address,
	) ([]*AgentAttributeUpdatedEvent, error)
	GetAgentCollectionV1AgentAddressAddedEvent(
		ctx context.Context,
		from, to uint64,
		fromAddresses []common.Address,
	) ([]*AgentAddressAddedEvent, error)
	GetAgentCollectionV1AgentAddressRemovedEvent(
		ctx context.Context,
		from, to uint64,
		fromAddresses []common.Address,
	) ([]*AgentAddressRemovedEvent, error)

	GetAgentCollectionV1MintProposalCreatedEvent(
		ctx context.Context,
		from, to uint64,
		fromAddresses []common.Address,
	) ([]*MintProposalCreatedEvent, error)
	GetAgentCollectionV1MintProposalRemovedEvent(
		ctx context.Context,
		from, to uint64,
		fromAddresses []common.Address,
	) ([]*MintProposalRemovedEvent, error)
}
