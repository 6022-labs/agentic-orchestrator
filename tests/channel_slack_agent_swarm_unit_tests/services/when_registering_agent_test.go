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

type WhenRegisteringAgentTestingSuite struct {
	sut *services.ConversationBroker

	mockRegisterAgent *use_cases_mocks.MockRegisterAgentInterface
}

func WhenRegisteringAgentBeforeEach(t *testing.T) *WhenRegisteringAgentTestingSuite {
	mockController := gomock.NewController(t)

	mockRegisterAgent := use_cases_mocks.NewMockRegisterAgentInterface(mockController)

	sut := services.NewConversationBroker(services.ConversationBrokerParams{
		RegisterAgent: mockRegisterAgent,
	})

	return &WhenRegisteringAgentTestingSuite{
		sut: sut,

		mockRegisterAgent: mockRegisterAgent,
	}
}

func TestWhenRegisteringAgent(t *testing.T) {
	t.Parallel()

	t.Run("Given the use case fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRegisteringAgentTestingSuite) {
			suite.mockRegisterAgent.EXPECT().
				Register(gomock.Any(), &requests.RegisterAgentRequest{CollectionAddress: "0xabc", CollectionTokenId: 7}).
				Return(nil, errors.New("boom")).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringAgentBeforeEach(t)
			initSuite(suite)

			got, err := suite.sut.RegisterAgent(context.Background(), "0xabc", 7)

			assert.EqualError(t, err, "conversation broker failed: boom")
			assert.Equal(t, uuid.Nil, got)
		})
	})

	t.Run("Given the use case rejects the request with a validation error", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRegisteringAgentTestingSuite) {
			suite.mockRegisterAgent.EXPECT().
				Register(gomock.Any(), &requests.RegisterAgentRequest{CollectionAddress: "0xabc", CollectionTokenId: 7}).
				Return(nil, cb_errors.NewValidationError("field", "invalid")).
				Times(1)
		}

		t.Run("Should not expose the validation error type", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringAgentBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.RegisterAgent(context.Background(), "0xabc", 7)

			var validationError *cb_errors.ValidationError
			assert.ErrorContains(t, err, "conversation broker failed")
			assert.False(t, errors.As(err, &validationError))
		})
	})

	t.Run("Given the use case succeeds", func(t *testing.T) {
		t.Parallel()

		participantId := uuid.New()

		initSuite := func(suite *WhenRegisteringAgentTestingSuite) {
			suite.mockRegisterAgent.EXPECT().
				Register(gomock.Any(), &requests.RegisterAgentRequest{CollectionAddress: "0xabc", CollectionTokenId: 7}).
				Return(&responses.ParticipantResponse{ID: participantId}, nil).
				Times(1)
		}

		t.Run("Should return the participant id", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringAgentBeforeEach(t)
			initSuite(suite)

			got, err := suite.sut.RegisterAgent(context.Background(), "0xabc", 7)

			assert.NoError(t, err)
			assert.Equal(t, participantId, got)
		})
	})
}
