package interfaces

import (
	"context"
)

type QueueItem struct {
	BlockNumber                                  uint64
	AgentCollectionV1MintedEvents                []*MintedEvent
	AgentCollectionV1TransferEvents              []*TransferEvent
	AgentCollectionV1AgentAddressAddedEvents     []*AgentAddressAddedEvent
	AgentCollectionV1AgentImageUpdatedEvents     []*AgentImageUpdatedEvent
	AgentCollectionV1AgentImageRemovedEvents     []*AgentImageRemovedEvent
	AgentCollectionV1AgentAddressRemovedEvents   []*AgentAddressRemovedEvent
	AgentCollectionV1MintProposalCreatedEvents   []*MintProposalCreatedEvent
	AgentCollectionV1MintProposalRemovedEvents   []*MintProposalRemovedEvent
	AgentCollectionV1AgentAttributeUpdatedEvents []*AgentAttributeUpdatedEvent

	AgentCollectionsManagerCollectionCreatedEvents []*CollectionCreatedEvent
}

type BlockEventsQueueInterface interface {
	// Reset drops every block, for a run that reads them again from the checkpoint.
	Reset(ctx context.Context)
	AddAgentCollectionV1MintedEvents(
		ctx context.Context,
		blockNumber uint64,
		events []*MintedEvent,
	) error
	AddAgentCollectionV1TransferEvents(
		ctx context.Context,
		blockNumber uint64,
		events []*TransferEvent,
	) error
	AddAgentCollectionV1AgentAddressAddedEvents(
		ctx context.Context,
		blockNumber uint64,
		events []*AgentAddressAddedEvent,
	) error
	AddAgentCollectionV1AgentImageUpdatedEvents(
		ctx context.Context,
		blockNumber uint64,
		events []*AgentImageUpdatedEvent,
	) error
	AddAgentCollectionV1AgentImageRemovedEvents(
		ctx context.Context,
		blockNumber uint64,
		events []*AgentImageRemovedEvent,
	) error
	AddAgentCollectionV1AgentAddressRemovedEvents(
		ctx context.Context,
		blockNumber uint64,
		events []*AgentAddressRemovedEvent,
	) error
	AddAgentCollectionV1MintProposalCreatedEvents(
		ctx context.Context,
		blockNumber uint64,
		events []*MintProposalCreatedEvent,
	) error
	AddAgentCollectionV1MintProposalRemovedEvents(
		ctx context.Context,
		blockNumber uint64,
		events []*MintProposalRemovedEvent,
	) error
	AddAgentCollectionV1AgentAttributeUpdatedEvents(
		ctx context.Context,
		blockNumber uint64,
		events []*AgentAttributeUpdatedEvent,
	) error

	AddAgentCollectionsManagerCollectionCreatedEvents(
		ctx context.Context,
		blockNumber uint64,
		events []*CollectionCreatedEvent,
	) error

	// Dequeue returns the next block to dequeue, ordered by block number ascending.
	Dequeue(ctx context.Context) (uint64, *QueueItem)
	IsDequeuedUpTo(blockNumber uint64) bool

	// RaiseDequeueCeiling lets blocks up to blockNumber be dequeued; a new or reset queue lets none.
	RaiseDequeueCeiling(ctx context.Context, blockNumber uint64)
}
