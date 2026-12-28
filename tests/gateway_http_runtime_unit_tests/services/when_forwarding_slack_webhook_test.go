package services_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"

	common_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/services"
	clients_mocks "github.com/6022-labs/agentic-orchestrator/tests/gateway_http_runtime_mocks/clients_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenForwardingSlackWebhookTestingSuite struct {
	sut *services.SlackWebhookForwarder

	mockClient *clients_mocks.MockClientWithResponsesInterface
}

func WhenForwardingSlackWebhookBeforeEach(t *testing.T) *WhenForwardingSlackWebhookTestingSuite {
	mockController := gomock.NewController(t)

	mockClient := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenForwardingSlackWebhookTestingSuite{
		sut:        services.NewSlackWebhookForwarder(mockClient),
		mockClient: mockClient,
	}
}

func generateRuntimeResponse(statusCode int) *http.Response {
	return &http.Response{StatusCode: statusCode, Header: http.Header{"Content-Type": {"text/plain"}}}
}

func readsAs(expected []byte) gomock.Matcher {
	return gomock.Cond(func(body io.Reader) bool {
		actual, err := io.ReadAll(body)
		return err == nil && string(actual) == string(expected)
	})
}

func TestWhenForwardingSlackWebhook(t *testing.T) {
	t.Parallel()

	t.Run("Given a webhook Slack doesn't have", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a not found error", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingSlackWebhookBeforeEach(t)

			reply, err := suite.sut.Forward(
				context.Background(),
				&interfaces.ChannelWebhook{Path: "../wallet-ownership"},
			)

			assert.Nil(t, reply)
			var notFoundErr *common_errors.NotFoundError
			assert.ErrorAs(t, err, &notFoundErr)
			assert.Equal(t, "channel_webhook_not_found", notFoundErr.Code)
		})
	})

	t.Run("Given the runtime can't be reached", func(t *testing.T) {
		t.Parallel()

		cause := errors.New("connection refused")

		initSuite := func(suite *WhenForwardingSlackWebhookTestingSuite) {
			suite.mockClient.EXPECT().
				PostChannelsSlackWebhooksEventsWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, cause).
				Times(1)
		}

		t.Run("Should return an unavailable error carrying the cause", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingSlackWebhookBeforeEach(t)
			initSuite(suite)

			reply, err := suite.sut.Forward(context.Background(), &interfaces.ChannelWebhook{Path: "events"})

			assert.Nil(t, reply)
			var unavailable *common_errors.UnavailableError
			assert.ErrorAs(t, err, &unavailable)
			assert.Equal(t, "runtime_unavailable", unavailable.Code)
			assert.Equal(t, cause, unavailable.Cause)
		})
	})

	t.Run("Given the runtime answers an error status", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenForwardingSlackWebhookTestingSuite) {
			suite.mockClient.EXPECT().
				PostChannelsSlackWebhooksEventsWithBodyWithResponse(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(&clients.PostChannelsSlackWebhooksEventsResponse{
					HTTPResponse: generateRuntimeResponse(http.StatusInternalServerError),
					Body:         []byte("boom"),
				}, nil).
				Times(1)
		}

		t.Run("Should return it as a reply", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingSlackWebhookBeforeEach(t)
			initSuite(suite)

			reply, err := suite.sut.Forward(context.Background(), &interfaces.ChannelWebhook{Path: "events"})

			assert.NoError(t, err)
			assert.Equal(t, &interfaces.ChannelWebhookReply{
				StatusCode:  http.StatusInternalServerError,
				ContentType: "text/plain",
				Body:        []byte("boom"),
			}, reply)
		})
	})

	t.Run("Given the events webhook", func(t *testing.T) {
		t.Parallel()

		webhook := &interfaces.ChannelWebhook{
			Path:        "events",
			ContentType: "application/json",
			Body:        []byte("token=abc&text=%20spaced%20"),
		}

		initSuite := func(suite *WhenForwardingSlackWebhookTestingSuite) {
			suite.mockClient.EXPECT().
				PostChannelsSlackWebhooksEventsWithBodyWithResponse(
					gomock.Any(), "application/json", readsAs(webhook.Body),
				).
				Return(&clients.PostChannelsSlackWebhooksEventsResponse{
					HTTPResponse: generateRuntimeResponse(http.StatusOK),
					Body:         []byte("done"),
				}, nil).
				Times(1)
		}

		t.Run("Should send its raw body and return the reply untouched", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingSlackWebhookBeforeEach(t)
			initSuite(suite)

			reply, err := suite.sut.Forward(context.Background(), webhook)

			assert.NoError(t, err)
			assert.Equal(t, &interfaces.ChannelWebhookReply{
				StatusCode:  http.StatusOK,
				ContentType: "text/plain",
				Body:        []byte("done"),
			}, reply)
		})
	})

	t.Run("Given the commands/add-agent-to-channel webhook", func(t *testing.T) {
		t.Parallel()

		webhook := &interfaces.ChannelWebhook{
			Path:        "commands/add-agent-to-channel",
			ContentType: "application/x-www-form-urlencoded",
			Body:        []byte("token=abc&text=%20spaced%20"),
		}

		initSuite := func(suite *WhenForwardingSlackWebhookTestingSuite) {
			suite.mockClient.EXPECT().
				PostChannelsSlackWebhooksCommandsAddAgentToChannelWithBodyWithResponse(
					gomock.Any(), "application/x-www-form-urlencoded", readsAs(webhook.Body),
				).
				Return(&clients.PostChannelsSlackWebhooksCommandsAddAgentToChannelResponse{
					HTTPResponse: generateRuntimeResponse(http.StatusOK),
					Body:         []byte("done"),
				}, nil).
				Times(1)
		}

		t.Run("Should send its raw body and return the reply untouched", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingSlackWebhookBeforeEach(t)
			initSuite(suite)

			reply, err := suite.sut.Forward(context.Background(), webhook)

			assert.NoError(t, err)
			assert.Equal(t, &interfaces.ChannelWebhookReply{
				StatusCode:  http.StatusOK,
				ContentType: "text/plain",
				Body:        []byte("done"),
			}, reply)
		})
	})

	t.Run("Given the commands/list-agents-in-channel webhook", func(t *testing.T) {
		t.Parallel()

		webhook := &interfaces.ChannelWebhook{
			Path:        "commands/list-agents-in-channel",
			ContentType: "application/x-www-form-urlencoded",
			Body:        []byte("token=abc&text=%20spaced%20"),
		}

		initSuite := func(suite *WhenForwardingSlackWebhookTestingSuite) {
			suite.mockClient.EXPECT().
				PostChannelsSlackWebhooksCommandsListAgentsInChannelWithBodyWithResponse(
					gomock.Any(), "application/x-www-form-urlencoded", readsAs(webhook.Body),
				).
				Return(&clients.PostChannelsSlackWebhooksCommandsListAgentsInChannelResponse{
					HTTPResponse: generateRuntimeResponse(http.StatusOK),
					Body:         []byte("done"),
				}, nil).
				Times(1)
		}

		t.Run("Should send its raw body and return the reply untouched", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingSlackWebhookBeforeEach(t)
			initSuite(suite)

			reply, err := suite.sut.Forward(context.Background(), webhook)

			assert.NoError(t, err)
			assert.Equal(t, &interfaces.ChannelWebhookReply{
				StatusCode:  http.StatusOK,
				ContentType: "text/plain",
				Body:        []byte("done"),
			}, reply)
		})
	})

	t.Run("Given the commands/remove-agent-from-channel webhook", func(t *testing.T) {
		t.Parallel()

		webhook := &interfaces.ChannelWebhook{
			Path:        "commands/remove-agent-from-channel",
			ContentType: "application/x-www-form-urlencoded",
			Body:        []byte("token=abc&text=%20spaced%20"),
		}

		initSuite := func(suite *WhenForwardingSlackWebhookTestingSuite) {
			suite.mockClient.EXPECT().
				PostChannelsSlackWebhooksCommandsRemoveAgentFromChannelWithBodyWithResponse(
					gomock.Any(), "application/x-www-form-urlencoded", readsAs(webhook.Body),
				).
				Return(&clients.PostChannelsSlackWebhooksCommandsRemoveAgentFromChannelResponse{
					HTTPResponse: generateRuntimeResponse(http.StatusOK),
					Body:         []byte("done"),
				}, nil).
				Times(1)
		}

		t.Run("Should send its raw body and return the reply untouched", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingSlackWebhookBeforeEach(t)
			initSuite(suite)

			reply, err := suite.sut.Forward(context.Background(), webhook)

			assert.NoError(t, err)
			assert.Equal(t, &interfaces.ChannelWebhookReply{
				StatusCode:  http.StatusOK,
				ContentType: "text/plain",
				Body:        []byte("done"),
			}, reply)
		})
	})

	t.Run("Given the commands/verify-wallet-ownership webhook", func(t *testing.T) {
		t.Parallel()

		webhook := &interfaces.ChannelWebhook{
			Path:        "commands/verify-wallet-ownership",
			ContentType: "application/x-www-form-urlencoded",
			Body:        []byte("token=abc&text=%20spaced%20"),
		}

		initSuite := func(suite *WhenForwardingSlackWebhookTestingSuite) {
			suite.mockClient.EXPECT().
				PostChannelsSlackWebhooksCommandsVerifyWalletOwnershipWithBodyWithResponse(
					gomock.Any(), "application/x-www-form-urlencoded", readsAs(webhook.Body),
				).
				Return(&clients.PostChannelsSlackWebhooksCommandsVerifyWalletOwnershipResponse{
					HTTPResponse: generateRuntimeResponse(http.StatusOK),
					Body:         []byte("done"),
				}, nil).
				Times(1)
		}

		t.Run("Should send its raw body and return the reply untouched", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingSlackWebhookBeforeEach(t)
			initSuite(suite)

			reply, err := suite.sut.Forward(context.Background(), webhook)

			assert.NoError(t, err)
			assert.Equal(t, &interfaces.ChannelWebhookReply{
				StatusCode:  http.StatusOK,
				ContentType: "text/plain",
				Body:        []byte("done"),
			}, reply)
		})
	})

	t.Run("Given the commands/pair-slack-user-to-human-agent webhook", func(t *testing.T) {
		t.Parallel()

		webhook := &interfaces.ChannelWebhook{
			Path:        "commands/pair-slack-user-to-human-agent",
			ContentType: "application/x-www-form-urlencoded",
			Body:        []byte("token=abc&text=%20spaced%20"),
		}

		initSuite := func(suite *WhenForwardingSlackWebhookTestingSuite) {
			suite.mockClient.EXPECT().
				PostChannelsSlackWebhooksCommandsPairSlackUserToHumanAgentWithBodyWithResponse(
					gomock.Any(), "application/x-www-form-urlencoded", readsAs(webhook.Body),
				).
				Return(&clients.PostChannelsSlackWebhooksCommandsPairSlackUserToHumanAgentResponse{
					HTTPResponse: generateRuntimeResponse(http.StatusOK),
					Body:         []byte("done"),
				}, nil).
				Times(1)
		}

		t.Run("Should send its raw body and return the reply untouched", func(t *testing.T) {
			t.Parallel()

			suite := WhenForwardingSlackWebhookBeforeEach(t)
			initSuite(suite)

			reply, err := suite.sut.Forward(context.Background(), webhook)

			assert.NoError(t, err)
			assert.Equal(t, &interfaces.ChannelWebhookReply{
				StatusCode:  http.StatusOK,
				ContentType: "text/plain",
				Body:        []byte("done"),
			}, reply)
		})
	})
}
