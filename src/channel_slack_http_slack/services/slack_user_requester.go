package services

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/clients"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/helpers"
)

type SlackUserRequester struct {
	client clients.ClientWithResponsesInterface
}

func NewSlackUserRequester(
	client clients.ClientWithResponsesInterface,
) *SlackUserRequester {
	return &SlackUserRequester{
		client: client,
	}
}

func (s *SlackUserRequester) GetUserInformation(ctx context.Context, userId string) (*models.SlackUser, error) {
	rsp, err := s.client.GetUserInfoWithResponse(ctx, &clients.GetUserInfoParams{User: userId})
	if err != nil {
		return nil, err
	}
	if rsp.JSON200 == nil || !rsp.JSON200.Ok {
		return nil, helpers.SlackError("get the user info", rsp.StatusCode(), rsp.Body)
	}

	return &models.SlackUser{
		Id:       userId,
		Name:     rsp.JSON200.User.Name,
		RealName: rsp.JSON200.User.RealName,
	}, nil
}
