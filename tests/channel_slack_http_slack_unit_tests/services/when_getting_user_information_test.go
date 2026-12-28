package services_test

import (
	"context"

	"errors"
	"net/http"
	"testing"

	channel_slack_models "github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/clients"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/services"
	"github.com/6022-labs/agentic-orchestrator/tests/channel_slack_http_slack_mocks/clients_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingUserInformationTestingSuite struct {
	sut *services.SlackUserRequester

	slackClientMock *clients_mocks.MockClientWithResponsesInterface
}

func WhenGettingUserInformationBeforeEach(t *testing.T) *WhenGettingUserInformationTestingSuite {
	mockController := gomock.NewController(t)

	slackClientMock := clients_mocks.NewMockClientWithResponsesInterface(mockController)

	return &WhenGettingUserInformationTestingSuite{
		sut: services.NewSlackUserRequester(slackClientMock),

		slackClientMock: slackClientMock,
	}
}

func TestWhenGettingUserInformation(t *testing.T) {
	t.Parallel()

	usersInfoRequest := &clients.GetUserInfoParams{User: "U1"}

	t.Run("Given getting the user info fails", func(t *testing.T) {
		t.Parallel()

		usersInfoError := errors.New("users info failed")

		initSuite := func(suite *WhenGettingUserInformationTestingSuite) {
			suite.slackClientMock.EXPECT().
				GetUserInfoWithResponse(gomock.Any(), usersInfoRequest).
				Return(nil, usersInfoError).
				Times(1)
		}

		t.Run("Should return the client error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingUserInformationBeforeEach(t)
			initSuite(suite)

			user, err := suite.sut.GetUserInformation(context.Background(), "U1")

			assert.Nil(t, user)
			assert.ErrorIs(t, err, usersInfoError)
		})
	})

	t.Run("Given Slack refuses to read the user info", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingUserInformationTestingSuite) {
			suite.slackClientMock.EXPECT().
				GetUserInfoWithResponse(gomock.Any(), usersInfoRequest).
				Return(&clients.GetUserInfoResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusOK},
					Body:         []byte(`{"ok":false,"error":"missing_scope"}`),
					JSON200:      &clients.UserInfoResponse{Ok: false},
				}, nil).
				Times(1)
		}

		t.Run("Should return an error carrying its answer", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingUserInformationBeforeEach(t)
			initSuite(suite)

			user, err := suite.sut.GetUserInformation(context.Background(), "U1")

			assert.Nil(t, user)
			assert.EqualError(t, err,
				`slack refused to get the user info: status 200, response: {"ok":false,"error":"missing_scope"}`)
		})
	})

	t.Run("Given Slack answers something else than JSON", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingUserInformationTestingSuite) {
			suite.slackClientMock.EXPECT().
				GetUserInfoWithResponse(gomock.Any(), usersInfoRequest).
				Return(&clients.GetUserInfoResponse{
					HTTPResponse: &http.Response{StatusCode: http.StatusTooManyRequests},
					Body:         []byte("slow down"),
				}, nil).
				Times(1)
		}

		t.Run("Should return an error carrying its status and answer", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingUserInformationBeforeEach(t)
			initSuite(suite)

			user, err := suite.sut.GetUserInformation(context.Background(), "U1")

			assert.Nil(t, user)
			assert.EqualError(t, err, "slack refused to get the user info: status 429, response: slow down")
		})
	})

	t.Run("Given getting the user info succeeds", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingUserInformationTestingSuite) {
			response := &clients.GetUserInfoResponse{JSON200: &clients.UserInfoResponse{Ok: true}}
			response.JSON200.User.Name = "jdoe"
			response.JSON200.User.RealName = "Jane Doe"

			suite.slackClientMock.EXPECT().
				GetUserInfoWithResponse(gomock.Any(), usersInfoRequest).
				Return(response, nil).
				Times(1)
		}

		t.Run("Should return the user with its names", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingUserInformationBeforeEach(t)
			initSuite(suite)

			user, err := suite.sut.GetUserInformation(context.Background(), "U1")

			assert.NoError(t, err)
			assert.Equal(t, &channel_slack_models.SlackUser{Id: "U1", Name: "jdoe", RealName: "Jane Doe"}, user)
		})
	})
}
