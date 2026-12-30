package services

import (
	"context"
	"slices"
	"sync"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common/abi"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/services/interfaces"
)

type BlockEventsQueue struct {
	syncMetrics metrics_interfaces.SyncMetricsInterface

	mu              sync.Mutex
	items           map[uint64]*interfaces.QueueItem
	sortedBlocks    []uint64
	latestBlockSeen uint64
	dequeueCeiling  uint64
}

func NewBlockEventsQueue(syncMetrics metrics_interfaces.SyncMetricsInterface) *BlockEventsQueue {
	return &BlockEventsQueue{
		syncMetrics: syncMetrics,

		items: make(map[uint64]*interfaces.QueueItem),
	}
}

func (s *BlockEventsQueue) AddAgentCollectionV1MintedEvents(
	ctx context.Context,
	blockNumber uint64,
	events []*abi.AgentCollectionV1Minted,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	item := s.ensureItem(ctx, blockNumber)
	item.AgentCollectionV1MintedEvents = append(item.AgentCollectionV1MintedEvents, events...)
	s.recordQueueState(ctx)

	return nil
}

func (s *BlockEventsQueue) AddAgentCollectionV1TransferEvents(
	ctx context.Context,
	blockNumber uint64,
	events []*abi.AgentCollectionV1Transfer,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	item := s.ensureItem(ctx, blockNumber)
	item.AgentCollectionV1TransferEvents = append(item.AgentCollectionV1TransferEvents, events...)
	s.recordQueueState(ctx)

	return nil
}

func (s *BlockEventsQueue) AddAgentCollectionV1AgentImageUpdatedEvents(
	ctx context.Context,
	blockNumber uint64,
	events []*abi.AgentCollectionV1AgentImageUpdated,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	item := s.ensureItem(ctx, blockNumber)
	item.AgentCollectionV1AgentImageUpdatedEvents = append(
		item.AgentCollectionV1AgentImageUpdatedEvents,
		events...)
	s.recordQueueState(ctx)

	return nil
}

func (s *BlockEventsQueue) AddAgentCollectionV1AgentImageRemovedEvents(
	ctx context.Context,
	blockNumber uint64,
	events []*abi.AgentCollectionV1AgentImageRemoved,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	item := s.ensureItem(ctx, blockNumber)
	item.AgentCollectionV1AgentImageRemovedEvents = append(
		item.AgentCollectionV1AgentImageRemovedEvents,
		events...)
	s.recordQueueState(ctx)

	return nil
}

func (s *BlockEventsQueue) AddAgentCollectionV1MintProposalCreatedEvents(
	ctx context.Context,
	blockNumber uint64,
	events []*abi.AgentCollectionV1MintProposalCreated,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	item := s.ensureItem(ctx, blockNumber)
	item.AgentCollectionV1MintProposalCreatedEvents = append(
		item.AgentCollectionV1MintProposalCreatedEvents,
		events...)
	s.recordQueueState(ctx)

	return nil
}

func (s *BlockEventsQueue) AddAgentCollectionV1MintProposalRemovedEvents(
	ctx context.Context,
	blockNumber uint64,
	events []*abi.AgentCollectionV1MintProposalRemoved,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	item := s.ensureItem(ctx, blockNumber)
	item.AgentCollectionV1MintProposalRemovedEvents = append(
		item.AgentCollectionV1MintProposalRemovedEvents,
		events...)
	s.recordQueueState(ctx)

	return nil
}

func (s *BlockEventsQueue) AddAgentCollectionV1AgentAttributeUpdatedEvents(
	ctx context.Context,
	blockNumber uint64,
	events []*abi.AgentCollectionV1AgentAttributeUpdated,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	item := s.ensureItem(ctx, blockNumber)
	item.AgentCollectionV1AgentAttributeUpdatedEvents = append(
		item.AgentCollectionV1AgentAttributeUpdatedEvents,
		events...)
	s.recordQueueState(ctx)

	return nil
}

func (s *BlockEventsQueue) AddAgentCollectionV1AgentAddressAddedEvents(
	ctx context.Context,
	blockNumber uint64,
	events []*abi.AgentCollectionV1AgentAddressAdded,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	item := s.ensureItem(ctx, blockNumber)
	item.AgentCollectionV1AgentAddressAddedEvents = append(
		item.AgentCollectionV1AgentAddressAddedEvents,
		events...)
	s.recordQueueState(ctx)

	return nil
}

func (s *BlockEventsQueue) AddAgentCollectionV1AgentAddressRemovedEvents(
	ctx context.Context,
	blockNumber uint64,
	events []*abi.AgentCollectionV1AgentAddressRemoved,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	item := s.ensureItem(ctx, blockNumber)
	item.AgentCollectionV1AgentAddressRemovedEvents = append(
		item.AgentCollectionV1AgentAddressRemovedEvents,
		events...)
	s.recordQueueState(ctx)

	return nil
}

func (s *BlockEventsQueue) AddAgentCollectionsManagerCollectionCreatedEvents(
	ctx context.Context,
	blockNumber uint64,
	events []*abi.AgentCollectionsManagerCollectionCreated,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	item := s.ensureItem(ctx, blockNumber)
	item.AgentCollectionsManagerCollectionCreatedEvents = append(
		item.AgentCollectionsManagerCollectionCreatedEvents,
		events...)
	s.recordQueueState(ctx)

	return nil
}

func (s *BlockEventsQueue) Dequeue(ctx context.Context) (uint64, *interfaces.QueueItem) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.sortedBlocks) == 0 || s.sortedBlocks[0] > s.dequeueCeiling {
		return 0, nil
	}

	blockNumber := s.sortedBlocks[0]
	s.sortedBlocks = s.sortedBlocks[1:]

	item := s.items[blockNumber]
	delete(s.items, blockNumber)

	s.recordQueueState(ctx)

	return blockNumber, item
}

func (s *BlockEventsQueue) IsDequeuedUpTo(blockNumber uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return len(s.sortedBlocks) == 0 || s.sortedBlocks[0] > blockNumber
}

func (s *BlockEventsQueue) RaiseDequeueCeiling(ctx context.Context, blockNumber uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.dequeueCeiling = max(s.dequeueCeiling, blockNumber)
	s.recordQueueState(ctx)
}

func (s *BlockEventsQueue) ensureItem(ctx context.Context, blockNumber uint64) *interfaces.QueueItem {
	if item, exists := s.items[blockNumber]; exists {
		return item
	}

	item := &interfaces.QueueItem{}
	s.items[blockNumber] = item

	index, _ := slices.BinarySearch(s.sortedBlocks, blockNumber)
	s.sortedBlocks = slices.Insert(s.sortedBlocks, index, blockNumber)

	if blockNumber > s.latestBlockSeen {
		s.latestBlockSeen = blockNumber
		s.syncMetrics.RecordHighestBlockWithEvents(ctx, blockNumber)
	}

	return item
}

// recordQueueState must be called with s.mu held; the metrics port is non-reentrant.
func (s *BlockEventsQueue) recordQueueState(ctx context.Context) {
	readyBlocks, found := slices.BinarySearch(s.sortedBlocks, s.dequeueCeiling)
	if found {
		readyBlocks++
	}

	s.syncMetrics.RecordQueueState(ctx, int64(readyBlocks), int64(len(s.sortedBlocks)-readyBlocks))
}
