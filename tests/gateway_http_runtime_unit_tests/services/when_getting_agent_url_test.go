package services_test

import (
	"context"

	"errors"
	"net/http"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/services"
	clients_mocks "github.com/6022-labs/agentic-orchestrator/tests/gateway_http_runtime_mocks/clients_mocks"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingAgentUrlTestingSuite struct {
	sut *services.ConversationBroker

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenGettingAgentUrlBeforeEach(t *testing.T) *WhenGettingAgentUrlTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenGettingAgentUrlTestingSuite{
		sut:        services.NewConversationBroker(mockClient),
		mockClient: mockClient,
	}
}

func TestWhenGettingAgentUrl(t *testing.T) {
	t.Parallel()

	t.Run("Given the broker returns the url", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentUrlTestingSuite) {
			suite.mockClient.EXPECT().
				GetRemoteAgentsEnsDomainUrlWithResponse(gomock.Any(), "ada.experts.80002.6022.eth").
				Return(&clients.GetRemoteAgentsEnsDomainUrlResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusOK},
					JSON200: &clients.ResponsesAgentUrlResponse{
						Url: lo.ToPtr("https://ada.example"),
					},
				}, nil).
				Times(1)
		}

		t.Run("Should return the mapped url", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentUrlBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetAgentUrl(context.Background(), "ada.experts.80002.6022.eth")

			assert.NoError(t, err)
			if assert.NotNil(t, result) {
				assert.Equal(t, "https://ada.example", result.Url)
			}
		})
	})

	t.Run("Given the broker returns an unexpected status", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentUrlTestingSuite) {
			suite.mockClient.EXPECT().
				GetRemoteAgentsEnsDomainUrlWithResponse(gomock.Any(), "ada.experts.80002.6022.eth").
				Return(&clients.GetRemoteAgentsEnsDomainUrlResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusBadGateway},
					Body:         []byte("boom"),
				}, nil).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentUrlBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetAgentUrl(context.Background(), "ada.experts.80002.6022.eth")

			assert.ErrorContains(t, err, "unexpected status code: 502, response: boom")
			assert.Nil(t, result)
		})
	})

	t.Run("Given the transport fails", func(t *testing.T) {
		t.Parallel()

		transportErr := errors.New("broker down")

		initSuite := func(suite *WhenGettingAgentUrlTestingSuite) {
			suite.mockClient.EXPECT().
				GetRemoteAgentsEnsDomainUrlWithResponse(gomock.Any(), "ada.experts.80002.6022.eth").
				Return(nil, transportErr).
				Times(1)
		}

		t.Run("Should return the transport error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentUrlBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetAgentUrl(context.Background(), "ada.experts.80002.6022.eth")

			assert.ErrorIs(t, err, transportErr)
			assert.Nil(t, result)
		})
	})
}
