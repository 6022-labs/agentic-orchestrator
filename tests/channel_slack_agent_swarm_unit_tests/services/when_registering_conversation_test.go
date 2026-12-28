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

type WhenRegisteringConversationTestingSuite struct {
	sut *services.ConversationBroker

	mockRegisterConversation *use_cases_mocks.MockRegisterConversationInterface
}

func WhenRegisteringConversationBeforeEach(t *testing.T) *WhenRegisteringConversationTestingSuite {
	mockController := gomock.NewController(t)

	mockRegisterConversation := use_cases_mocks.NewMockRegisterConversationInterface(mockController)

	sut := services.NewConversationBroker(
		services.ConversationBrokerParams{
			RegisterConversation: mockRegisterConversation,
		},
	)

	return &WhenRegisteringConversationTestingSuite{
		sut: sut,

		mockRegisterConversation: mockRegisterConversation,
	}
}

func TestWhenRegisteringConversation(t *testing.T) {
	t.Parallel()

	t.Run("Given the use case fails", func(t *testing.T) {
		t.Parallel()

		bridgeId := uuid.New()
		description := "Test channel"
		participantIds := []uuid.UUID{uuid.New(), uuid.New()}

		initSuite := func(suite *WhenRegisteringConversationTestingSuite) {
			suite.mockRegisterConversation.EXPECT().
				Register(gomock.Any(), &requests.RegisterConversationRequest{
					BridgeID:       bridgeId,
					Description:    &description,
					ParticipantIDs: participantIds,
				}).
				Return(nil, errors.New("boom")).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringConversationBeforeEach(t)
			initSuite(suite)

			got, err := suite.sut.RegisterConversation(context.Background(), bridgeId, &description, participantIds)

			assert.EqualError(t, err, "conversation broker failed: boom")
			assert.Equal(t, uuid.Nil, got)
		})
	})

	t.Run("Given the use case rejects the request with a validation error", func(t *testing.T) {
		t.Parallel()

		bridgeId := uuid.New()
		description := "Test channel"
		participantIds := []uuid.UUID{uuid.New(), uuid.New()}

		initSuite := func(suite *WhenRegisteringConversationTestingSuite) {
			suite.mockRegisterConversation.EXPECT().
				Register(gomock.Any(), &requests.RegisterConversationRequest{
					BridgeID:       bridgeId,
					Description:    &description,
					ParticipantIDs: participantIds,
				}).
				Return(nil, cb_errors.NewValidationError("field", "invalid")).
				Times(1)
		}

		t.Run("Should not expose the validation error type", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringConversationBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.RegisterConversation(context.Background(), bridgeId, &description, participantIds)

			var validationError *cb_errors.ValidationError
			assert.ErrorContains(t, err, "conversation broker failed")
			assert.False(t, errors.As(err, &validationError))
		})
	})

	t.Run("Given the use case succeeds", func(t *testing.T) {
		t.Parallel()

		bridgeId := uuid.New()
		description := "Test channel"
		participantIds := []uuid.UUID{uuid.New(), uuid.New()}
		conversationId := uuid.New()

		initSuite := func(suite *WhenRegisteringConversationTestingSuite) {
			suite.mockRegisterConversation.EXPECT().
				Register(gomock.Any(), &requests.RegisterConversationRequest{
					BridgeID:       bridgeId,
					Description:    &description,
					ParticipantIDs: participantIds,
				}).
				Return(&responses.ConversationResponse{ID: conversationId}, nil).
				Times(1)
		}

		t.Run("Should return the conversation id", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringConversationBeforeEach(t)
			initSuite(suite)

			got, err := suite.sut.RegisterConversation(context.Background(), bridgeId, &description, participantIds)

			assert.NoError(t, err)
			assert.Equal(t, conversationId, got)
		})
	})
}
