package services

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/metrics/interfaces"
	common_repositories "github.com/6022-labs/agentic-orchestrator/src/agent_identity/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/settings"
	"github.com/avast/retry-go/v5"
	"github.com/ethereum/go-ethereum/common"
	"github.com/samber/lo"
	"go.uber.org/zap"
)

const (
	blockReachedRetryDelay    = time.Second
	blockReachedRetryMaxDelay = 10 * time.Second
)

type BlockEventsGapEnqueuer struct {
	logger *zap.Logger

	syncMetrics metrics_interfaces.SyncMetricsInterface

	syncSettings *settings.SyncSettings

	blockEventsQueue interfaces.BlockEventsQueueInterface
	blockFinalizer   interfaces.BlockFinalizerInterface

	blockchainRequester                        interfaces.BlockchainRequesterInterface
	agentCollectionBlockchainRequester         interfaces.AgentCollectionBlockchainRequesterInterface
	agentCollectionsManagerBlockchainRequester interfaces.AgentCollectionsManagerBlockchainRequesterInterface

	agentCollectionRepository common_repositories.AgentCollectionRepositoryInterface
	syncCheckpointRepository  common_repositories.SyncCheckpointRepositoryInterface

	nextBlockAfterGap atomic.Uint64
}

func NewBlockEventsGapEnqueuer(
	logger *zap.Logger,

	syncMetrics metrics_interfaces.SyncMetricsInterface,

	syncSettings *settings.SyncSettings,

	blockEventsQueue interfaces.BlockEventsQueueInterface,
	blockFinalizer interfaces.BlockFinalizerInterface,

	blockchainRequester interfaces.BlockchainRequesterInterface,
	agentCollectionBlockchainRequester interfaces.AgentCollectionBlockchainRequesterInterface,
	agentCollectionsManagerBlockchainRequester interfaces.AgentCollectionsManagerBlockchainRequesterInterface,

	agentCollectionRepository common_repositories.AgentCollectionRepositoryInterface,
	syncCheckpointRepository common_repositories.SyncCheckpointRepositoryInterface,
) *BlockEventsGapEnqueuer {
	return &BlockEventsGapEnqueuer{
		logger: logger,

		syncMetrics: syncMetrics,

		syncSettings: syncSettings,

		blockEventsQueue: blockEventsQueue,
		blockFinalizer:   blockFinalizer,

		blockchainRequester:                        blockchainRequester,
		agentCollectionBlockchainRequester:         agentCollectionBlockchainRequester,
		agentCollectionsManagerBlockchainRequester: agentCollectionsManagerBlockchainRequester,

		syncCheckpointRepository:  syncCheckpointRepository,
		agentCollectionRepository: agentCollectionRepository,
	}
}

func (b *BlockEventsGapEnqueuer) EnqueueGapSinceCheckpoint(ctx context.Context) error {
	b.nextBlockAfterGap.Store(0)

	toBlock, err := b.waitForLiveBlock(ctx, 0)
	if err != nil {
		return err
	}

	syncCheckpoint, err := b.syncCheckpointRepository.Get(ctx)
	if err != nil {
		return fmt.Errorf("failed to get sync checkpoint: %w", err)
	}

	minimumBlockToStartFrom := b.syncSettings.StartBlock
	if syncCheckpoint != nil && syncCheckpoint.Block > minimumBlockToStartFrom {
		minimumBlockToStartFrom = syncCheckpoint.Block + 1
	}

	if toBlock < minimumBlockToStartFrom {
		b.syncMetrics.RecordBackfilledBlocks(ctx, 0)
		return nil
	}

	b.logger.Info("Enqueuing block events gap",
		zap.Uint64("fromBlock", minimumBlockToStartFrom),
		zap.Uint64("toBlock", toBlock),
	)

	b.nextBlockAfterGap.Store(toBlock + 1)

	// A dequeued block may not be persisted yet, so carried across windows.
	knownCollections, err := b.loadKnownCollections(ctx)
	if err != nil {
		return err
	}

	return b.enqueueByWindow(ctx, minimumBlockToStartFrom, toBlock, func(from, to uint64) (int64, error) {
		enqueuedBlocks, err := b.enqueueGapWindow(ctx, from, to, knownCollections)
		if err != nil {
			return 0, err
		}

		b.blockEventsQueue.RaiseDequeueCeiling(ctx, to)

		return enqueuedBlocks, b.waitUntilDequeued(ctx, to)
	})
}

