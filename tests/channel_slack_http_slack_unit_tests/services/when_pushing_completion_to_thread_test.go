package services_test

import (
	"context"

	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/clients"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/services"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/settings"
	"github.com/6022-labs/agentic-orchestrator/tests/channel_slack_http_slack_mocks/clients_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenPushingCompletionToThreadTestingSuite struct {
	sut *services.SlackThreadRequester

	slackClientMock *clients_mocks.MockClientWithResponsesInterface
}

func WhenPushingCompletionToThreadBeforeEach(t *testing.T) *WhenPushingCompletionToThreadTestingSuite {
	mockController := gomock.NewController(t)

	slackClientMock := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenPushingCompletionToThreadTestingSuite{
		sut: services.NewSlackThreadRequester(
			slackClientMock,
			&settings.IpfsGatewaySettings{GatewayUrlTemplate: "https://gateway.example.com/ipfs/{cid}"},
		),

		slackClientMock: slackClientMock,
	}
}

func TestWhenPushingCompletionToThread(t *testing.T) {
	t.Parallel()

	t.Run("Given there is no agent and posting the message fails", func(t *testing.T) {
		t.Parallel()

		postError := errors.New("post failed")

		initSuite := func(suite *WhenPushingCompletionToThreadTestingSuite) {
			suite.slackClientMock.EXPECT().
				PostMessageWithResponse(gomock.Any(), gomock.Any()).
				Return(nil, postError).
				Times(1)
		}

		t.Run("Should return the client error wrapped", func(t *testing.T) {
			t.Parallel()

			suite := WhenPushingCompletionToThreadBeforeEach(t)
			initSuite(suite)

			err := suite.sut.PushCompletionToThread(context.Background(), "hello", nil, "C1", "1700.01")

			assert.ErrorIs(t, err, postError)
			assert.EqualError(t, err, "failed to post message: post failed")
		})
	})

	t.Run("Given Slack refuses to post the message", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenPushingCompletionToThreadTestingSuite) {
			suite.slackClientMock.EXPECT().
				PostMessageWithResponse(gomock.Any(), gomock.Any()).
				Return(&clients.PostMessageResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusOK},
					Body:         []byte(`{"ok":false,"error":"missing_scope"}`),
					JSON200:      &clients.SlackResponse{Ok: false},
				}, nil).
				Times(1)
		}

		t.Run("Should return an error carrying its answer", func(t *testing.T) {
			t.Parallel()

			suite := WhenPushingCompletionToThreadBeforeEach(t)
			initSuite(suite)

			err := suite.sut.PushCompletionToThread(context.Background(), "hello", nil, "C1", "1700.01")

			assert.EqualError(t, err,
				`slack refused to post the message: status 200, response: {"ok":false,"error":"missing_scope"}`)
		})
	})

	t.Run("Given there is no agent", func(t *testing.T) {
		t.Parallel()

		threadId := "1700.01"

		initSuite := func(suite *WhenPushingCompletionToThreadTestingSuite) {
			suite.slackClientMock.EXPECT().
				PostMessageWithResponse(gomock.Any(), clients.PostMessageRequest{
					Channel:  "C1",
					Text:     "hello",
					ThreadTs: &threadId,
				}).
				Return(&clients.PostMessageResponse{JSON200: &clients.SlackResponse{Ok: true}}, nil).
				Times(1)
		}

		t.Run("Should post the plain completion to the thread", func(t *testing.T) {
			t.Parallel()

			suite := WhenPushingCompletionToThreadBeforeEach(t)
			initSuite(suite)

			err := suite.sut.PushCompletionToThread(context.Background(), "hello", nil, "C1", threadId)

			assert.NoError(t, err)
		})
	})

	t.Run("Given the agent has no icon", func(t *testing.T) {
		t.Parallel()

		threadId := "1700.01"
		slackAgent := model_builders.NewSlackAgentBuilder().WithIconImageCid(nil).Build()
		metadata := fmt.Sprintf(
			`{"event_payload":{"collection_token_address":"%s","collection_token_id":%d},"event_type":"agent_message_created"}`,
			slackAgent.CollectionAddress,
			slackAgent.CollectionTokenId,
		)

		initSuite := func(suite *WhenPushingCompletionToThreadTestingSuite) {
			suite.slackClientMock.EXPECT().
				PostMessageWithResponse(gomock.Any(), clients.PostMessageRequest{
					Channel:  "C1",
					Text:     "hello",
					ThreadTs: &threadId,
					Username: &slackAgent.EnsDomain,
					Metadata: &metadata,
				}).
				Return(&clients.PostMessageResponse{JSON200: &clients.SlackResponse{Ok: true}}, nil).
				Times(1)
		}

		t.Run("Should post under the agent name with its metadata and no icon", func(t *testing.T) {
			t.Parallel()

			suite := WhenPushingCompletionToThreadBeforeEach(t)
			initSuite(suite)

			err := suite.sut.PushCompletionToThread(context.Background(), "hello", slackAgent, "C1", threadId)

			assert.NoError(t, err)
		})
	})

	t.Run("Given the agent has an icon", func(t *testing.T) {
		t.Parallel()

		threadId := "1700.01"
		iconCid := "QmIcon"
		iconUrl := "https://gateway.example.com/ipfs/QmIcon"
		slackAgent := model_builders.NewSlackAgentBuilder().WithIconImageCid(&iconCid).Build()
		metadata := fmt.Sprintf(
			`{"event_payload":{"collection_token_address":"%s","collection_token_id":%d},"event_type":"agent_message_created"}`,
			slackAgent.CollectionAddress,
			slackAgent.CollectionTokenId,
		)

		initSuite := func(suite *WhenPushingCompletionToThreadTestingSuite) {
			suite.slackClientMock.EXPECT().
				PostMessageWithResponse(gomock.Any(), clients.PostMessageRequest{
					Channel:  "C1",
					Text:     "hello",
					ThreadTs: &threadId,
					Username: &slackAgent.EnsDomain,
					IconUrl:  &iconUrl,
					Metadata: &metadata,
				}).
				Return(&clients.PostMessageResponse{JSON200: &clients.SlackResponse{Ok: true}}, nil).
				Times(1)
		}

		t.Run("Should post under the agent name with its metadata and the gateway icon url", func(t *testing.T) {
			t.Parallel()

			suite := WhenPushingCompletionToThreadBeforeEach(t)
			initSuite(suite)

			err := suite.sut.PushCompletionToThread(context.Background(), "hello", slackAgent, "C1", threadId)

			assert.NoError(t, err)
		})
	})
}
