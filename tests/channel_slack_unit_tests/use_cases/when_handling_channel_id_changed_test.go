package use_cases_test

import (
	"context"

	"testing"

	traces_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/traces/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	channel_metrics_mocks "github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/metrics_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/repositories_mocks"
	channel_traces_mocks "github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/traces_mocks/interfaces_mocks"
	runtime_common_mocks "github.com/6022-labs/agentic-orchestrator/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenHandlingChannelIdChangedTestingSuite struct {
	sut *use_cases.HandleChannelIdChanged

	mockSlackChannelRepository      *repositories_mocks.MockSlackChannelRepositoryInterface
	mockSlackConversationRepository *repositories_mocks.MockSlackConversationRepositoryInterface
	mockSlackMessageRepository      *repositories_mocks.MockSlackMessageRepositoryInterface

	mockUnitOfWorkFactory *runtime_common_mocks.MockUnitOfWorkFactoryInterface
	mockUnitOfWork        *runtime_common_mocks.MockUnitOfWorkInterface
	unitOfWorkCtx         context.Context
}

func WhenHandlingChannelIdChangedBeforeEach(t *testing.T) *WhenHandlingChannelIdChangedTestingSuite {
	mockController := gomock.NewController(t)

	mockChannelMetrics := channel_metrics_mocks.NewMockChannelMetricsInterface(mockController)
	mockChannelMetrics.EXPECT().
		RecordEvent(gomock.Any(), "channel.id_changed", gomock.Any(), gomock.Any()).
		Times(1)

	// Spans are not asserted here.
	mockChannelTracer := channel_traces_mocks.NewMockChannelTracerInterface(mockController)
	mockSpan := channel_traces_mocks.NewMockSpan(mockController)
	mockSpan.EXPECT().End().AnyTimes()
	mockSpan.EXPECT().Fail(gomock.Any()).AnyTimes()
	mockChannelTracer.EXPECT().
		StartEventHandling(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ string) (context.Context, traces_interfaces.Span) {
			return ctx, mockSpan
		}).
		AnyTimes()

	mockSlackChannelRepository := repositories_mocks.NewMockSlackChannelRepositoryInterface(mockController)
	mockSlackConversationRepository := repositories_mocks.NewMockSlackConversationRepositoryInterface(mockController)
	mockSlackMessageRepository := repositories_mocks.NewMockSlackMessageRepositoryInterface(mockController)

	mockUnitOfWorkFactory := runtime_common_mocks.NewMockUnitOfWorkFactoryInterface(mockController)
	mockUnitOfWork := runtime_common_mocks.NewMockUnitOfWorkInterface(mockController)
	unitOfWorkCtx := context.WithValue(context.Background(), unitOfWorkCtxKey{}, true)
	mockUnitOfWork.EXPECT().Context().Return(unitOfWorkCtx).AnyTimes()

	sut := use_cases.NewHandleChannelIdChanged(
		mockChannelMetrics,
		mockChannelTracer,
		zap.NewNop(),
		mockSlackChannelRepository,
		mockSlackConversationRepository,
		mockSlackMessageRepository,
		mockUnitOfWorkFactory,
	)

	return &WhenHandlingChannelIdChangedTestingSuite{
		sut: sut,

		mockSlackChannelRepository:      mockSlackChannelRepository,
		mockSlackConversationRepository: mockSlackConversationRepository,
		mockSlackMessageRepository:      mockSlackMessageRepository,

		mockUnitOfWorkFactory: mockUnitOfWorkFactory,
		mockUnitOfWork:        mockUnitOfWork,
		unitOfWorkCtx:         unitOfWorkCtx,
	}
}