func (b *BlockEventsGapEnqueuer) EnqueueCollectionsGapSince(
	ctx context.Context,
	fromBlock uint64,
	collectionAddresses []common.Address,
) error {
	toBlock, err := b.waitForLiveBlock(ctx, fromBlock)
	if err != nil {
		return err
	}

	fromBlock = max(fromBlock, b.nextBlockAfterGap.Load())
	if toBlock < fromBlock {
		return nil
	}

	b.logger.Info("Enqueuing new collections gap",
		zap.Uint64("fromBlock", fromBlock),
		zap.Uint64("toBlock", toBlock),
		zap.Int("collectionsCount", len(collectionAddresses)),
	)

	if err := b.enqueueByWindow(ctx, fromBlock, toBlock, func(from, to uint64) (int64, error) {
		return b.enqueueCollectionEvents(ctx, from, to, nil, collectionAddresses)
	}); err != nil {
		return err
	}

	// Live events of these blocks may still be arriving.
	b.blockFinalizer.ScheduleFinalization(toBlock)

	return nil
}

// waitForLiveBlock also waits for the live node's head, else the events in between are lost.
func (b *BlockEventsGapEnqueuer) waitForLiveBlock(ctx context.Context, block uint64) (uint64, error) {
	liveBlock, err := b.blockchainRequester.GetLiveBlockNumber(ctx)
	if err != nil {
		return 0, fmt.Errorf("error getting live block number: %w", err)
	}

	return b.waitForBlock(ctx, max(block, *liveBlock))
}

// waitForBlock never gives up: a restart would meet the same lag.
func (b *BlockEventsGapEnqueuer) waitForBlock(ctx context.Context, block uint64) (uint64, error) {
	return retry.NewWithData[uint64](
		retry.Context(ctx),
		retry.Attempts(0),
		retry.Delay(blockReachedRetryDelay),
		retry.MaxDelay(blockReachedRetryMaxDelay),
		retry.DelayType(retry.BackOffDelay),
		retry.LastErrorOnly(true),
		retry.OnRetry(func(attempt uint, err error) {
			b.logger.Warn("Waiting for the rpc node to catch up", zap.Uint("attempt", attempt+1), zap.Error(err))
		}),
	).Do(func() (uint64, error) {
		currentBlock, err := b.blockchainRequester.GetLatestBlockNumber(ctx)
		if err != nil {
			return 0, retry.Unrecoverable(fmt.Errorf("error getting latest block number: %w", err))
		}
		if *currentBlock < block {
			return 0, fmt.Errorf("the rpc node is at block %d, before block %d", *currentBlock, block)
		}

		return *currentBlock, nil
	})
}

func (b *BlockEventsGapEnqueuer) waitUntilDequeued(ctx context.Context, block uint64) error {
	ticker := time.NewTicker(b.syncSettings.BlockEventsPollInterval)
	defer ticker.Stop()

	for !b.blockEventsQueue.IsDequeuedUpTo(block) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}

	return nil
}

func (b *BlockEventsGapEnqueuer) enqueueByWindow(
	ctx context.Context,
	from, to uint64,
	enqueueWindow func(from, to uint64) (int64, error),
) error {
	windowBlocks := b.syncSettings.GapWindowBlocks
	for windowStart := from; ; windowStart += windowBlocks {
		windowEnd := to
		if to-windowStart >= windowBlocks {
			windowEnd = windowStart + windowBlocks - 1
		}

		windowEnqueuedBlocks, err := enqueueWindow(windowStart, windowEnd)
		if err != nil {
			return fmt.Errorf("failed to enqueue gap window %d-%d: %w", windowStart, windowEnd, err)
		}
		b.syncMetrics.RecordBackfilledBlocks(ctx, windowEnqueuedBlocks)

		if windowEnd == to {
			return nil
		}
	}
}

func (b *BlockEventsGapEnqueuer) enqueueGapWindow(
	ctx context.Context,
	from, to uint64,
	knownCollections map[common.Address]struct{},
) (int64, error) {
	agentCollectionManagerCollectionCreatedEvents, err := b.getAgentCollectionManagerCollectionCreated(ctx, from, to)
	if err != nil {
		return 0, fmt.Errorf("failed to get agent collections manager collection created events: %w", err)
	}

	for _, event := range agentCollectionManagerCollectionCreatedEvents {
		knownCollections[event.CollectionAddress] = struct{}{}
	}

	return b.enqueueCollectionEvents(
		ctx,
		from,
		to,
		agentCollectionManagerCollectionCreatedEvents,
		lo.Keys(knownCollections),
	)
}

