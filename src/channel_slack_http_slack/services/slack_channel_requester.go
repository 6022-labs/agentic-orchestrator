package services

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/clients"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/helpers"
)

type SlackChannelRequester struct {
	client clients.ClientWithResponsesInterface
}

func NewSlackChannelRequester(
	client clients.ClientWithResponsesInterface,
) *SlackChannelRequester {
	return &SlackChannelRequester{
		client: client,
	}
}

func (s *SlackChannelRequester) GetChannelInformation(
	ctx context.Context,
	channelId string,
) (*interfaces.ChannelInformation, error) {
	info, err := s.client.GetConversationInfoWithResponse(ctx, &clients.GetConversationInfoParams{Channel: channelId})
	if err != nil {
		return nil, err
	}
	if info.JSON200 == nil || !info.JSON200.Ok {
		return nil, helpers.SlackError("get the conversation info", info.StatusCode(), info.Body)
	}

	members, err := s.client.GetConversationMembersWithResponse(
		ctx,
		&clients.GetConversationMembersParams{Channel: channelId},
	)
	if err != nil {
		return nil, err
	}
	if members.JSON200 == nil || !members.JSON200.Ok {
		return nil, helpers.SlackError("get the conversation members", members.StatusCode(), members.Body)
	}

	return &interfaces.ChannelInformation{
		Id:          channelId,
		UserIds:     members.JSON200.Members,
		Name:        info.JSON200.Channel.Name,
		Description: info.JSON200.Channel.Purpose.Value,
		IsMember:    info.JSON200.Channel.IsMember,
	}, nil
}

func (s *SlackChannelRequester) JoinChannel(ctx context.Context, channelId string) error {
	rsp, err := s.client.JoinConversationWithResponse(ctx, clients.JoinConversationRequest{Channel: channelId})
	if err != nil {
		return err
	}
	if rsp.JSON200 == nil || !rsp.JSON200.Ok {
		return helpers.SlackError("join the conversation", rsp.StatusCode(), rsp.Body)
	}

	return nil
}