func TestWhenHandlingChannelIdChanged(t *testing.T) {
	t.Parallel()

	t.Run("Given the unit of work fails to start", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingChannelIdChangedTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(nil, assert.AnError).Times(1)
		}

		t.Run("Should return the error without moving the channel", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingChannelIdChangedBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Handle(context.Background(), &requests.ChannelIdChangedRequest{
				Event: requests.ChannelIdChangedEvent{
					OldChannelId: "channel_id",
					NewChannelId: "new_channel_id",
				},
			})

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to start the unit of work")
		})
	})

	t.Run("Given an error occurs while updating channel id", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingChannelIdChangedTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackChannelRepository.EXPECT().
				UpdateId(suite.unitOfWorkCtx, "channel_id", "new_channel_id").
				Return(assert.AnError).
				Times(1)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingChannelIdChangedBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Handle(context.Background(), &requests.ChannelIdChangedRequest{
				Event: requests.ChannelIdChangedEvent{
					OldChannelId: "channel_id",
					NewChannelId: "new_channel_id",
				},
			})

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to update the channel id")
		})
	})

	t.Run("Given an error occurs while updating the channel id of the conversations", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingChannelIdChangedTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackChannelRepository.EXPECT().
				UpdateId(suite.unitOfWorkCtx, "channel_id", "new_channel_id").
				Return(nil).
				Times(1)
			suite.mockSlackConversationRepository.EXPECT().
				UpdateChannelId(suite.unitOfWorkCtx, "channel_id", "new_channel_id").
				Return(assert.AnError).
				Times(1)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingChannelIdChangedBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Handle(context.Background(), &requests.ChannelIdChangedRequest{
				Event: requests.ChannelIdChangedEvent{
					OldChannelId: "channel_id",
					NewChannelId: "new_channel_id",
				},
			})

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to update the channel id of the conversations")
		})
	})

	t.Run("Given an error occurs while updating the channel id of the messages", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingChannelIdChangedTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackChannelRepository.EXPECT().
				UpdateId(suite.unitOfWorkCtx, "channel_id", "new_channel_id").
				Return(nil).
				Times(1)
			suite.mockSlackConversationRepository.EXPECT().
				UpdateChannelId(suite.unitOfWorkCtx, "channel_id", "new_channel_id").
				Return(nil).
				Times(1)
			suite.mockSlackMessageRepository.EXPECT().
				UpdateChannelId(suite.unitOfWorkCtx, "channel_id", "new_channel_id").
				Return(assert.AnError).
				Times(1)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingChannelIdChangedBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Handle(context.Background(), &requests.ChannelIdChangedRequest{
				Event: requests.ChannelIdChangedEvent{
					OldChannelId: "channel_id",
					NewChannelId: "new_channel_id",
				},
			})

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to update the channel id of the messages")
		})
	})

	t.Run("Given the unit of work fails to commit", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingChannelIdChangedTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackChannelRepository.EXPECT().
				UpdateId(suite.unitOfWorkCtx, "channel_id", "new_channel_id").
				Return(nil).
				Times(1)
			suite.mockSlackConversationRepository.EXPECT().
				UpdateChannelId(suite.unitOfWorkCtx, "channel_id", "new_channel_id").
				Return(nil).
				Times(1)
			suite.mockSlackMessageRepository.EXPECT().
				UpdateChannelId(suite.unitOfWorkCtx, "channel_id", "new_channel_id").
				Return(nil).
				Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(assert.AnError).Times(1)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingChannelIdChangedBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Handle(context.Background(), &requests.ChannelIdChangedRequest{
				Event: requests.ChannelIdChangedEvent{
					OldChannelId: "channel_id",
					NewChannelId: "new_channel_id",
				},
			})

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to commit the unit of work")
		})
	})

	t.Run("Given no errors occur", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingChannelIdChangedTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackChannelRepository.EXPECT().
				UpdateId(suite.unitOfWorkCtx, "channel_id", "new_channel_id").
				Return(nil).
				Times(1)
			suite.mockSlackConversationRepository.EXPECT().
				UpdateChannelId(suite.unitOfWorkCtx, "channel_id", "new_channel_id").
				Return(nil).
				Times(1)
			suite.mockSlackMessageRepository.EXPECT().
				UpdateChannelId(suite.unitOfWorkCtx, "channel_id", "new_channel_id").
				Return(nil).
				Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
		}

		t.Run("Should move the channel with its conversations and messages", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingChannelIdChangedBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Handle(context.Background(), &requests.ChannelIdChangedRequest{
				Event: requests.ChannelIdChangedEvent{
					OldChannelId: "channel_id",
					NewChannelId: "new_channel_id",
				},
			})

			assert.NoError(t, err)
		})
	})
}