func (b *BlockEventsGapEnqueuer) enqueueCollectionEvents(
	ctx context.Context,
	from, to uint64,
	agentCollectionManagerCollectionCreatedEvents []*interfaces.CollectionCreatedEvent,
	agentCollectionRelatedAddresses []common.Address,
) (int64, error) {
	mintedEvents, err := b.getAgentCollectionV1Minted(ctx,
		from,
		to,
		agentCollectionRelatedAddresses,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to get agent collection v1 minted events: %w", err)
	}

	transferEvents, err := b.getAgentCollectionV1Transfer(ctx,
		from,
		to,
		agentCollectionRelatedAddresses,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to get agent collection v1 transfer events: %w", err)
	}

	imageUpdatedEvents, err := b.getAgentCollectionV1AgentImageUpdated(ctx,
		from,
		to,
		agentCollectionRelatedAddresses,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to get agent collection v1 agent image updated events: %w", err)
	}

	imageRemovedEvents, err := b.getAgentCollectionV1AgentImageRemoved(ctx,
		from,
		to,
		agentCollectionRelatedAddresses,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to get agent collection v1 agent image removed events: %w", err)
	}

	attributeUpdatedEvents, err := b.getAgentCollectionV1AgentAttributeUpdated(ctx,
		from,
		to,
		agentCollectionRelatedAddresses,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to get agent collection v1 agent attribute updated events: %w", err)
	}

	walletAddedEvents, err := b.getAgentCollectionV1AgentAddressAdded(ctx,
		from,
		to,
		agentCollectionRelatedAddresses,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to get agent collection v1 agent wallet added events: %w", err)
	}

	walletRemovedEvents, err := b.getAgentCollectionV1AgentAddressRemoved(ctx,
		from,
		to,
		agentCollectionRelatedAddresses,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to get agent collection v1 agent wallet removed events: %w", err)
	}

	mintProposalCreatedEvents, err := b.getAgentCollectionV1MintProposalCreated(ctx,
		from,
		to,
		agentCollectionRelatedAddresses,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to get agent collection v1 mint proposal created events: %w", err)
	}

	mintProposalRemovedEvents, err := b.getAgentCollectionV1MintProposalRemoved(ctx,
		from,
		to,
		agentCollectionRelatedAddresses,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to get agent collection v1 mint proposal removed events: %w", err)
	}

	collectionCreatedEventsByBlock := lo.GroupBy(
		agentCollectionManagerCollectionCreatedEvents,
		func(item *interfaces.CollectionCreatedEvent) uint64 {
			return item.BlockNumber
		},
	)

	mintedEventsByBlock := lo.GroupBy(mintedEvents, func(item *interfaces.MintedEvent) uint64 {
		return item.BlockNumber
	})

	transferEventsByBlock := lo.GroupBy(transferEvents, func(item *interfaces.TransferEvent) uint64 {
		return item.BlockNumber
	})

	imageUpdatedEventsByBlock := lo.GroupBy(
		imageUpdatedEvents,
		func(item *interfaces.AgentImageUpdatedEvent) uint64 {
			return item.BlockNumber
		},
	)

	imageRemovedEventsByBlock := lo.GroupBy(
		imageRemovedEvents,
		func(item *interfaces.AgentImageRemovedEvent) uint64 {
			return item.BlockNumber
		},
	)

	attributeUpdatedEventsByBlock := lo.GroupBy(
		attributeUpdatedEvents,
		func(item *interfaces.AgentAttributeUpdatedEvent) uint64 {
			return item.BlockNumber
		},
	)

	walletAddedEventsByBlock := lo.GroupBy(
		walletAddedEvents,
		func(item *interfaces.AgentAddressAddedEvent) uint64 {
			return item.BlockNumber
		},
	)

	walletRemovedEventsByBlock := lo.GroupBy(
		walletRemovedEvents,
		func(item *interfaces.AgentAddressRemovedEvent) uint64 {
			return item.BlockNumber
		},
	)

	mintProposalCreatedEventsByBlock := lo.GroupBy(
		mintProposalCreatedEvents,
		func(item *interfaces.MintProposalCreatedEvent) uint64 {
			return item.BlockNumber
		},
	)

	mintProposalRemovedEventsByBlock := lo.GroupBy(
		mintProposalRemovedEvents,
		func(item *interfaces.MintProposalRemovedEvent) uint64 {
			return item.BlockNumber
		},
	)

	enqueuedBlocks := int64(0)

	for blockNumber := from; blockNumber <= to; blockNumber++ {
		collectionCreatedEventsForBlock := collectionCreatedEventsByBlock[blockNumber]

		mintedEventsForBlock := mintedEventsByBlock[blockNumber]
		transferEventsForBlock := transferEventsByBlock[blockNumber]
		imageUpdatedEventsForBlock := imageUpdatedEventsByBlock[blockNumber]
		imageRemovedEventsForBlock := imageRemovedEventsByBlock[blockNumber]
		attributeUpdatedEventsForBlock := attributeUpdatedEventsByBlock[blockNumber]
		walletAddedEventsForBlock := walletAddedEventsByBlock[blockNumber]
		walletRemovedEventsForBlock := walletRemovedEventsByBlock[blockNumber]
		mintProposalCreatedEventsForBlock := mintProposalCreatedEventsByBlock[blockNumber]
		mintProposalRemovedEventsForBlock := mintProposalRemovedEventsByBlock[blockNumber]

		if len(collectionCreatedEventsForBlock) == 0 &&
			len(mintedEventsForBlock) == 0 &&
			len(transferEventsForBlock) == 0 &&
			len(imageUpdatedEventsForBlock) == 0 &&
			len(imageRemovedEventsForBlock) == 0 &&
			len(attributeUpdatedEventsForBlock) == 0 &&
			len(walletAddedEventsForBlock) == 0 &&
			len(walletRemovedEventsForBlock) == 0 &&
			len(mintProposalCreatedEventsForBlock) == 0 &&
			len(mintProposalRemovedEventsForBlock) == 0 {
			continue
		}

		enqueuedBlocks++

		if err = b.blockEventsQueue.AddAgentCollectionsManagerCollectionCreatedEvents(
			ctx,
			blockNumber,
			collectionCreatedEventsForBlock,
		); err != nil {
			return 0, fmt.Errorf(
				"failed to enqueue agent collections manager collection created events for block %d: %w",
				blockNumber,
				err,
			)
		}

		if err = b.blockEventsQueue.AddAgentCollectionV1MintedEvents(
			ctx,
			blockNumber,
			mintedEventsForBlock,
		); err != nil {
			return 0, fmt.Errorf(
				"failed to enqueue agent collection v1 minted events for block %d: %w",
				blockNumber,
				err,
			)
		}

		if err = b.blockEventsQueue.AddAgentCollectionV1TransferEvents(
			ctx,
			blockNumber,
			transferEventsForBlock,
		); err != nil {
			return 0, fmt.Errorf(
				"failed to enqueue agent collection v1 transfer events for block %d: %w",
				blockNumber,
				err,
			)
		}

		if err = b.blockEventsQueue.AddAgentCollectionV1AgentImageUpdatedEvents(
			ctx,
			blockNumber,
			imageUpdatedEventsForBlock,
		); err != nil {
			return 0, fmt.Errorf(
				"failed to enqueue agent collection v1 agent image updated events for block %d: %w",
				blockNumber,
				err,
			)
		}

		if err = b.blockEventsQueue.AddAgentCollectionV1AgentImageRemovedEvents(
			ctx,
			blockNumber,
			imageRemovedEventsForBlock,
		); err != nil {
			return 0, fmt.Errorf(
				"failed to enqueue agent collection v1 agent image removed events for block %d: %w",
				blockNumber,
				err,
			)
		}

		if err = b.blockEventsQueue.AddAgentCollectionV1AgentAttributeUpdatedEvents(
			ctx,
			blockNumber,
			attributeUpdatedEventsForBlock,
		); err != nil {
			return 0, fmt.Errorf(
				"failed to enqueue agent collection v1 agent attribute updated events for block %d: %w",
				blockNumber,
				err,
			)
		}

		if err = b.blockEventsQueue.AddAgentCollectionV1AgentAddressAddedEvents(
			ctx,
			blockNumber,
			walletAddedEventsForBlock,
		); err != nil {
			return 0, fmt.Errorf(
				"failed to enqueue agent collection v1 agent wallet added events for block %d: %w",
				blockNumber,
				err,
			)
		}

		if err = b.blockEventsQueue.AddAgentCollectionV1AgentAddressRemovedEvents(
			ctx,
			blockNumber,
			walletRemovedEventsForBlock,
		); err != nil {
			return 0, fmt.Errorf(
				"failed to enqueue agent collection v1 agent wallet removed events for block %d: %w",
				blockNumber,
				err,
			)
		}

		if err = b.blockEventsQueue.AddAgentCollectionV1MintProposalCreatedEvents(
			ctx,
			blockNumber,
			mintProposalCreatedEventsForBlock,
		); err != nil {
			return 0, fmt.Errorf(
				"failed to enqueue agent collection v1 mint proposal created events for block %d: %w",
				blockNumber,
				err,
			)
		}

		if err = b.blockEventsQueue.AddAgentCollectionV1MintProposalRemovedEvents(
			ctx,
			blockNumber,
			mintProposalRemovedEventsForBlock,
		); err != nil {
			return 0, fmt.Errorf(
				"failed to enqueue agent collection v1 mint proposal removed events for block %d: %w",
				blockNumber,
				err,
			)
		}
	}

	return enqueuedBlocks, nil
}

