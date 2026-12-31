package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"

	common_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/services"
	clients_mocks "github.com/6022-labs/agentic-orchestrator/tests/gateway_http_runtime_mocks/clients_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenLinkingWalletOwnershipToSlackUserTestingSuite struct {
	sut *services.SlackWalletOwnershipLinker

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenLinkingWalletOwnershipToSlackUserBeforeEach(t *testing.T) *WhenLinkingWalletOwnershipToSlackUserTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenLinkingWalletOwnershipToSlackUserTestingSuite{
		sut:        services.NewSlackWalletOwnershipLinker(mockClient),
		mockClient: mockClient,
	}
}

func TestWhenLinkingWalletOwnershipToSlackUser(t *testing.T) {
	t.Parallel()

	t.Run("Given the linker", func(t *testing.T) {
		t.Parallel()

		t.Run("Should serve the slack platform", func(t *testing.T) {
			t.Parallel()

			suite := WhenLinkingWalletOwnershipToSlackUserBeforeEach(t)

			assert.Equal(t, enums.BridgePlatformSlack, suite.sut.Platform())
		})
	})

	t.Run("Given the transport fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenLinkingWalletOwnershipToSlackUserTestingSuite) {
			suite.mockClient.EXPECT().
				PostChannelsSlackWalletOwnershipWithBodyWithResponse(gomock.Any(), "application/json", gomock.Any()).
				Return(nil, errors.New("runtime down")).
				Times(1)
		}

		t.Run("Should return an unavailable error carrying the cause", func(t *testing.T) {
			t.Parallel()

			suite := WhenLinkingWalletOwnershipToSlackUserBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Link(context.Background(), "challenge-1", "0xwallet")

			var unavailableError *common_errors.UnavailableError
			assert.ErrorAs(t, err, &unavailableError)
			assert.Equal(t, "runtime_unavailable", unavailableError.Code)
			assert.EqualError(t, unavailableError.Cause, "runtime down")
		})
	})

	t.Run("Given the runtime has the slack channel disabled", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenLinkingWalletOwnershipToSlackUserTestingSuite) {
			suite.mockClient.EXPECT().
				PostChannelsSlackWalletOwnershipWithBodyWithResponse(gomock.Any(), "application/json", gomock.Any()).
				Return(&clients.PostChannelsSlackWalletOwnershipResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusNotFound},
				}, nil).
				Times(1)
		}

		t.Run("Should return a channel disabled not found error", func(t *testing.T) {
			t.Parallel()

			suite := WhenLinkingWalletOwnershipToSlackUserBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Link(context.Background(), "challenge-1", "0xwallet")

			var notFoundError *common_errors.NotFoundError
			assert.ErrorAs(t, err, &notFoundError)
			assert.Equal(t, "channel_disabled", notFoundError.Code)
		})
	})

	t.Run("Given the runtime rejects the request", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenLinkingWalletOwnershipToSlackUserTestingSuite) {
			suite.mockClient.EXPECT().
				PostChannelsSlackWalletOwnershipWithBodyWithResponse(gomock.Any(), "application/json", gomock.Any()).
				Return(&clients.PostChannelsSlackWalletOwnershipResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusBadRequest},
					Body:         []byte(`{"field":"challenge","message":"not found or expired"}`),
				}, nil).
				Times(1)
		}

		t.Run("Should return a validation error on the rejected field", func(t *testing.T) {
			t.Parallel()

			suite := WhenLinkingWalletOwnershipToSlackUserBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Link(context.Background(), "challenge-1", "0xwallet")

			var validationError *common_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "challenge", validationError.Field)
			assert.Equal(t, "not found or expired", validationError.Message)
		})
	})

	t.Run("Given the runtime returns an unexpected status", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenLinkingWalletOwnershipToSlackUserTestingSuite) {
			suite.mockClient.EXPECT().
				PostChannelsSlackWalletOwnershipWithBodyWithResponse(gomock.Any(), "application/json", gomock.Any()).
				Return(&clients.PostChannelsSlackWalletOwnershipResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusInternalServerError},
					Body:         []byte("invalid"),
				}, nil).
				Times(1)
		}

		t.Run("Should return an unavailable error carrying the status and the response", func(t *testing.T) {
			t.Parallel()

			suite := WhenLinkingWalletOwnershipToSlackUserBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Link(context.Background(), "challenge-1", "0xwallet")

			var unavailableError *common_errors.UnavailableError
			assert.ErrorAs(t, err, &unavailableError)
			assert.EqualError(t, unavailableError.Cause, "unexpected status code: 500, response: invalid")
		})
	})

	t.Run("Given the runtime accepts the request", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenLinkingWalletOwnershipToSlackUserTestingSuite) {
			suite.mockClient.EXPECT().
				PostChannelsSlackWalletOwnershipWithBodyWithResponse(gomock.Any(), "application/json", gomock.Any()).
				DoAndReturn(func(
					_ any, _ string, body io.Reader, _ ...clients.RequestEditorFn,
				) (*clients.PostChannelsSlackWalletOwnershipResponse, error) {
					var request clients.RequestsSetWalletOwnershipToSlackUserRequest
					assert.NoError(t, json.NewDecoder(body).Decode(&request))
					assert.Equal(t, "challenge-1", *request.Challenge)
					assert.Equal(t, "0xwallet", *request.WalletAddress)

					return &clients.PostChannelsSlackWalletOwnershipResponse{
						HTTPResponse: &http.Response{StatusCode: http.StatusNoContent},
					}, nil
				}).
				Times(1)
		}

		t.Run("Should succeed", func(t *testing.T) {
			t.Parallel()

			suite := WhenLinkingWalletOwnershipToSlackUserBeforeEach(t)
			initSuite(suite)

			assert.NoError(t, suite.sut.Link(context.Background(), "challenge-1", "0xwallet"))
		})
	})
}
