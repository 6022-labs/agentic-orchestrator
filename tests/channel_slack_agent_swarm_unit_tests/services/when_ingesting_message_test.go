package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/responses"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_swarm/services"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/use_cases_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenIngestingMessageTestingSuite struct {
	sut *services.ConversationBroker

	mockIngestMessage *use_cases_mocks.MockIngestMessageInterface
}

func WhenIngestingMessageBeforeEach(t *testing.T) *WhenIngestingMessageTestingSuite {
	mockController := gomock.NewController(t)

	mockIngestMessage := use_cases_mocks.NewMockIngestMessageInterface(mockController)

	sut := services.NewConversationBroker(services.ConversationBrokerParams{
		IngestMessage: mockIngestMessage,
	})

	return &WhenIngestingMessageTestingSuite{
		sut: sut,

		mockIngestMessage: mockIngestMessage,
	}
}

func TestWhenIngestingMessage(t *testing.T) {
	t.Parallel()

	t.Run("Given the use case fails", func(t *testing.T) {
		t.Parallel()

		conversationId := uuid.New()
		participantId := uuid.New()

		initSuite := func(suite *WhenIngestingMessageTestingSuite) {
			suite.mockIngestMessage.EXPECT().
				Ingest(gomock.Any(), &requests.IngestMessageRequest{
					ConversationID: conversationId,
					ParticipantID:  participantId,
					Content:        "hello",
				}).
				Return(nil, errors.New("boom")).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			initSuite(suite)

			got, err := suite.sut.IngestMessage(context.Background(), conversationId, participantId, "hello")

			assert.EqualError(t, err, "conversation broker failed: boom")
			assert.Equal(t, uuid.Nil, got)
		})
	})

	t.Run("Given the use case rejects the request with a validation error", func(t *testing.T) {
		t.Parallel()

		conversationId := uuid.New()
		participantId := uuid.New()

		initSuite := func(suite *WhenIngestingMessageTestingSuite) {
			suite.mockIngestMessage.EXPECT().
				Ingest(gomock.Any(), &requests.IngestMessageRequest{
					ConversationID: conversationId,
					ParticipantID:  participantId,
					Content:        "hello",
				}).
				Return(nil, cb_errors.NewValidationError("field", "invalid")).
				Times(1)
		}

		t.Run("Should not expose the validation error type", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.IngestMessage(context.Background(), conversationId, participantId, "hello")

			var validationError *cb_errors.ValidationError
			assert.ErrorContains(t, err, "conversation broker failed")
			assert.False(t, errors.As(err, &validationError))
		})
	})

	t.Run("Given the use case succeeds", func(t *testing.T) {
		t.Parallel()

		conversationId := uuid.New()
		participantId := uuid.New()
		messageId := uuid.New()

		initSuite := func(suite *WhenIngestingMessageTestingSuite) {
			suite.mockIngestMessage.EXPECT().
				Ingest(gomock.Any(), &requests.IngestMessageRequest{
					ConversationID: conversationId,
					ParticipantID:  participantId,
					Content:        "hello",
				}).
				Return(&responses.ConversationMessageResponse{ID: messageId}, nil).
				Times(1)
		}

		t.Run("Should return the message id", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			initSuite(suite)

			got, err := suite.sut.IngestMessage(context.Background(), conversationId, participantId, "hello")

			assert.NoError(t, err)
			assert.Equal(t, messageId, got)
		})
	})
}
