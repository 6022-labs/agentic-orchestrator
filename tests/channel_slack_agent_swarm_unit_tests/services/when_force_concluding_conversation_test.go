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

type WhenForceConcludingConversationTestingSuite struct {
	sut *services.ConversationBroker

	mockForceConclude *use_cases_mocks.MockForceConcludeInterface
}

func WhenForceConcludingConversationBeforeEach(t *testing.T) *WhenForceConcludingConversationTestingSuite {
	mockController := gomock.NewController(t)

	mockForceConclude := use_cases_mocks.NewMockForceConcludeInterface(mockController)

	sut := services.NewConversationBroker(services.ConversationBrokerParams{
		ForceConclude: mockForceConclude,
	})

	return &WhenForceConcludingConversationTestingSuite{
		sut: sut,

		mockForceConclude: mockForceConclude,
	}
}

func TestWhenForceConcludingConversation(t *testing.T) {
	t.Parallel()

	t.Run("Given the use case fails", func(t *testing.T) {
		t.Parallel()

		conversationId := uuid.New()

		initSuite := func(suite *WhenForceConcludingConversationTestingSuite) {
			suite.mockForceConclude.EXPECT().
				Conclude(gomock.Any(), &requests.ConversationIdRequest{ConversationID: conversationId}).
				Return(errors.New("boom")).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenForceConcludingConversationBeforeEach(t)
			initSuite(suite)

			err := suite.sut.ForceConcludeConversation(context.Background(), conversationId)

			assert.EqualError(t, err, "conversation broker failed: boom")
		})
	})

	t.Run("Given the use case rejects the request with a validation error", func(t *testing.T) {
		t.Parallel()

		conversationId := uuid.New()

		initSuite := func(suite *WhenForceConcludingConversationTestingSuite) {
			suite.mockForceConclude.EXPECT().
				Conclude(gomock.Any(), &requests.ConversationIdRequest{ConversationID: conversationId}).
				Return(cb_errors.NewValidationError("field", "invalid")).
				Times(1)
		}

		t.Run("Should not expose the validation error type", func(t *testing.T) {
			t.Parallel()

			suite := WhenForceConcludingConversationBeforeEach(t)
			initSuite(suite)

			err := suite.sut.ForceConcludeConversation(context.Background(), conversationId)

			var validationError *cb_errors.ValidationError
			assert.ErrorContains(t, err, "conversation broker failed")
			assert.False(t, errors.As(err, &validationError))
		})
	})

	t.Run("Given the use case succeeds", func(t *testing.T) {
		t.Parallel()

		conversationId := uuid.New()
		initSuite := func(suite *WhenForceConcludingConversationTestingSuite) {
			suite.mockForceConclude.EXPECT().
				Conclude(gomock.Any(), &requests.ConversationIdRequest{ConversationID: conversationId}).
				Return(nil).
				Times(1)
		}

		t.Run("Should succeed", func(t *testing.T) {
			t.Parallel()

			suite := WhenForceConcludingConversationBeforeEach(t)
			initSuite(suite)

			err := suite.sut.ForceConcludeConversation(context.Background(), conversationId)

			assert.NoError(t, err)
		})
	})
}
