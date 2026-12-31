package services_test

import (
	"context"

	"errors"
	"net/http"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/services"
	clients_mocks "github.com/6022-labs/agentic-orchestrator/tests/gateway_http_runtime_mocks/clients_mocks"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingAgentTestingSuite struct {
	sut *services.AgentDirectory

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenGettingAgentBeforeEach(t *testing.T) *WhenGettingAgentTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenGettingAgentTestingSuite{
		sut:        services.NewAgentDirectory(mockClient),
		mockClient: mockClient,
	}
}

func TestWhenGettingAgent(t *testing.T) {
	t.Parallel()

	t.Run("Given the agent exists", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentTestingSuite) uuid.UUID {
			agentId := uuid.New()

			suite.mockClient.EXPECT().
				GetAgentAgentCollectionAddressAgentCollectionTokenIdWithResponse(gomock.Any(), "0xabc", 7).
				Return(&clients.GetAgentAgentCollectionAddressAgentCollectionTokenIdResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusOK},
					JSON200: &clients.ResponsesAgentResponse{
						Id:   lo.ToPtr(agentId.String()),
						Name: lo.ToPtr("Ada"),
					},
				}, nil).
				Times(1)

			return agentId
		}

		t.Run("Should return the mapped agent", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentBeforeEach(t)
			agentId := initSuite(suite)

			result, err := suite.sut.GetAgent(context.Background(), "0xabc", 7)

			assert.NoError(t, err)
			if assert.NotNil(t, result) {
				assert.Equal(t, agentId, result.ID)
				assert.Equal(t, "Ada", result.Name)
			}
		})
	})

	t.Run("Given the agent does not exist", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentTestingSuite) {
			suite.mockClient.EXPECT().
				GetAgentAgentCollectionAddressAgentCollectionTokenIdWithResponse(gomock.Any(), "0xabc", 7).
				Return(&clients.GetAgentAgentCollectionAddressAgentCollectionTokenIdResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusNotFound},
				}, nil).
				Times(1)
		}

		t.Run("Should return nil without error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetAgent(context.Background(), "0xabc", 7)

			assert.NoError(t, err)
			assert.Nil(t, result)
		})
	})

	t.Run("Given the registry returns an unexpected status", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentTestingSuite) {
			suite.mockClient.EXPECT().
				GetAgentAgentCollectionAddressAgentCollectionTokenIdWithResponse(gomock.Any(), "0xabc", 7).
				Return(&clients.GetAgentAgentCollectionAddressAgentCollectionTokenIdResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusInternalServerError},
					Body:         []byte("boom"),
				}, nil).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetAgent(context.Background(), "0xabc", 7)

			assert.ErrorContains(t, err, "unexpected status code: 500, response: boom")
			assert.Nil(t, result)
		})
	})

	t.Run("Given the transport fails", func(t *testing.T) {
		t.Parallel()

		transportErr := errors.New("registry down")

		initSuite := func(suite *WhenGettingAgentTestingSuite) {
			suite.mockClient.EXPECT().
				GetAgentAgentCollectionAddressAgentCollectionTokenIdWithResponse(gomock.Any(), "0xabc", 7).
				Return(nil, transportErr).
				Times(1)
		}

		t.Run("Should return the transport error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetAgent(context.Background(), "0xabc", 7)

			assert.ErrorIs(t, err, transportErr)
			assert.Nil(t, result)
		})
	})
}
