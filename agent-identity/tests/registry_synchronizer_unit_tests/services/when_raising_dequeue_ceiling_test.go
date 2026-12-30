package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common/abi"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/services"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/settings"
	sync_metrics_mocks "github.com/6022-labs/agentic-orchestrator/agent-identity/tests/registry_synchronizer_mocks/metrics_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenRaisingDequeueCeilingTestingSuite struct {
	sut *services.BlockEventsQueue
}

func WhenRaisingDequeueCeilingBeforeEach(t *testing.T) *WhenRaisingDequeueCeilingTestingSuite {
	mockSyncMetrics := sync_metrics_mocks.NewMockSyncMetricsInterface(gomock.NewController(t))
	mockSyncMetrics.EXPECT().RecordQueueState(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockSyncMetrics.EXPECT().RecordHighestBlockWithEvents(gomock.Any(), gomock.Any()).AnyTimes()

	return &WhenRaisingDequeueCeilingTestingSuite{
		sut: services.NewBlockEventsQueue(
			zap.NewNop(),
			mockSyncMetrics,
			&settings.SyncSettings{StartBlock: 1, BlockFinalizationDelay: 10 * time.Millisecond},
		),
	}
}

func (suite *WhenRaisingDequeueCeilingTestingSuite) addFinalizedBlock(t *testing.T, blockNumber uint64) {
	assert.NoError(t, suite.sut.AddAgentCollectionV1MintedEvents(
		context.Background(),
		blockNumber,
		[]*abi.AgentCollectionV1Minted{{}},
	))
	waitForFinalization()
}

func TestWhenRaisingDequeueCeiling(t *testing.T) {
	t.Parallel()

	t.Run("Given the ceiling was never raised", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not dequeue any block", func(t *testing.T) {
			t.Parallel()
			suite := WhenRaisingDequeueCeilingBeforeEach(t)
			suite.addFinalizedBlock(t, 10)

			_, item := suite.sut.Dequeue(context.Background())

			assert.Nil(t, item)
		})
	})

	t.Run("Given a block at the ceiling", func(t *testing.T) {
		t.Parallel()

		t.Run("Should dequeue it", func(t *testing.T) {
			t.Parallel()
			suite := WhenRaisingDequeueCeilingBeforeEach(t)
			suite.addFinalizedBlock(t, 10)

			suite.sut.RaiseDequeueCeiling(10)

			blockNumber, item := suite.sut.Dequeue(context.Background())
			assert.Equal(t, uint64(10), blockNumber)
			assert.NotNil(t, item)
		})
	})

	t.Run("Given the ceiling is already higher", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not lower it", func(t *testing.T) {
			t.Parallel()
			suite := WhenRaisingDequeueCeilingBeforeEach(t)
			suite.addFinalizedBlock(t, 15)
			suite.sut.RaiseDequeueCeiling(20)

			suite.sut.RaiseDequeueCeiling(10)

			blockNumber, item := suite.sut.Dequeue(context.Background())
			assert.Equal(t, uint64(15), blockNumber)
			assert.NotNil(t, item)
		})
	})

	t.Run("Given a block above the ceiling", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep it in the queue", func(t *testing.T) {
			t.Parallel()
			suite := WhenRaisingDequeueCeilingBeforeEach(t)
			suite.addFinalizedBlock(t, 11)

			suite.sut.RaiseDequeueCeiling(10)

			_, item := suite.sut.Dequeue(context.Background())
			assert.Nil(t, item)
			assert.False(t, suite.sut.IsDequeuedUpTo(11))
		})
	})
}