func (s *BlockEventsGapEnqueuer) loadKnownCollections(ctx context.Context) (map[common.Address]struct{}, error) {
	inDatabaseCollections, err := s.agentCollectionRepository.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent collections from database: %w", err)
	}

	knownCollections := make(map[common.Address]struct{}, len(inDatabaseCollections))
	for _, collection := range inDatabaseCollections {
		knownCollections[common.HexToAddress(collection.Address)] = struct{}{}
	}

	return knownCollections, nil
}

func (s *BlockEventsGapEnqueuer) getAgentCollectionV1Minted(
	ctx context.Context,
	from, to uint64,
	collectionAddresses []common.Address,
) ([]*interfaces.MintedEvent, error) {
	s.logger.Debug("Starting to get agent collection v1 minted events")

	events, err := s.agentCollectionBlockchainRequester.GetAgentCollectionV1MintedEvent(
		ctx,
		from,
		to,
		collectionAddresses,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent collection v1 minted events: %w", err)
	}

	s.logger.Debug("Fetched agent collection v1 minted events",
		zap.Int("eventsCount", len(events)),
	)

	return events, nil
}

func (s *BlockEventsGapEnqueuer) getAgentCollectionV1Transfer(
	ctx context.Context,
	from, to uint64,
	collectionAddresses []common.Address,
) ([]*interfaces.TransferEvent, error) {
	s.logger.Debug("Starting to get agent collection v1 transfer events")

	events, err := s.agentCollectionBlockchainRequester.GetAgentCollectionV1TransferEvent(
		ctx,
		from,
		to,
		collectionAddresses,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent collection v1 transfer events: %w", err)
	}

	s.logger.Debug("Fetched agent collection v1 transfer events",
		zap.Int("eventsCount", len(events)),
	)

	return events, nil
}

