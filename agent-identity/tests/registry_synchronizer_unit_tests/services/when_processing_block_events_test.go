package services_test

import (
	"context"
	"math/big"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/common/recovery"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common/abi"
	sync_metrics_interfaces "github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/models"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/services"
	service_interfaces "github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/services/interfaces"
	sync_traces_interfaces "github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/traces/interfaces"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/common_tests"
	sync_metrics_mocks "github.com/6022-labs/agentic-orchestrator/agent-identity/tests/registry_synchronizer_mocks/metrics_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/registry_synchronizer_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/registry_synchronizer_mocks/services_mocks/interfaces_mocks"
	sync_traces_mocks "github.com/6022-labs/agentic-orchestrator/agent-identity/tests/registry_synchronizer_mocks/traces_mocks/interfaces_mocks"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenProcessingBlockEventsTestingSuite struct {
	syncMetricsMock                       *sync_metrics_mocks.MockSyncMetricsInterface
	syncCheckpointRepositoryMock          *repositories_mocks.MockSyncCheckpointRepositoryInterface
	mintedEventHandlerMock                *interfaces_mocks.MockMintedEventHandlerInterface
	transferEventHandlerMock              *interfaces_mocks.MockTransferEventHandlerInterface
	agentImageUpdatedEventHandlerMock     *interfaces_mocks.MockAgentImageUpdatedEventHandlerInterface
	agentImageRemovedEventHandlerMock     *interfaces_mocks.MockAgentImageRemovedEventHandlerInterface
	mintProposalCreatedEventHandlerMock   *interfaces_mocks.MockMintProposalCreatedEventHandlerInterface
	mintProposalRemovedEventHandlerMock   *interfaces_mocks.MockMintProposalRemovedEventHandlerInterface
	agentAttributeUpdatedEventHandlerMock *interfaces_mocks.MockAgentAttributeUpdatedEventHandlerInterface
	agentAddressAddedEventHandlerMock     *interfaces_mocks.MockAgentAddressAddedEventHandlerInterface
	agentAddressRemovedEventHandlerMock   *interfaces_mocks.MockAgentAddressRemovedEventHandlerInterface
	collectionCreatedEventHandlerMock     *interfaces_mocks.MockCollectionCreatedEventHandlerInterface
	onBlockProcessedHandlerMock           *interfaces_mocks.MockOnBlockProcessedHandlerInterface
	blockEventsGapEnqueuerMock            *interfaces_mocks.MockBlockEventsGapEnqueuerInterface

	sut *services.BlockEventsProcessor
}

func WhenProcessingBlockEventsBeforeEach(t *testing.T) *WhenProcessingBlockEventsTestingSuite {
	mockController := gomock.NewController(t)

	syncCheckpointRepositoryMock := repositories_mocks.NewMockSyncCheckpointRepositoryInterface(mockController)
	mintedEventHandlerMock := interfaces_mocks.NewMockMintedEventHandlerInterface(mockController)
	transferEventHandlerMock := interfaces_mocks.NewMockTransferEventHandlerInterface(mockController)
	agentImageUpdatedEventHandlerMock := interfaces_mocks.NewMockAgentImageUpdatedEventHandlerInterface(mockController)
	agentImageRemovedEventHandlerMock := interfaces_mocks.NewMockAgentImageRemovedEventHandlerInterface(mockController)
	mintProposalCreatedEventHandlerMock := interfaces_mocks.NewMockMintProposalCreatedEventHandlerInterface(
		mockController,
	)
	mintProposalRemovedEventHandlerMock := interfaces_mocks.NewMockMintProposalRemovedEventHandlerInterface(
		mockController,
	)
	agentAttributeUpdatedEventHandlerMock := interfaces_mocks.NewMockAgentAttributeUpdatedEventHandlerInterface(
		mockController,
	)
	agentAddressAddedEventHandlerMock := interfaces_mocks.NewMockAgentAddressAddedEventHandlerInterface(mockController)
	agentAddressRemovedEventHandlerMock := interfaces_mocks.NewMockAgentAddressRemovedEventHandlerInterface(
		mockController,
	)
	collectionCreatedEventHandlerMock := interfaces_mocks.NewMockCollectionCreatedEventHandlerInterface(mockController)

	onBlockProcessedHandlerMock := interfaces_mocks.NewMockOnBlockProcessedHandlerInterface(mockController)
	blockEventsGapEnqueuerMock := interfaces_mocks.NewMockBlockEventsGapEnqueuerInterface(mockController)

	syncMetricsMock := sync_metrics_mocks.NewMockSyncMetricsInterface(mockController)

	// Spans are not asserted here.
	syncTracerMock := sync_traces_mocks.NewMockSyncTracerInterface(mockController)
	spanMock := sync_traces_mocks.NewMockSpan(mockController)
	spanMock.EXPECT().End().AnyTimes()
	spanMock.EXPECT().Fail(gomock.Any()).AnyTimes()
	syncTracerMock.EXPECT().
		StartBlockProcessing(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ uint64) (context.Context, sync_traces_interfaces.Span) {
			return ctx, spanMock
		}).
		AnyTimes()
	syncTracerMock.EXPECT().
		StartEventHandling(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ string) (context.Context, sync_traces_interfaces.Span) {
			return ctx, spanMock
		}).
		AnyTimes()

	sut := services.NewBlockEventsProcessor(
		services.NewBlockEventsProcessorParams{
			Logger:                           zap.NewNop(),
			PanicRecoverer:                   recovery.NewPanicRecoverer(zap.NewNop()),
			SyncMetrics:                      syncMetricsMock,
			SyncTracer:                       syncTracerMock,
			SyncCheckpointRepository:         syncCheckpointRepositoryMock,
			AgentCollectionV1MintedHandler:   mintedEventHandlerMock,
			AgentCollectionV1TransferHandler: transferEventHandlerMock,
			AgentCollectionV1AgentImageUpdatedHandler:      agentImageUpdatedEventHandlerMock,
			AgentCollectionV1AgentImageRemovedHandler:      agentImageRemovedEventHandlerMock,
			AgentCollectionV1MintProposalCreatedHandler:    mintProposalCreatedEventHandlerMock,
			AgentCollectionV1MintProposalRemovedHandler:    mintProposalRemovedEventHandlerMock,
			AgentCollectionV1AgentAttributeUpdatedHandler:  agentAttributeUpdatedEventHandlerMock,
			AgentCollectionV1AgentAddressAddedHandler:      agentAddressAddedEventHandlerMock,
			AgentCollectionV1AgentAddressRemovedHandler:    agentAddressRemovedEventHandlerMock,
			AgentCollectionManagerCollectionCreatedHandler: collectionCreatedEventHandlerMock,
			OnBlockProcessedHandlers: []service_interfaces.OnBlockProcessedHandlerInterface{
				onBlockProcessedHandlerMock,
			},
			BlockEventsGapEnqueuer: blockEventsGapEnqueuerMock,
		},
	)

	return &WhenProcessingBlockEventsTestingSuite{
		syncMetricsMock:                       syncMetricsMock,
		syncCheckpointRepositoryMock:          syncCheckpointRepositoryMock,
		mintedEventHandlerMock:                mintedEventHandlerMock,
		transferEventHandlerMock:              transferEventHandlerMock,
		agentImageUpdatedEventHandlerMock:     agentImageUpdatedEventHandlerMock,
		agentImageRemovedEventHandlerMock:     agentImageRemovedEventHandlerMock,
		mintProposalCreatedEventHandlerMock:   mintProposalCreatedEventHandlerMock,
		mintProposalRemovedEventHandlerMock:   mintProposalRemovedEventHandlerMock,
		agentAttributeUpdatedEventHandlerMock: agentAttributeUpdatedEventHandlerMock,
		agentAddressAddedEventHandlerMock:     agentAddressAddedEventHandlerMock,
		agentAddressRemovedEventHandlerMock:   agentAddressRemovedEventHandlerMock,
		collectionCreatedEventHandlerMock:     collectionCreatedEventHandlerMock,
		onBlockProcessedHandlerMock:           onBlockProcessedHandlerMock,
		blockEventsGapEnqueuerMock:            blockEventsGapEnqueuerMock,

		sut: sut,
	}
}

