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

type WhenListingAgentCollectionsTestingSuite struct {
	sut *services.AgentDirectory

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenListingAgentCollectionsBeforeEach(t *testing.T) *WhenListingAgentCollectionsTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenListingAgentCollectionsTestingSuite{
		sut:        services.NewAgentDirectory(mockClient),
		mockClient: mockClient,
	}
}

func TestWhenListingAgentCollections(t *testing.T) {
	t.Parallel()

	t.Run("Given the registry returns collections", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingAgentCollectionsTestingSuite) {
			suite.mockClient.EXPECT().
				GetAgentCollectionsWithResponse(gomock.Any()).
				Return(&clients.GetAgentCollectionsResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusOK},
					JSON200: &[]clients.ResponsesAgentCollectionResponse{{
						Address: lo.ToPtr("0xabc"),
						Name:    lo.ToPtr("Experts"),
						Symbol:  lo.ToPtr("EXP"),
					}},
				}, nil).
				Times(1)
		}

		t.Run("Should return the mapped collections", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAgentCollectionsBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.ListAgentCollections(context.Background())

			assert.NoError(t, err)
			if assert.Len(t, result, 1) {
				assert.Equal(t, "0xabc", result[0].Address)
				assert.Equal(t, "Experts", result[0].Name)
				assert.Equal(t, "EXP", result[0].Symbol)
			}
		})
	})

	t.Run("Given the registry returns an unexpected status", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingAgentCollectionsTestingSuite) {
			suite.mockClient.EXPECT().
				GetAgentCollectionsWithResponse(gomock.Any()).
				Return(&clients.GetAgentCollectionsResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusInternalServerError},
					Body:         []byte("boom"),
				}, nil).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAgentCollectionsBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.ListAgentCollections(context.Background())

			assert.ErrorContains(t, err, "unexpected status code: 500, response: boom")
			assert.Nil(t, result)
		})
	})

	t.Run("Given the transport fails", func(t *testing.T) {
		t.Parallel()

		transportErr := errors.New("registry down")

		initSuite := func(suite *WhenListingAgentCollectionsTestingSuite) {
			suite.mockClient.EXPECT().
				GetAgentCollectionsWithResponse(gomock.Any()).
				Return(nil, transportErr).
				Times(1)
		}

		t.Run("Should return the transport error", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAgentCollectionsBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.ListAgentCollections(context.Background())

			assert.ErrorIs(t, err, transportErr)
			assert.Nil(t, result)
		})
	})
}
