package mappers

import (
	"math/big"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/abi"
	"github.com/samber/lo"
)

// AgentCollectionMapper turns the contract bindings into the identity domain's types.
type AgentCollectionMapper struct{}

func (m AgentCollectionMapper) ToMintedEvent(event *abi.AgentCollectionV1Minted) *interfaces.MintedEvent {
	return &interfaces.MintedEvent{
		BlockNumber:       event.Raw.BlockNumber,
		CollectionAddress: event.Raw.Address,
		To:                event.To,
		TokenId:           event.TokenId,
	}
}

func (m AgentCollectionMapper) ToTransferEvent(event *abi.AgentCollectionV1Transfer) *interfaces.TransferEvent {
	return &interfaces.TransferEvent{
		BlockNumber:       event.Raw.BlockNumber,
		CollectionAddress: event.Raw.Address,
		From:              event.From,
		To:                event.To,
		TokenId:           event.TokenId,
	}
}

func (m AgentCollectionMapper) ToAgentImageUpdatedEvent(
	event *abi.AgentCollectionV1AgentImageUpdated,
) *interfaces.AgentImageUpdatedEvent {
	return &interfaces.AgentImageUpdatedEvent{
		BlockNumber:       event.Raw.BlockNumber,
		CollectionAddress: event.Raw.Address,
		TokenId:           event.TokenId,
		Key:               event.Key,
		OldValue:          event.OldValue,
		NewValue:          event.NewValue,
	}
}

func (m AgentCollectionMapper) ToAgentImageRemovedEvent(
	event *abi.AgentCollectionV1AgentImageRemoved,
) *interfaces.AgentImageRemovedEvent {
	return &interfaces.AgentImageRemovedEvent{
		BlockNumber:       event.Raw.BlockNumber,
		CollectionAddress: event.Raw.Address,
		TokenId:           event.TokenId,
		Key:               event.Key,
	}
}

func (m AgentCollectionMapper) ToAgentAttributeUpdatedEvent(
	event *abi.AgentCollectionV1AgentAttributeUpdated,
) *interfaces.AgentAttributeUpdatedEvent {
	return &interfaces.AgentAttributeUpdatedEvent{
		BlockNumber:       event.Raw.BlockNumber,
		CollectionAddress: event.Raw.Address,
		TokenId:           event.TokenId,
		Key:               event.Key,
		OldValue:          event.OldValue,
		NewValue:          event.NewValue,
	}
}

func (m AgentCollectionMapper) ToAgentAddressAddedEvent(
	event *abi.AgentCollectionV1AgentAddressAdded,
) *interfaces.AgentAddressAddedEvent {
	return &interfaces.AgentAddressAddedEvent{
		BlockNumber:       event.Raw.BlockNumber,
		CollectionAddress: event.Raw.Address,
		TokenId:           event.TokenId,
		AddressType:       event.AddressType,
		Value:             event.Value,
	}
}

func (m AgentCollectionMapper) ToAgentAddressRemovedEvent(
	event *abi.AgentCollectionV1AgentAddressRemoved,
) *interfaces.AgentAddressRemovedEvent {
	return &interfaces.AgentAddressRemovedEvent{
		BlockNumber:       event.Raw.BlockNumber,
		CollectionAddress: event.Raw.Address,
		TokenId:           event.TokenId,
		AddressType:       event.AddressType,
		Value:             event.Value,
	}
}

func (m AgentCollectionMapper) ToMintProposalCreatedEvent(
	event *abi.AgentCollectionV1MintProposalCreated,
) *interfaces.MintProposalCreatedEvent {
	return &interfaces.MintProposalCreatedEvent{
		BlockNumber:       event.Raw.BlockNumber,
		CollectionAddress: event.Raw.Address,
		From:              event.From,
		ProposalId:        event.ProposalId,
	}
}

func (m AgentCollectionMapper) ToMintProposalRemovedEvent(
	event *abi.AgentCollectionV1MintProposalRemoved,
) *interfaces.MintProposalRemovedEvent {
	return &interfaces.MintProposalRemovedEvent{
		BlockNumber:       event.Raw.BlockNumber,
		CollectionAddress: event.Raw.Address,
		Owner:             event.Owner,
		ProposalId:        event.ProposalId,
	}
}

func (m AgentCollectionMapper) ToCollectionCreatedEvent(
	event *abi.AgentCollectionsManagerCollectionCreated,
) *interfaces.CollectionCreatedEvent {
	return &interfaces.CollectionCreatedEvent{
		BlockNumber:       event.Raw.BlockNumber,
		CollectionId:      event.CollectionId,
		CollectionAddress: event.CollectionAddress,
		Name:              event.Name,
		Symbol:            event.Symbol,
	}
}

func (m AgentCollectionMapper) ToAgentInformation(source *abi.AgentInformation) *interfaces.AgentInformation {
	return &interfaces.AgentInformation{
		Name:       source.Name,
		Creator:    source.Creator,
		Images:     m.toKeyValues(source.Images),
		Attributes: m.toKeyValues(source.Attributes),
		CloneOf:    m.toCloneOf(source.CloneOf),
		Addresses:  m.toAddresses(source.Addresses),
	}
}

func (m AgentCollectionMapper) ToMintProposal(source *abi.MintProposal) *interfaces.MintProposal {
	return &interfaces.MintProposal{
		Id:         source.Id,
		Owner:      source.Owner,
		Name:       source.Name,
		Creator:    source.Creator,
		Images:     m.toKeyValues(source.Images),
		Attributes: m.toKeyValues(source.Attributes),
		CloneOf:    m.toCloneOf(source.CloneOf),
		Addresses:  m.toAddresses(source.Addresses),
	}
}

func (m AgentCollectionMapper) toKeyValues(source []abi.KeyValue) []interfaces.KeyValue {
	return lo.Map(source, func(entry abi.KeyValue, _ int) interfaces.KeyValue {
		return interfaces.KeyValue{Key: entry.Key, Value: entry.Value}
	})
}

func (m AgentCollectionMapper) toAddresses(source []abi.AgentAddress) []interfaces.AgentAddress {
	return lo.Map(source, func(address abi.AgentAddress, _ int) interfaces.AgentAddress {
		return interfaces.AgentAddress{AddressType: address.AddressType, Value: address.Value}
	})
}

func (m AgentCollectionMapper) toCloneOf(source abi.NullableUint256) *big.Int {
	if !source.IsSet {
		return nil
	}
	return source.Value
}
