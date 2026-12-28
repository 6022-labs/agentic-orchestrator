package services_test

import (
	"context"

	"errors"
	"net/http"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/clients"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/services"
	"github.com/6022-labs/agentic-orchestrator/tests/channel_slack_http_slack_mocks/clients_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingChannelInformationTestingSuite struct {
	sut *services.SlackChannelRequester

	slackClientMock *clients_mocks.MockClientWithResponsesInterface
}

func WhenGettingChannelInformationBeforeEach(t *testing.T) *WhenGettingChannelInformationTestingSuite {
	mockController := gomock.NewController(t)

	slackClientMock := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenGettingChannelInformationTestingSuite{
		sut: services.NewSlackChannelRequester(slackClientMock),

		slackClientMock: slackClientMock,
	}
}

func TestWhenGettingChannelInformation(t *testing.T) {
	t.Parallel()

	infoRequest := &clients.GetConversationInfoParams{Channel: "C1"}
	membersRequest := &clients.GetConversationMembersParams{Channel: "C1"}

	generateInfoResponse := func(isMember bool) *clients.GetConversationInfoResponse {
		response := &clients.GetConversationInfoResponse{JSON200: &clients.ConversationInfoResponse{Ok: true}}
		response.JSON200.Channel.Name = "general"
		response.JSON200.Channel.Purpose.Value = "team chat"
		response.JSON200.Channel.IsMember = isMember
		return response
	}
	generateMembersResponse := func(members ...string) *clients.GetConversationMembersResponse {
		return &clients.GetConversationMembersResponse{
			JSON200: &clients.ConversationMembersResponse{Ok: true, Members: members},
		}
	}

	t.Run("Given getting the conversation info fails", func(t *testing.T) {
		t.Parallel()

		infoError := errors.New("info failed")

		initSuite := func(suite *WhenGettingChannelInformationTestingSuite) {
			suite.slackClientMock.EXPECT().
				GetConversationInfoWithResponse(gomock.Any(), infoRequest).
				Return(nil, infoError).
				Times(1)
		}

		t.Run("Should return the client error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingChannelInformationBeforeEach(t)
			initSuite(suite)

			information, err := suite.sut.GetChannelInformation(context.Background(), "C1")

			assert.Nil(t, information)
			assert.ErrorIs(t, err, infoError)
		})
	})

	t.Run("Given Slack refuses to read the conversation info", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingChannelInformationTestingSuite) {
			suite.slackClientMock.EXPECT().
				GetConversationInfoWithResponse(gomock.Any(), infoRequest).
				Return(&clients.GetConversationInfoResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusOK},
					Body:         []byte(`{"ok":false,"error":"missing_scope"}`),
					JSON200:      &clients.ConversationInfoResponse{Ok: false},
				}, nil).
				Times(1)
		}

		t.Run("Should return an error carrying its answer", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingChannelInformationBeforeEach(t)
			initSuite(suite)

			information, err := suite.sut.GetChannelInformation(context.Background(), "C1")

			assert.Nil(t, information)
			assert.EqualError(
				t,
				err,
				`slack refused to get the conversation info: status 200, response: {"ok":false,"error":"missing_scope"}`,
			)
		})
	})

	t.Run("Given getting the conversation members fails", func(t *testing.T) {
		t.Parallel()

		membersError := errors.New("members failed")

		initSuite := func(suite *WhenGettingChannelInformationTestingSuite) {
			suite.slackClientMock.EXPECT().
				GetConversationInfoWithResponse(gomock.Any(), infoRequest).
				Return(generateInfoResponse(false), nil).
				Times(1)
			suite.slackClientMock.EXPECT().
				GetConversationMembersWithResponse(gomock.Any(), membersRequest).
				Return(nil, membersError).
				Times(1)
		}

		t.Run("Should return the client error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingChannelInformationBeforeEach(t)
			initSuite(suite)

			information, err := suite.sut.GetChannelInformation(context.Background(), "C1")

			assert.Nil(t, information)
			assert.ErrorIs(t, err, membersError)
		})
	})

	t.Run("Given Slack refuses to list the conversation members", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingChannelInformationTestingSuite) {
			suite.slackClientMock.EXPECT().
				GetConversationInfoWithResponse(gomock.Any(), infoRequest).
				Return(generateInfoResponse(false), nil).
				Times(1)
			suite.slackClientMock.EXPECT().
				GetConversationMembersWithResponse(gomock.Any(), membersRequest).
				Return(&clients.GetConversationMembersResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusOK},
					Body:         []byte(`{"ok":false,"error":"missing_scope"}`),
					JSON200:      &clients.ConversationMembersResponse{Ok: false},
				}, nil).
				Times(1)
		}

		t.Run("Should return an error carrying its answer", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingChannelInformationBeforeEach(t)
			initSuite(suite)

			information, err := suite.sut.GetChannelInformation(context.Background(), "C1")

			assert.Nil(t, information)
			assert.EqualError(
				t,
				err,
				`slack refused to get the conversation members: status 200, response: {"ok":false,"error":"missing_scope"}`,
			)
		})
	})

	t.Run("Given the bot is not a member of the channel", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingChannelInformationTestingSuite) {
			suite.slackClientMock.EXPECT().
				GetConversationInfoWithResponse(gomock.Any(), infoRequest).
				Return(generateInfoResponse(false), nil).
				Times(1)
			suite.slackClientMock.EXPECT().
				GetConversationMembersWithResponse(gomock.Any(), membersRequest).
				Return(generateMembersResponse("U1", "U2"), nil).
				Times(1)
		}

		t.Run("Should return the channel information with the bot not a member", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingChannelInformationBeforeEach(t)
			initSuite(suite)

			information, err := suite.sut.GetChannelInformation(context.Background(), "C1")

			assert.NoError(t, err)
			assert.Equal(t, &interfaces.ChannelInformation{
				Id:          "C1",
				Name:        "general",
				UserIds:     []string{"U1", "U2"},
				Description: "team chat",
				IsMember:    false,
			}, information)
		})
	})

	t.Run("Given the bot is a member of the channel", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingChannelInformationTestingSuite) {
			suite.slackClientMock.EXPECT().
				GetConversationInfoWithResponse(gomock.Any(), infoRequest).
				Return(generateInfoResponse(true), nil).
				Times(1)
			suite.slackClientMock.EXPECT().
				GetConversationMembersWithResponse(gomock.Any(), membersRequest).
				Return(generateMembersResponse("U1"), nil).
				Times(1)
		}

		t.Run("Should return the channel information with the bot a member", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingChannelInformationBeforeEach(t)
			initSuite(suite)

			information, err := suite.sut.GetChannelInformation(context.Background(), "C1")

			assert.NoError(t, err)
			assert.Equal(t, &interfaces.ChannelInformation{
				Id:          "C1",
				Name:        "general",
				UserIds:     []string{"U1"},
				Description: "team chat",
				IsMember:    true,
			}, information)
		})
	})
}
