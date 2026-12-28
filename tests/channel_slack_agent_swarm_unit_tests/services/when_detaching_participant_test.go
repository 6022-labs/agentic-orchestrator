package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_swarm/services"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/use_cases_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenDetachingParticipantTestingSuite struct {
	sut *services.ConversationBroker

	mockDetachParticipant *use_cases_mocks.MockDetachParticipantInterface
}

func WhenDetachingParticipantBeforeEach(t *testing.T) *WhenDetachingParticipantTestingSuite {
	mockController := gomock.NewController(t)

	mockDetachParticipant := use_cases_mocks.NewMockDetachParticipantInterface(mockController)

	sut := services.NewConversationBroker(services.ConversationBrokerParams{
		DetachParticipant: mockDetachParticipant,
	})

	return &WhenDetachingParticipantTestingSuite{
		sut: sut,

		mockDetachParticipant: mockDetachParticipant,
	}
}

func TestWhenDetachingParticipant(t *testing.T) {
	t.Parallel()

	t.Run("Given the use case fails", func(t *testing.T) {
		t.Parallel()

		conversationId := uuid.New()
		participantId := uuid.New()

		initSuite := func(suite *WhenDetachingParticipantTestingSuite) {
			suite.mockDetachParticipant.EXPECT().
				Detach(gomock.Any(), &requests.ConversationParticipantRequest{
					ConversationID: conversationId,
					ParticipantID:  participantId,
				}).
				Return(errors.New("boom")).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenDetachingParticipantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.DetachParticipant(context.Background(), conversationId, participantId)

			assert.EqualError(t, err, "conversation broker failed: boom")
		})
	})

	t.Run("Given the use case rejects the request with a validation error", func(t *testing.T) {
		t.Parallel()

		conversationId := uuid.New()
		participantId := uuid.New()

		initSuite := func(suite *WhenDetachingParticipantTestingSuite) {
			suite.mockDetachParticipant.EXPECT().
				Detach(gomock.Any(), &requests.ConversationParticipantRequest{
					ConversationID: conversationId,
					ParticipantID:  participantId,
				}).
				Return(cb_errors.NewValidationError("field", "invalid")).
				Times(1)
		}

		t.Run("Should not expose the validation error type", func(t *testing.T) {
			t.Parallel()

			suite := WhenDetachingParticipantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.DetachParticipant(context.Background(), conversationId, participantId)

			var validationError *cb_errors.ValidationError
			assert.ErrorContains(t, err, "conversation broker failed")
			assert.False(t, errors.As(err, &validationError))
		})
	})

	t.Run("Given the use case succeeds", func(t *testing.T) {
		t.Parallel()

		conversationId := uuid.New()
		participantId := uuid.New()
		initSuite := func(suite *WhenDetachingParticipantTestingSuite) {
			suite.mockDetachParticipant.EXPECT().
				Detach(gomock.Any(), &requests.ConversationParticipantRequest{
					ConversationID: conversationId,
					ParticipantID:  participantId,
				}).
				Return(nil).
				Times(1)
		}

		t.Run("Should succeed", func(t *testing.T) {
			t.Parallel()

			suite := WhenDetachingParticipantBeforeEach(t)
			initSuite(suite)

			err := suite.sut.DetachParticipant(context.Background(), conversationId, participantId)

			assert.NoError(t, err)
		})
	})
}