func TestWhenProcessingBlockEvents(t *testing.T) {
	t.Parallel()

	newQueueItem := func() *service_interfaces.QueueItem {
		return &service_interfaces.QueueItem{
			AgentCollectionsManagerCollectionCreatedEvents: []*abi.AgentCollectionsManagerCollectionCreated{
				{
					CollectionId:      big.NewInt(1),
					CollectionAddress: common_tests.RandomEthAddress(),
					Name:              "Collection",
					Symbol:            "COL",
				},
			},
		}
	}

	t.Run("Given processing an event panics", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenProcessingBlockEventsTestingSuite) {
			suite.collectionCreatedEventHandlerMock.EXPECT().
				Handle(gomock.Any(), gomock.Any()).
				Do(func(context.Context, *abi.AgentCollectionsManagerCollectionCreated) { panic("boom") }).
				Times(1)
		}

		t.Run("Should record a failed block and return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingBlockEventsBeforeEach(t)
			initSuite(suite)

			suite.syncMetricsMock.EXPECT().
				RecordBlockProcessed(gomock.Any(), sync_metrics_interfaces.BlockOutcomeFailed, gomock.Any())

			err := suite.sut.ProcessBlock(context.Background(), 42, newQueueItem())

			assert.ErrorContains(t, err, "block 42")
			assert.ErrorContains(t, err, "panicked")
		})
	})

	t.Run("Given processing collection-created events fails once", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenProcessingBlockEventsTestingSuite, item *service_interfaces.QueueItem) {
			handler := suite.collectionCreatedEventHandlerMock.EXPECT()
			event := item.AgentCollectionsManagerCollectionCreatedEvents[0]
			gomock.InOrder(
				handler.Handle(gomock.Any(), event).Return(assert.AnError).Times(1),
				handler.Handle(gomock.Any(), event).Return(nil).Times(1),
			)
			suite.syncCheckpointRepositoryMock.EXPECT().
				Get(gomock.Any()).
				Return(&models.SyncCheckpoint{Block: 42}, nil).
				Times(1)
			suite.onBlockProcessedHandlerMock.EXPECT().OnBlockProcessed(gomock.Any(), uint64(42)).Times(1)
			suite.blockEventsGapEnqueuerMock.EXPECT().
				EnqueueCollectionsGapSince(gomock.Any(), uint64(42), gomock.Any()).
				Return(nil).
				Times(1)
		}

		t.Run("Should succeed on retry", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingBlockEventsBeforeEach(t)
			item := newQueueItem()
			initSuite(suite, item)

			suite.syncMetricsMock.EXPECT().
				RecordBlockProcessed(gomock.Any(), sync_metrics_interfaces.BlockOutcomeProcessed, gomock.Any())

			err := suite.sut.ProcessBlock(context.Background(), 42, item)

			assert.NoError(t, err)
		})
	})

	t.Run("Given processing collection-created events keeps failing", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenProcessingBlockEventsTestingSuite, item *service_interfaces.QueueItem) {
			suite.collectionCreatedEventHandlerMock.
				EXPECT().
				Handle(gomock.Any(), item.AgentCollectionsManagerCollectionCreatedEvents[0]).
				Return(assert.AnError).
				Times(3)
		}

		t.Run("Should fail after max retry attempts", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingBlockEventsBeforeEach(t)
			item := newQueueItem()
			initSuite(suite, item)

			suite.syncMetricsMock.EXPECT().
				RecordBlockProcessed(gomock.Any(), sync_metrics_interfaces.BlockOutcomeFailed, gomock.Any())

			err := suite.sut.ProcessBlock(context.Background(), 77, item)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "block 77: failed to process block events")
		})
	})

	t.Run("Given enqueuing the new collections gap fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenProcessingBlockEventsTestingSuite) {
			suite.collectionCreatedEventHandlerMock.EXPECT().Handle(gomock.Any(), gomock.Any()).Return(nil).Times(1)
			suite.syncCheckpointRepositoryMock.EXPECT().
				Get(gomock.Any()).
				Return(&models.SyncCheckpoint{Block: 42}, nil).
				Times(1)
			suite.onBlockProcessedHandlerMock.EXPECT().OnBlockProcessed(gomock.Any(), uint64(42)).Times(1)
			suite.blockEventsGapEnqueuerMock.EXPECT().
				EnqueueCollectionsGapSince(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(assert.AnError).
				Times(1)
			suite.syncMetricsMock.EXPECT().
				RecordBlockProcessed(gomock.Any(), sync_metrics_interfaces.BlockOutcomeFailed, gomock.Any()).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingBlockEventsBeforeEach(t)
			initSuite(suite)

			err := suite.sut.ProcessBlock(context.Background(), 42, newQueueItem())

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given the block creates a collection", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenProcessingBlockEventsTestingSuite) {
			suite.collectionCreatedEventHandlerMock.EXPECT().Handle(gomock.Any(), gomock.Any()).Return(nil).Times(1)
			suite.syncCheckpointRepositoryMock.EXPECT().
				Get(gomock.Any()).
				Return(&models.SyncCheckpoint{Block: 42}, nil).
				Times(1)
			suite.syncMetricsMock.EXPECT().
				RecordBlockProcessed(gomock.Any(), sync_metrics_interfaces.BlockOutcomeProcessed, gomock.Any()).
				Times(1)
		}

		t.Run("Should enqueue its gap once every listener saw the block", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingBlockEventsBeforeEach(t)
			item := newQueueItem()
			initSuite(suite)
			gomock.InOrder(
				suite.onBlockProcessedHandlerMock.EXPECT().OnBlockProcessed(gomock.Any(), uint64(42)).Times(1),
				suite.blockEventsGapEnqueuerMock.EXPECT().
					EnqueueCollectionsGapSince(gomock.Any(), uint64(42), []common.Address{
						item.AgentCollectionsManagerCollectionCreatedEvents[0].CollectionAddress,
					}).
					Return(nil).
					Times(1),
			)

			err := suite.sut.ProcessBlock(context.Background(), 42, item)

			assert.NoError(t, err)
		})
	})

	t.Run("Given the block creates the first collection ever synced", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenProcessingBlockEventsTestingSuite) {
			suite.collectionCreatedEventHandlerMock.EXPECT().Handle(gomock.Any(), gomock.Any()).Return(nil).Times(1)
			suite.syncCheckpointRepositoryMock.EXPECT().Get(gomock.Any()).Return(nil, nil).Times(1)
			suite.syncMetricsMock.EXPECT().RecordCheckpoint(gomock.Any(), uint64(41)).Times(1)
			suite.syncMetricsMock.EXPECT().
				RecordBlockProcessed(gomock.Any(), sync_metrics_interfaces.BlockOutcomeProcessed, gomock.Any()).
				Times(1)
			suite.onBlockProcessedHandlerMock.EXPECT().OnBlockProcessed(gomock.Any(), uint64(42)).Times(1)
			suite.blockEventsGapEnqueuerMock.EXPECT().
				EnqueueCollectionsGapSince(gomock.Any(), uint64(42), gomock.Any()).
				Return(nil).
				Times(1)
		}

		t.Run("Should save the checkpoint one block behind", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingBlockEventsBeforeEach(t)
			initSuite(suite)
			suite.syncCheckpointRepositoryMock.EXPECT().
				Save(gomock.Any(), gomock.Cond(func(c *models.SyncCheckpoint) bool { return c.Block == 41 })).
				Return(&models.SyncCheckpoint{Block: 41}, nil).
				Times(1)

			err := suite.sut.ProcessBlock(context.Background(), 42, newQueueItem())

			assert.NoError(t, err)
		})
	})

	t.Run("Given the block creates two collections", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenProcessingBlockEventsTestingSuite) {
			suite.collectionCreatedEventHandlerMock.EXPECT().Handle(gomock.Any(), gomock.Any()).Return(nil).Times(2)
			suite.syncCheckpointRepositoryMock.EXPECT().
				Get(gomock.Any()).
				Return(&models.SyncCheckpoint{Block: 42}, nil).
				Times(1)
			suite.syncMetricsMock.EXPECT().
				RecordBlockProcessed(gomock.Any(), sync_metrics_interfaces.BlockOutcomeProcessed, gomock.Any()).
				Times(1)
			suite.onBlockProcessedHandlerMock.EXPECT().OnBlockProcessed(gomock.Any(), uint64(42)).Times(1)
		}

		t.Run("Should enqueue the gap of both", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingBlockEventsBeforeEach(t)
			initSuite(suite)
			first := newQueueItem().AgentCollectionsManagerCollectionCreatedEvents[0]
			second := newQueueItem().AgentCollectionsManagerCollectionCreatedEvents[0]
			item := &service_interfaces.QueueItem{
				AgentCollectionsManagerCollectionCreatedEvents: []*abi.AgentCollectionsManagerCollectionCreated{
					first, second,
				},
			}
			suite.blockEventsGapEnqueuerMock.EXPECT().
				EnqueueCollectionsGapSince(
					gomock.Any(),
					uint64(42),
					[]common.Address{first.CollectionAddress, second.CollectionAddress},
				).
				Return(nil).
				Times(1)

			err := suite.sut.ProcessBlock(context.Background(), 42, item)

			assert.NoError(t, err)
		})
	})

	t.Run("Given a sync checkpoint before the block", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenProcessingBlockEventsTestingSuite) {
			suite.syncCheckpointRepositoryMock.EXPECT().
				Get(gomock.Any()).
				Return(&models.SyncCheckpoint{Block: 41}, nil).
				Times(1)
			suite.onBlockProcessedHandlerMock.EXPECT().OnBlockProcessed(gomock.Any(), uint64(42)).Times(1)
			suite.syncMetricsMock.EXPECT().RecordCheckpoint(gomock.Any(), uint64(42)).Times(1)
			suite.syncMetricsMock.EXPECT().
				RecordBlockProcessed(gomock.Any(), sync_metrics_interfaces.BlockOutcomeProcessed, gomock.Any()).
				Times(1)
		}

		t.Run("Should move it to the block", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingBlockEventsBeforeEach(t)
			initSuite(suite)
			suite.syncCheckpointRepositoryMock.EXPECT().
				Save(gomock.Any(), &models.SyncCheckpoint{Block: 42}).
				Return(&models.SyncCheckpoint{Block: 42}, nil).
				Times(1)

			err := suite.sut.ProcessBlock(context.Background(), 42, &service_interfaces.QueueItem{})

			assert.NoError(t, err)
		})
	})

	t.Run("Given the block carries every type of event", func(t *testing.T) {
		t.Parallel()

		item := newQueueItem()
		item.AgentCollectionV1MintedEvents = []*abi.AgentCollectionV1Minted{{}}
		item.AgentCollectionV1TransferEvents = []*abi.AgentCollectionV1Transfer{{}}
		item.AgentCollectionV1AgentImageUpdatedEvents = []*abi.AgentCollectionV1AgentImageUpdated{{}}
		item.AgentCollectionV1AgentImageRemovedEvents = []*abi.AgentCollectionV1AgentImageRemoved{{}}
		item.AgentCollectionV1MintProposalCreatedEvents = []*abi.AgentCollectionV1MintProposalCreated{{}}
		item.AgentCollectionV1MintProposalRemovedEvents = []*abi.AgentCollectionV1MintProposalRemoved{{}}
		item.AgentCollectionV1AgentAttributeUpdatedEvents = []*abi.AgentCollectionV1AgentAttributeUpdated{{}}
		item.AgentCollectionV1AgentAddressAddedEvents = []*abi.AgentCollectionV1AgentAddressAdded{{}}
		item.AgentCollectionV1AgentAddressRemovedEvents = []*abi.AgentCollectionV1AgentAddressRemoved{{}}

		initSuite := func(suite *WhenProcessingBlockEventsTestingSuite) {
			suite.syncCheckpointRepositoryMock.EXPECT().
				Get(gomock.Any()).
				Return(&models.SyncCheckpoint{Block: 51}, nil).
				Times(1)
			suite.onBlockProcessedHandlerMock.EXPECT().OnBlockProcessed(gomock.Any(), uint64(51)).Times(1)
			suite.blockEventsGapEnqueuerMock.EXPECT().
				EnqueueCollectionsGapSince(gomock.Any(), uint64(51), gomock.Any()).
				Return(nil).
				Times(1)
			suite.syncMetricsMock.EXPECT().
				RecordBlockProcessed(gomock.Any(), sync_metrics_interfaces.BlockOutcomeProcessed, gomock.Any()).
				Times(1)
		}

		t.Run("Should dispatch each to its handler, collections first and mints second", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingBlockEventsBeforeEach(t)
			initSuite(suite)
			gomock.InOrder(
				suite.collectionCreatedEventHandlerMock.EXPECT().
					Handle(gomock.Any(), item.AgentCollectionsManagerCollectionCreatedEvents[0]).
					Return(nil).
					Times(1),
				suite.mintedEventHandlerMock.EXPECT().
					Handle(gomock.Any(), item.AgentCollectionV1MintedEvents[0]).
					Return(nil).
					Times(1),
				suite.transferEventHandlerMock.EXPECT().
					Handle(gomock.Any(), item.AgentCollectionV1TransferEvents[0]).
					Return(nil).
					Times(1),
				suite.agentImageUpdatedEventHandlerMock.EXPECT().
					Handle(gomock.Any(), item.AgentCollectionV1AgentImageUpdatedEvents[0]).
					Return(nil).
					Times(1),
				suite.agentImageRemovedEventHandlerMock.EXPECT().
					Handle(gomock.Any(), item.AgentCollectionV1AgentImageRemovedEvents[0]).
					Return(nil).
					Times(1),
				suite.mintProposalCreatedEventHandlerMock.EXPECT().
					Handle(gomock.Any(), item.AgentCollectionV1MintProposalCreatedEvents[0]).
					Return(nil).
					Times(1),
				suite.mintProposalRemovedEventHandlerMock.EXPECT().
					Handle(gomock.Any(), item.AgentCollectionV1MintProposalRemovedEvents[0]).
					Return(nil).
					Times(1),
				suite.agentAttributeUpdatedEventHandlerMock.EXPECT().
					Handle(gomock.Any(), item.AgentCollectionV1AgentAttributeUpdatedEvents[0]).
					Return(nil).
					Times(1),
				suite.agentAddressAddedEventHandlerMock.EXPECT().
					Handle(gomock.Any(), item.AgentCollectionV1AgentAddressAddedEvents[0]).
					Return(nil).
					Times(1),
				suite.agentAddressRemovedEventHandlerMock.EXPECT().
					Handle(gomock.Any(), item.AgentCollectionV1AgentAddressRemovedEvents[0]).
					Return(nil).
					Times(1),
			)

			err := suite.sut.ProcessBlock(context.Background(), 51, item)

			assert.NoError(t, err)
		})
	})

	t.Run("Given an agent image removed handler fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenProcessingBlockEventsTestingSuite) *service_interfaces.QueueItem {
			imageRemoved := &abi.AgentCollectionV1AgentImageRemoved{TokenId: big.NewInt(2)}

			item := &service_interfaces.QueueItem{
				AgentCollectionV1AgentImageRemovedEvents: []*abi.AgentCollectionV1AgentImageRemoved{imageRemoved},
			}

			suite.agentImageRemovedEventHandlerMock.
				EXPECT().
				Handle(gomock.Any(), imageRemoved).
				Return(assert.AnError).
				Times(3)

			return item
		}

		t.Run("Should fail after max retry attempts", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingBlockEventsBeforeEach(t)
			item := initSuite(suite)

			suite.syncMetricsMock.EXPECT().
				RecordBlockProcessed(gomock.Any(), sync_metrics_interfaces.BlockOutcomeFailed, gomock.Any())

			err := suite.sut.ProcessBlock(context.Background(), 52, item)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to sync agent image removed events")
		})
	})
}
