package use_cases_test

import (
	"context"
	"testing"

	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/gateway/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/6022-labs/agentic-orchestrator/tests/gateway_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenHandlingChannelWebhookTestingSuite struct {
	sut *use_cases.HandleChannelWebhook

	mockCallerAuthenticator     *interfaces_mocks.MockCallerAuthenticatorInterface
	mockChannelWebhookForwarder *interfaces_mocks.MockChannelWebhookForwarderInterface
}

func WhenHandlingChannelWebhookBeforeEach(t *testing.T) *WhenHandlingChannelWebhookTestingSuite {
	mockController := gomock.NewController(t)

	mockCallerAuthenticator := interfaces_mocks.NewMockCallerAuthenticatorInterface(mockController)
	mockChannelWebhookForwarder := interfaces_mocks.NewMockChannelWebhookForwarderInterface(mockController)

	return &WhenHandlingChannelWebhookTestingSuite{
		sut: use_cases.NewHandleChannelWebhook(use_cases.HandleChannelWebhookParams{
			CallerAuthenticator:      mockCallerAuthenticator,
			ChannelWebhookForwarders: []interfaces.ChannelWebhookForwarderInterface{mockChannelWebhookForwarder},
		}),
		mockCallerAuthenticator:     mockCallerAuthenticator,
		mockChannelWebhookForwarder: mockChannelWebhookForwarder,
	}
}

func generateValidHandleChannelWebhookRequest() *requests.HandleChannelWebhookRequest {
	return &requests.HandleChannelWebhookRequest{
		Channel:     enums.BridgePlatformSlack,
		WebhookPath: "events",
		Method:      "POST",
		Path:        "/channels/slack/webhooks/events",
		Query:       "a=b",
		ContentType: "application/json",
		Body:        []byte(`{"type":"event_callback"}`),
		Header:      func(string) string { return "" },
	}
}

func TestWhenHandlingChannelWebhook(t *testing.T) {
	t.Parallel()

	t.Run("Given request is invalid", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a not found error", func(t *testing.T) {
			t.Parallel()
			suite := WhenHandlingChannelWebhookBeforeEach(t)
			request := generateValidHandleChannelWebhookRequest()
			request.Channel = enums.BridgePlatform("discord")

			response, err := suite.sut.Handle(context.Background(), request)

			var notFoundErr *cb_errors.NotFoundError
			assert.ErrorAs(t, err, &notFoundErr)
			assert.Nil(t, response)
		})
	})

	t.Run("Given the caller can't be authenticated", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingChannelWebhookTestingSuite) {
			suite.mockCallerAuthenticator.EXPECT().
				Authenticate(gomock.Any(), gomock.Any()).
				Return(nil, cb_errors.NewUnauthorizedError("unauthenticated", "a valid credential is required")).
				Times(1)
		}

		t.Run("Should return an unauthorized error", func(t *testing.T) {
			t.Parallel()
			suite := WhenHandlingChannelWebhookBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Handle(context.Background(), generateValidHandleChannelWebhookRequest())

			var unauthorizedErr *cb_errors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Nil(t, response)
		})
	})

	t.Run("Given no forwarder handles the channel", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingChannelWebhookTestingSuite) {
			suite.mockCallerAuthenticator.EXPECT().
				Authenticate(gomock.Any(), gomock.Any()).
				Return(&interfaces.ResolvedCaller{Id: "channel:slack"}, nil).
				Times(1)
			suite.mockChannelWebhookForwarder.EXPECT().Platform().Return(enums.BridgePlatform("discord")).Times(1)
		}

		t.Run("Should return an unsupported channel error", func(t *testing.T) {
			t.Parallel()
			suite := WhenHandlingChannelWebhookBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Handle(context.Background(), generateValidHandleChannelWebhookRequest())

			assert.EqualError(t, err, "unsupported channel: slack")
			assert.Nil(t, response)
		})
	})

	t.Run("Given the runtime can't be reached", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingChannelWebhookTestingSuite) {
			suite.mockCallerAuthenticator.EXPECT().
				Authenticate(gomock.Any(), gomock.Any()).
				Return(&interfaces.ResolvedCaller{Id: "channel:slack"}, nil).
				Times(1)
			suite.mockChannelWebhookForwarder.EXPECT().Platform().Return(enums.BridgePlatformSlack).Times(1)
			suite.mockChannelWebhookForwarder.EXPECT().
				Forward(gomock.Any(), gomock.Any()).
				Return(nil, cb_errors.NewUnavailableError("runtime_unavailable", "the runtime can't be reached", assert.AnError)).
				Times(1)
		}

		t.Run("Should return the unavailable error", func(t *testing.T) {
			t.Parallel()
			suite := WhenHandlingChannelWebhookBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Handle(context.Background(), generateValidHandleChannelWebhookRequest())

			var unavailableErr *cb_errors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Nil(t, response)
		})
	})

	t.Run("Given the webhook is authenticated and forwarded", func(t *testing.T) {
		t.Parallel()

		request := generateValidHandleChannelWebhookRequest()
		request.Header = func(name string) string {
			return map[string]string{"X-Slack-Signature": "v0=abc"}[name]
		}
		reply := &interfaces.ChannelWebhookReply{StatusCode: 202, ContentType: "text/plain", Body: []byte("ok")}
		resolved := &interfaces.ResolvedCaller{Id: "channel:slack", Method: metrics_interfaces.AuthMethodSlack}

		t.Run("Should authenticate with the request's credentials", func(t *testing.T) {
			t.Parallel()
			suite := WhenHandlingChannelWebhookBeforeEach(t)
			suite.mockCallerAuthenticator.EXPECT().
				Authenticate(gomock.Any(), gomock.Cond(func(credentials *interfaces.CallerCredentials) bool {
					return credentials.Method == "POST" &&
						credentials.Path == "/channels/slack/webhooks/events" &&
						credentials.Query == "a=b" &&
						string(credentials.Body) == string(request.Body) &&
						credentials.Header("X-Slack-Signature") == "v0=abc" &&
						credentials.Channel == enums.BridgePlatformSlack
				})).
				Return(resolved, nil).
				Times(1)
			suite.mockChannelWebhookForwarder.EXPECT().Platform().Return(enums.BridgePlatformSlack).Times(1)
			suite.mockChannelWebhookForwarder.EXPECT().Forward(gomock.Any(), gomock.Any()).Return(reply, nil).Times(1)

			_, err := suite.sut.Handle(context.Background(), request)

			assert.NoError(t, err)
		})

		t.Run("Should forward the raw webhook under the caller id", func(t *testing.T) {
			t.Parallel()
			suite := WhenHandlingChannelWebhookBeforeEach(t)
			suite.mockCallerAuthenticator.EXPECT().
				Authenticate(gomock.Any(), gomock.Any()).
				Return(resolved, nil).
				Times(1)
			suite.mockChannelWebhookForwarder.EXPECT().Platform().Return(enums.BridgePlatformSlack).Times(1)
			suite.mockChannelWebhookForwarder.EXPECT().
				Forward(
					gomock.Cond(func(ctx context.Context) bool {
						callerId, ok := helpers.CallerIdFromContext(ctx)
						return ok && callerId == "channel:slack"
					}),
					&interfaces.ChannelWebhook{
						Path:        "events",
						ContentType: "application/json",
						Body:        request.Body,
					},
				).
				Return(reply, nil).
				Times(1)

			_, err := suite.sut.Handle(context.Background(), request)

			assert.NoError(t, err)
		})

		t.Run("Should return the runtime's reply untouched", func(t *testing.T) {
			t.Parallel()
			suite := WhenHandlingChannelWebhookBeforeEach(t)
			suite.mockCallerAuthenticator.EXPECT().
				Authenticate(gomock.Any(), gomock.Any()).
				Return(resolved, nil).
				Times(1)
			suite.mockChannelWebhookForwarder.EXPECT().Platform().Return(enums.BridgePlatformSlack).Times(1)
			suite.mockChannelWebhookForwarder.EXPECT().Forward(gomock.Any(), gomock.Any()).Return(reply, nil).Times(1)

			response, err := suite.sut.Handle(context.Background(), request)

			assert.NoError(t, err)
			assert.Equal(t, &responses.ChannelWebhookResponse{
				StatusCode: 202, ContentType: "text/plain", Body: []byte("ok"),
			}, response)
		})
	})
}
