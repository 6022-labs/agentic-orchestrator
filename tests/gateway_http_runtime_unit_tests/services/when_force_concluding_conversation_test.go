package services_test

import (
	"context"

	stderrors "errors"
	"net/http"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/services"
	clients_mocks "github.com/6022-labs/agentic-orchestrator/tests/gateway_http_runtime_mocks/clients_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenForceConcludingConversationTestingSuite struct {
	sut *services.ConversationBroker

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenForceConcludingConversationBeforeEach(t *testing.T) *WhenForceConcludingConversationTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenForceConcludingConversationTestingSuite{
		sut:        services.NewConversationBroker(mockClient),
		mockClient: mockClient,
	}
}

func TestWhenForceConcludingConversation(t *testing.T) {
	t.Parallel()

	t.Run("Given the broker concludes the conversation", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenForceConcludingConversationTestingSuite, conversationId uuid.UUID) {
			suite.mockClient.EXPECT().
				PostConversationsIdForceConcludeWithResponse(gomock.Any(), conversationId.String()).
				Return(&clients.PostConversationsIdForceConcludeResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusNoContent},
				}, nil).
				Times(1)
		}

		t.Run("Should return no error", func(t *testing.T) {
			t.Parallel()

			suite := WhenForceConcludingConversationBeforeEach(t)
			conversationId := uuid.New()
			initSuite(suite, conversationId)

			err := suite.sut.ForceConcludeConversation(context.Background(), conversationId)

			assert.NoError(t, err)
		})
	})

	t.Run("Given the conversation does not exist", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenForceConcludingConversationTestingSuite, conversationId uuid.UUID) {
			suite.mockClient.EXPECT().
				PostConversationsIdForceConcludeWithResponse(gomock.Any(), conversationId.String()).
				Return(&clients.PostConversationsIdForceConcludeResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusNotFound},
				}, nil).
				Times(1)
		}

		t.Run("Should return a NotFoundError", func(t *testing.T) {
			t.Parallel()

			suite := WhenForceConcludingConversationBeforeEach(t)
			conversationId := uuid.New()
			initSuite(suite, conversationId)

			err := suite.sut.ForceConcludeConversation(context.Background(), conversationId)

			var target *errors.NotFoundError
			assert.ErrorAs(t, err, &target)
		})
	})

	t.Run("Given the broker returns an unexpected status", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenForceConcludingConversationTestingSuite, conversationId uuid.UUID) {
			suite.mockClient.EXPECT().
				PostConversationsIdForceConcludeWithResponse(gomock.Any(), conversationId.String()).
				Return(&clients.PostConversationsIdForceConcludeResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusInternalServerError},
					Body:         []byte("boom"),
				}, nil).
				Times(1)
		}

		t.Run("Should return a conversation_broker_unavailable error", func(t *testing.T) {
			t.Parallel()

			suite := WhenForceConcludingConversationBeforeEach(t)
			conversationId := uuid.New()
			initSuite(suite, conversationId)

			err := suite.sut.ForceConcludeConversation(context.Background(), conversationId)

			var unavailableErr *errors.UnavailableError
			if assert.ErrorAs(t, err, &unavailableErr) {
				assert.Equal(t, "conversation_broker_unavailable", unavailableErr.Code)
			}
		})
	})

	t.Run("Given the transport fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenForceConcludingConversationTestingSuite, conversationId uuid.UUID) {
			suite.mockClient.EXPECT().
				PostConversationsIdForceConcludeWithResponse(gomock.Any(), conversationId.String()).
				Return(nil, stderrors.New("broker down")).
				Times(1)
		}

		t.Run("Should return a conversation_broker_unavailable error", func(t *testing.T) {
			t.Parallel()

			suite := WhenForceConcludingConversationBeforeEach(t)
			conversationId := uuid.New()
			initSuite(suite, conversationId)

			err := suite.sut.ForceConcludeConversation(context.Background(), conversationId)

			var unavailableErr *errors.UnavailableError
			if assert.ErrorAs(t, err, &unavailableErr) {
				assert.Equal(t, "conversation_broker_unavailable", unavailableErr.Code)
			}
		})
	})
}
