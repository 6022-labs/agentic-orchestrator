package services_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	sync_metrics_mocks "github.com/6022-labs/agentic-orchestrator/tests/agent_identity_mocks/metrics_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type WhenResettingBlockEventsQueueTestingSuite struct {
	sut *services.BlockEventsQueue
}

func WhenResettingBlockEventsQueueBeforeEach(t *testing.T) *WhenResettingBlockEventsQueueTestingSuite {
	mockSyncMetrics := sync_metrics_mocks.NewMockSyncMetricsInterface(gomock.NewController(t))
	mockSyncMetrics.EXPECT().RecordQueueState(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockSyncMetrics.EXPECT().RecordHighestBlockWithEvents(gomock.Any(), gomock.Any()).AnyTimes()

	return &WhenResettingBlockEventsQueueTestingSuite{sut: services.NewBlockEventsQueue(mockSyncMetrics)}
}

func (s *WhenResettingBlockEventsQueueTestingSuite) addBlock(t *testing.T, blockNumber uint64) {
	require.NoError(t, s.sut.AddAgentCollectionV1MintedEvents(
		t.Context(),
		blockNumber,
		[]*interfaces.MintedEvent{{}},
	))
}

func TestWhenResettingBlockEventsQueue(t *testing.T) {
	t.Parallel()

	t.Run("Given a queued block below the ceiling", func(t *testing.T) {
		t.Parallel()

		initSuite := func(t *testing.T, suite *WhenResettingBlockEventsQueueTestingSuite) {
			suite.addBlock(t, 10)
			suite.sut.RaiseDequeueCeiling(t.Context(), 10)
		}

		t.Run("Should have no block left to dequeue", func(t *testing.T) {
			t.Parallel()

			suite := WhenResettingBlockEventsQueueBeforeEach(t)
			initSuite(t, suite)

			suite.sut.Reset(t.Context())

			assert.True(t, suite.sut.IsDequeuedUpTo(10))
		})

		t.Run("Should hold the block added again", func(t *testing.T) {
			t.Parallel()

			suite := WhenResettingBlockEventsQueueBeforeEach(t)
			initSuite(t, suite)

			suite.sut.Reset(t.Context())

			suite.addBlock(t, 10)
			_, item := suite.sut.Dequeue(t.Context())
			assert.Nil(t, item)
		})

		t.Run("Should dequeue only the events added again", func(t *testing.T) {
			t.Parallel()

			suite := WhenResettingBlockEventsQueueBeforeEach(t)
			initSuite(t, suite)

			suite.sut.Reset(t.Context())

			suite.addBlock(t, 10)
			suite.sut.RaiseDequeueCeiling(t.Context(), 10)
			blockNumber, item := suite.sut.Dequeue(t.Context())
			assert.Equal(t, uint64(10), blockNumber)
			require.NotNil(t, item)
			assert.Len(t, item.AgentCollectionV1MintedEvents, 1)
		})
	})
}