func (s *BlockEventsGapEnqueuer) getAgentCollectionV1AgentImageUpdated(
	ctx context.Context,
	from, to uint64,
	collectionAddresses []common.Address,
) ([]*interfaces.AgentImageUpdatedEvent, error) {
	s.logger.Debug("Starting to get agent collection v1 agent image updated events")

	events, err := s.agentCollectionBlockchainRequester.GetAgentCollectionV1AgentImageUpdatedEvent(ctx,
		from,
		to,
		collectionAddresses,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent collection v1 agent image updated events: %w", err)
	}

	s.logger.Debug("Fetched agent collection v1 agent image updated events",
		zap.Int("eventsCount", len(events)),
	)

	return events, nil
}

func (s *BlockEventsGapEnqueuer) getAgentCollectionV1AgentImageRemoved(
	ctx context.Context,
	from, to uint64,
	collectionAddresses []common.Address,
) ([]*interfaces.AgentImageRemovedEvent, error) {
	s.logger.Debug("Starting to get agent collection v1 agent image removed events")

	events, err := s.agentCollectionBlockchainRequester.GetAgentCollectionV1AgentImageRemovedEvent(ctx,
		from,
		to,
		collectionAddresses,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent collection v1 agent image removed events: %w", err)
	}

	s.logger.Debug("Fetched agent collection v1 agent image removed events",
		zap.Int("eventsCount", len(events)),
	)

	return events, nil
}

