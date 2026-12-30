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
	"github.com/ethereum/go-ethereum/core/types"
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
	collectionCreatedEventHandlerMock     *interfaces_mocks.MockCollectionCreatedEventHandlerInterface

	sut *services.BlockEventsProcessor
}

func WhenProcessingBlockEventsBeforeEach(t *testing.T) *WhenProcessingBlockEventsTestingSuite {
	mockController := gomock.NewController(t, gomock.WithOverridableExpectations())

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
	collectionCreatedEventHandlerMock := interfaces_mocks.NewMockCollectionCreatedEventHandlerInterface(mockController)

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
			AgentCollectionManagerCollectionCreatedHandler: collectionCreatedEventHandlerMock,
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
		collectionCreatedEventHandlerMock:     collectionCreatedEventHandlerMock,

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
					Raw:               types.Log{},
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

	t.Run("Given processing block events fails once then succeeds on retry", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenProcessingBlockEventsTestingSuite, item *service_interfaces.QueueItem) {
			suite.collectionCreatedEventHandlerMock.
				EXPECT().
				Handle(gomock.Any(), item.AgentCollectionsManagerCollectionCreatedEvents[0]).
				Return(assert.AnError).
				Times(1)
			suite.collectionCreatedEventHandlerMock.
				EXPECT().
				Handle(gomock.Any(), item.AgentCollectionsManagerCollectionCreatedEvents[0]).
				Return(nil).
				Times(1)
			suite.syncCheckpointRepositoryMock.
				EXPECT().
				Get(gomock.Any()).
				Return(nil, nil)
			suite.syncCheckpointRepositoryMock.
				EXPECT().
				Save(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, entity *models.SyncCheckpoint) (*models.SyncCheckpoint, error) {
					assert.Equal(t, uint64(42), entity.Block)
					return entity, nil
				})
		}

		t.Run("Should retry then save checkpoint", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingBlockEventsBeforeEach(t)
			item := newQueueItem()
			initSuite(suite, item)

			suite.syncMetricsMock.EXPECT().
				RecordBlockProcessed(gomock.Any(), sync_metrics_interfaces.BlockOutcomeProcessed, gomock.Any())
			suite.syncMetricsMock.EXPECT().RecordCheckpoint(gomock.Any(), uint64(42))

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

			assert.Error(t, err)
			assert.ErrorContains(t, err, "block 77: failed to process block events")
		})
	})

	t.Run("Given the block carries agent image events", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenProcessingBlockEventsTestingSuite) *service_interfaces.QueueItem {
			imageUpdated := &abi.AgentCollectionV1AgentImageUpdated{TokenId: big.NewInt(1), Raw: types.Log{}}
			imageRemoved := &abi.AgentCollectionV1AgentImageRemoved{TokenId: big.NewInt(1), Raw: types.Log{}}

			item := &service_interfaces.QueueItem{
				AgentCollectionV1AgentImageUpdatedEvents: []*abi.AgentCollectionV1AgentImageUpdated{imageUpdated},
				AgentCollectionV1AgentImageRemovedEvents: []*abi.AgentCollectionV1AgentImageRemoved{imageRemoved},
			}

			suite.agentImageUpdatedEventHandlerMock.
				EXPECT().
				Handle(gomock.Any(), imageUpdated).
				Return(nil).
				Times(1)
			suite.agentImageRemovedEventHandlerMock.
				EXPECT().
				Handle(gomock.Any(), imageRemoved).
				Return(nil).
				Times(1)
			suite.syncCheckpointRepositoryMock.
				EXPECT().
				Get(gomock.Any()).
				Return(nil, nil)
			suite.syncCheckpointRepositoryMock.
				EXPECT().
				Save(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, entity *models.SyncCheckpoint) (*models.SyncCheckpoint, error) {
					return entity, nil
				})

			return item
		}

		t.Run("Should dispatch them to their handlers", func(t *testing.T) {
			t.Parallel()

			suite := WhenProcessingBlockEventsBeforeEach(t)
			item := initSuite(suite)

			suite.syncMetricsMock.EXPECT().
				RecordBlockProcessed(gomock.Any(), sync_metrics_interfaces.BlockOutcomeProcessed, gomock.Any())
			suite.syncMetricsMock.EXPECT().RecordCheckpoint(gomock.Any(), uint64(51))

			err := suite.sut.ProcessBlock(context.Background(), 51, item)

			assert.NoError(t, err)
		})
	})

	t.Run("Given an agent image removed handler fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenProcessingBlockEventsTestingSuite) *service_interfaces.QueueItem {
			imageRemoved := &abi.AgentCollectionV1AgentImageRemoved{TokenId: big.NewInt(2), Raw: types.Log{}}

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

			assert.Error(t, err)
			assert.ErrorContains(t, err, "failed to sync agent image removed events")
		})
	})
}
