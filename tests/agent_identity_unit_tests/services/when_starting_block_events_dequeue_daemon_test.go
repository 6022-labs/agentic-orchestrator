package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/settings"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenStartingBlockEventsDequeueDaemonTestingSuite struct {
	sut *services.BlockEventsDequeueDaemon

	mockBlockEventsQueue     *interfaces_mocks.MockBlockEventsQueueInterface
	mockBlockEventsProcessor *interfaces_mocks.MockBlockEventsProcessorInterface
}

func WhenStartingBlockEventsDequeueDaemonBeforeEach(t *testing.T) *WhenStartingBlockEventsDequeueDaemonTestingSuite {
	mockController := gomock.NewController(t)

	mockBlockEventsQueue := interfaces_mocks.NewMockBlockEventsQueueInterface(mockController)
	mockBlockEventsProcessor := interfaces_mocks.NewMockBlockEventsProcessorInterface(mockController)

	return &WhenStartingBlockEventsDequeueDaemonTestingSuite{
		sut: services.NewBlockEventsDequeueDaemon(
			zap.NewNop(),
			&settings.SyncSettings{BlockEventsPollInterval: 5 * time.Millisecond},
			mockBlockEventsQueue,
			mockBlockEventsProcessor,
		),
		mockBlockEventsQueue:     mockBlockEventsQueue,
		mockBlockEventsProcessor: mockBlockEventsProcessor,
	}
}

func TestWhenStartingBlockEventsDequeueDaemon(t *testing.T) {
	t.Parallel()

	t.Run("Given queued block events", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep processing them without blocking", func(t *testing.T) {
			t.Parallel()

			suite := WhenStartingBlockEventsDequeueDaemonBeforeEach(t)
			item := &interfaces.QueueItem{BlockNumber: 100}
			processed := make(chan struct{}, 100)
			suite.mockBlockEventsQueue.EXPECT().Dequeue(gomock.Any()).Return(uint64(100), item).MinTimes(2)
			suite.mockBlockEventsProcessor.EXPECT().
				ProcessBlock(gomock.Any(), uint64(100), item).
				DoAndReturn(func(context.Context, uint64, *interfaces.QueueItem) error {
					processed <- struct{}{}
					return nil
				}).
				MinTimes(2)

			assert.NoError(t, suite.sut.Start(context.Background()))
			<-processed
			<-processed
			suite.sut.Stop()

			assert.Empty(t, suite.sut.Failed())
		})
	})

	t.Run("Given processing fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report the error and process nothing more", func(t *testing.T) {
			t.Parallel()

			suite := WhenStartingBlockEventsDequeueDaemonBeforeEach(t)
			item := &interfaces.QueueItem{BlockNumber: 100}
			suite.mockBlockEventsQueue.EXPECT().Dequeue(gomock.Any()).Return(uint64(100), item).Times(1)
			suite.mockBlockEventsProcessor.EXPECT().
				ProcessBlock(gomock.Any(), uint64(100), item).
				Return(assert.AnError).
				Times(1)

			assert.NoError(t, suite.sut.Start(context.Background()))

			assert.Equal(t, assert.AnError, <-suite.sut.Failed())
			time.Sleep(20 * time.Millisecond)
			suite.sut.Stop()
		})
	})

	t.Run("Given processing is cancelled while the daemon runs", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report it", func(t *testing.T) {
			t.Parallel()

			suite := WhenStartingBlockEventsDequeueDaemonBeforeEach(t)
			item := &interfaces.QueueItem{BlockNumber: 100}
			suite.mockBlockEventsQueue.EXPECT().Dequeue(gomock.Any()).Return(uint64(100), item).Times(1)
			suite.mockBlockEventsProcessor.EXPECT().
				ProcessBlock(gomock.Any(), uint64(100), item).
				Return(context.Canceled).
				Times(1)

			assert.NoError(t, suite.sut.Start(context.Background()))

			assert.ErrorIs(t, <-suite.sut.Failed(), context.Canceled)
			suite.sut.Stop()
		})
	})

	t.Run("Given the daemon is already running", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the already running error", func(t *testing.T) {
			t.Parallel()

			suite := WhenStartingBlockEventsDequeueDaemonBeforeEach(t)
			suite.mockBlockEventsQueue.EXPECT().Dequeue(gomock.Any()).Return(uint64(0), nil).AnyTimes()
			assert.NoError(t, suite.sut.Start(context.Background()))
			defer suite.sut.Stop()

			err := suite.sut.Start(context.Background())

			assert.ErrorIs(t, err, interfaces.ErrBlockEventsDequeueDaemonRunning)
		})
	})

	t.Run("Given the daemon failed and was stopped", func(t *testing.T) {
		t.Parallel()

		t.Run("Should process blocks again", func(t *testing.T) {
			t.Parallel()

			suite := WhenStartingBlockEventsDequeueDaemonBeforeEach(t)
			item := &interfaces.QueueItem{BlockNumber: 100}
			processed := make(chan struct{})
			suite.mockBlockEventsQueue.EXPECT().Dequeue(gomock.Any()).Return(uint64(100), item).Times(2)
			gomock.InOrder(
				suite.mockBlockEventsProcessor.EXPECT().
					ProcessBlock(gomock.Any(), uint64(100), item).
					Return(assert.AnError),
				suite.mockBlockEventsProcessor.EXPECT().
					ProcessBlock(gomock.Any(), uint64(100), item).
					DoAndReturn(func(ctx context.Context, _ uint64, _ *interfaces.QueueItem) error {
						close(processed)
						<-ctx.Done()
						return ctx.Err()
					}),
			)
			assert.NoError(t, suite.sut.Start(context.Background()))
			assert.ErrorIs(t, <-suite.sut.Failed(), assert.AnError)
			suite.sut.Stop()

			assert.NoError(t, suite.sut.Start(context.Background()))

			<-processed
			suite.sut.Stop()
			assert.Empty(t, suite.sut.Failed())
		})
	})
}
