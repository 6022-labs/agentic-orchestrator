package services_test

import (
	"context"

	"errors"
	"net/http"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/clients"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/services"
	"github.com/6022-labs/agentic-orchestrator/tests/channel_slack_http_slack_mocks/clients_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenJoiningAChannelTestingSuite struct {
	sut *services.SlackChannelRequester

	slackClientMock *clients_mocks.MockClientWithResponsesInterface
}

func WhenJoiningAChannelBeforeEach(t *testing.T) *WhenJoiningAChannelTestingSuite {
	mockController := gomock.NewController(t)

	slackClientMock := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenJoiningAChannelTestingSuite{
		sut: services.NewSlackChannelRequester(slackClientMock),

		slackClientMock: slackClientMock,
	}
}

func TestWhenJoiningAChannel(t *testing.T) {
	t.Parallel()

	joinRequest := clients.JoinConversationRequest{Channel: "C1"}

	t.Run("Given joining the conversation fails", func(t *testing.T) {
		t.Parallel()

		joinError := errors.New("join failed")

		initSuite := func(suite *WhenJoiningAChannelTestingSuite) {
			suite.slackClientMock.EXPECT().
				JoinConversationWithResponse(gomock.Any(), joinRequest).
				Return(nil, joinError).
				Times(1)
		}

		t.Run("Should return the client error", func(t *testing.T) {
			t.Parallel()

			suite := WhenJoiningAChannelBeforeEach(t)
			initSuite(suite)

			err := suite.sut.JoinChannel(context.Background(), "C1")

			assert.ErrorIs(t, err, joinError)
		})
	})

	t.Run("Given Slack refuses to let the bot join", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenJoiningAChannelTestingSuite) {
			suite.slackClientMock.EXPECT().
				JoinConversationWithResponse(gomock.Any(), joinRequest).
				Return(&clients.JoinConversationResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusOK},
					Body:         []byte(`{"ok":false,"error":"missing_scope"}`),
					JSON200:      &clients.SlackResponse{Ok: false},
				}, nil).
				Times(1)
		}

		t.Run("Should return an error carrying its answer", func(t *testing.T) {
			t.Parallel()

			suite := WhenJoiningAChannelBeforeEach(t)
			initSuite(suite)

			err := suite.sut.JoinChannel(context.Background(), "C1")

			assert.EqualError(t, err,
				`slack refused to join the conversation: status 200, response: {"ok":false,"error":"missing_scope"}`)
		})
	})

	t.Run("Given joining the conversation succeeds", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenJoiningAChannelTestingSuite) {
			suite.slackClientMock.EXPECT().
				JoinConversationWithResponse(gomock.Any(), joinRequest).
				Return(&clients.JoinConversationResponse{JSON200: &clients.SlackResponse{Ok: true}}, nil).
				Times(1)
		}

		t.Run("Should return no error", func(t *testing.T) {
			t.Parallel()

			suite := WhenJoiningAChannelBeforeEach(t)
			initSuite(suite)

			err := suite.sut.JoinChannel(context.Background(), "C1")

			assert.NoError(t, err)
		})
	})
}
