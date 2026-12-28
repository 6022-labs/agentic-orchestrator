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

type WhenRegisteringUserTestingSuite struct {
	sut *services.ConversationBroker

	mockRegisterUser *use_cases_mocks.MockRegisterUserInterface
}

func WhenRegisteringUserBeforeEach(t *testing.T) *WhenRegisteringUserTestingSuite {
	mockController := gomock.NewController(t)

	mockRegisterUser := use_cases_mocks.NewMockRegisterUserInterface(mockController)

	sut := services.NewConversationBroker(services.ConversationBrokerParams{
		RegisterUser: mockRegisterUser,
	})

	return &WhenRegisteringUserTestingSuite{
		sut: sut,

		mockRegisterUser: mockRegisterUser,
	}
}

func TestWhenRegisteringUser(t *testing.T) {
	t.Parallel()

	t.Run("Given the use case fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRegisteringUserTestingSuite) {
			suite.mockRegisterUser.EXPECT().
				Register(gomock.Any(), &requests.RegisterUserRequest{DisplayName: "Pierre"}).
				Return(nil, errors.New("boom")).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringUserBeforeEach(t)
			initSuite(suite)

			got, err := suite.sut.RegisterUser(context.Background(), "Pierre")

			assert.EqualError(t, err, "conversation broker failed: boom")
			assert.Equal(t, uuid.Nil, got)
		})
	})

	t.Run("Given the use case rejects the request with a validation error", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRegisteringUserTestingSuite) {
			suite.mockRegisterUser.EXPECT().
				Register(gomock.Any(), &requests.RegisterUserRequest{DisplayName: "Pierre"}).
				Return(nil, cb_errors.NewValidationError("field", "invalid")).
				Times(1)
		}

		t.Run("Should not expose the validation error type", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringUserBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.RegisterUser(context.Background(), "Pierre")

			var validationError *cb_errors.ValidationError
			assert.ErrorContains(t, err, "conversation broker failed")
			assert.False(t, errors.As(err, &validationError))
		})
	})

	t.Run("Given the use case succeeds", func(t *testing.T) {
		t.Parallel()

		participantId := uuid.New()

		initSuite := func(suite *WhenRegisteringUserTestingSuite) {
			suite.mockRegisterUser.EXPECT().
				Register(gomock.Any(), &requests.RegisterUserRequest{DisplayName: "Pierre"}).
				Return(&responses.ParticipantResponse{ID: participantId}, nil).
				Times(1)
		}

		t.Run("Should return the participant id", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringUserBeforeEach(t)
			initSuite(suite)

			got, err := suite.sut.RegisterUser(context.Background(), "Pierre")

			assert.NoError(t, err)
			assert.Equal(t, participantId, got)
		})
	})
}