func (s *BlockEventsGapEnqueuer) getAgentCollectionV1AgentAttributeUpdated(
	ctx context.Context,
	from, to uint64,
	collectionAddresses []common.Address,
) ([]*interfaces.AgentAttributeUpdatedEvent, error) {
	s.logger.Debug("Starting to get agent collection v1 agent attribute updated events")

	events, err := s.agentCollectionBlockchainRequester.GetAgentCollectionV1AgentAttributeUpdatedEvent(ctx,
		from,
		to,
		collectionAddresses,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent collection v1 agent attribute updated events: %w", err)
	}

	s.logger.Debug("Fetched agent collection v1 agent attribute updated events",
		zap.Int("eventsCount", len(events)),
	)

	return events, nil
}

func (s *BlockEventsGapEnqueuer) getAgentCollectionV1AgentAddressAdded(
	ctx context.Context,
	from, to uint64,
	collectionAddresses []common.Address,
) ([]*interfaces.AgentAddressAddedEvent, error) {
	s.logger.Debug("Starting to get agent collection v1 agent wallet added events")

	events, err := s.agentCollectionBlockchainRequester.GetAgentCollectionV1AgentAddressAddedEvent(ctx,
		from,
		to,
		collectionAddresses,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent collection v1 agent wallet added events: %w", err)
	}

	s.logger.Debug("Fetched agent collection v1 agent wallet added events",
		zap.Int("eventsCount", len(events)),
	)

	return events, nil
}

func (s *BlockEventsGapEnqueuer) getAgentCollectionV1AgentAddressRemoved(
	ctx context.Context,
	from, to uint64,
	collectionAddresses []common.Address,
) ([]*interfaces.AgentAddressRemovedEvent, error) {
	s.logger.Debug("Starting to get agent collection v1 agent wallet removed events")

	events, err := s.agentCollectionBlockchainRequester.GetAgentCollectionV1AgentAddressRemovedEvent(ctx,
		from,
		to,
		collectionAddresses,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent collection v1 agent wallet removed events: %w", err)
	}

	s.logger.Debug("Fetched agent collection v1 agent wallet removed events",
		zap.Int("eventsCount", len(events)),
	)

	return events, nil
}

func (s *BlockEventsGapEnqueuer) getAgentCollectionV1MintProposalCreated(
	ctx context.Context,
	from, to uint64,
	collectionAddresses []common.Address,
) ([]*interfaces.MintProposalCreatedEvent, error) {
	s.logger.Debug("Starting to get agent collection v1 mint proposal created events")

	events, err := s.agentCollectionBlockchainRequester.GetAgentCollectionV1MintProposalCreatedEvent(ctx,
		from,
		to,
		collectionAddresses,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent collection v1 mint proposal created events: %w", err)
	}

	s.logger.Debug("Fetched agent collection v1 mint proposal created events",
		zap.Int("eventsCount", len(events)),
	)

	return events, nil
}

func (s *BlockEventsGapEnqueuer) getAgentCollectionV1MintProposalRemoved(
	ctx context.Context,
	from, to uint64,
	collectionAddresses []common.Address,
) ([]*interfaces.MintProposalRemovedEvent, error) {
	s.logger.Debug("Starting to get agent collection v1 mint proposal removed events")

	events, err := s.agentCollectionBlockchainRequester.GetAgentCollectionV1MintProposalRemovedEvent(ctx,
		from,
		to,
		collectionAddresses,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent collection v1 mint proposal removed events: %w", err)
	}

	s.logger.Debug("Fetched agent collection v1 mint proposal removed events",
		zap.Int("eventsCount", len(events)),
	)

	return events, nil
}

func (s *BlockEventsGapEnqueuer) getAgentCollectionManagerCollectionCreated(
	ctx context.Context,
	from, to uint64,
) ([]*interfaces.CollectionCreatedEvent, error) {
	s.logger.Debug("Starting to get agent collections manager collection created events")

	events, err := s.agentCollectionsManagerBlockchainRequester.GetAgentCollectionsManagerCollectionCreatedEvent(ctx,
		from,
		to,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent collections manager collection created events: %w", err)
	}

	s.logger.Debug("Fetched agent collections manager collection created events",
		zap.Int("eventsCount", len(events)),
	)

	return events, nil
}
