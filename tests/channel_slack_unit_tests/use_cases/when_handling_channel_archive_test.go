package use_cases_test

import (
	"context"

	"errors"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	traces_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/traces/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	channel_metrics_mocks "github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/metrics_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/repositories_mocks"
	broker_requester_mocks "github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/services_mocks/interfaces_mocks"
	channel_traces_mocks "github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/traces_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenHandlingChannelArchiveTestingSuite struct {
	sut *use_cases.HandleChannelArchive

	mockSlackConversationRepository *repositories_mocks.MockSlackConversationRepositoryInterface
	mockBrokerRequester             *broker_requester_mocks.MockConversationBrokerInterface
}

func WhenHandlingChannelArchiveBeforeEach(t *testing.T) *WhenHandlingChannelArchiveTestingSuite {
	mockController := gomock.NewController(t)

	mockChannelMetrics := channel_metrics_mocks.NewMockChannelMetricsInterface(mockController)
	mockChannelMetrics.EXPECT().
		RecordEvent(gomock.Any(), "channel.archived", gomock.Any(), gomock.Any()).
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

	mockSlackConversationRepository := repositories_mocks.NewMockSlackConversationRepositoryInterface(mockController)
	mockBrokerRequester := broker_requester_mocks.NewMockConversationBrokerInterface(mockController)

	sut := use_cases.NewHandleChannelArchive(
		mockChannelMetrics,
		mockChannelTracer,
		zap.NewNop(),
		mockSlackConversationRepository,
		mockBrokerRequester,
	)

	return &WhenHandlingChannelArchiveTestingSuite{
		sut:                             sut,
		mockSlackConversationRepository: mockSlackConversationRepository,
		mockBrokerRequester:             mockBrokerRequester,
	}
}

func TestWhenHandlingChannelArchive(t *testing.T) {
	t.Parallel()

	t.Run("Given the channel has multiple linked broker conversations", func(t *testing.T) {
		t.Parallel()

		convId1 := uuid.New()
		convId2 := uuid.New()

		initSuite := func(suite *WhenHandlingChannelArchiveTestingSuite, channelId string) {
			suite.mockSlackConversationRepository.EXPECT().
				ListByChannelId(gomock.Any(), channelId).
				Return([]*models.SlackConversation{
					{SlackChannelId: channelId, SlackThreadTs: "1.0", BrokerConversationID: convId1},
					{SlackChannelId: channelId, SlackThreadTs: "2.0", BrokerConversationID: convId2},
				}, nil)
			suite.mockBrokerRequester.EXPECT().ForceConcludeConversation(gomock.Any(), convId1).Return(nil)
			suite.mockBrokerRequester.EXPECT().ForceConcludeConversation(gomock.Any(), convId2).Return(nil)
		}

		t.Run("Should force-conclude every broker conversation", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingChannelArchiveBeforeEach(t)
			req := &requests.ChannelArchiveRequest{}
			req.Event.Channel = "C123"

			initSuite(suite, req.Event.Channel)

			err := suite.sut.Handle(context.Background(), req)
			assert.NoError(t, err)
		})
	})

	t.Run("Given the lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingChannelArchiveTestingSuite, channelId string) {
			suite.mockSlackConversationRepository.EXPECT().
				ListByChannelId(gomock.Any(), channelId).
				Return(nil, errors.New("boom"))
		}

		t.Run("Should propagate the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingChannelArchiveBeforeEach(t)
			req := &requests.ChannelArchiveRequest{}
			req.Event.Channel = "C123"

			initSuite(suite, req.Event.Channel)

			err := suite.sut.Handle(context.Background(), req)
			assert.ErrorContains(t, err, "boom")
		})
	})
}
