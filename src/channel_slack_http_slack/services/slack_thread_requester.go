package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/clients"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/helpers"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/settings"
)

type SlackThreadRequester struct {
	client              clients.ClientWithResponsesInterface
	ipfsGatewaySettings *settings.IpfsGatewaySettings
}

func NewSlackThreadRequester(
	client clients.ClientWithResponsesInterface,
	ipfsGatewaySettings *settings.IpfsGatewaySettings,
) *SlackThreadRequester {
	return &SlackThreadRequester{
		client:              client,
		ipfsGatewaySettings: ipfsGatewaySettings,
	}
}

func (s *SlackThreadRequester) PushCompletionToThread(
	ctx context.Context,
	completion string,
	slackAgent *models.SlackAgent,
	slackChannelId, slackThreadId string,
) error {
	request := clients.PostMessageRequest{
		Channel:  slackChannelId,
		Text:     completion,
		ThreadTs: &slackThreadId,
	}

	if slackAgent != nil {
		request.Username = &slackAgent.EnsDomain

		metadataObj := map[string]interface{}{
			"event_type": interfaces.AGENT_MESSAGE_CREATED_METADATA_EVENT_TYPE,
			"event_payload": map[string]interface{}{
				"collection_token_address": slackAgent.CollectionAddress,
				"collection_token_id":      slackAgent.CollectionTokenId,
			},
		}

		metadataBytes, err := json.Marshal(metadataObj)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}

		metadataStr := string(metadataBytes)
		request.Metadata = &metadataStr
	}

	if slackAgent != nil && slackAgent.IconImageCid != nil {
		iconUrl := s.ipfsGatewaySettings.ImageUrl(*slackAgent.IconImageCid)
		request.IconUrl = &iconUrl
	}

	rsp, err := s.client.PostMessageWithResponse(ctx, request)
	if err != nil {
		return fmt.Errorf("failed to post message: %w", err)
	}
	if rsp.JSON200 == nil || !rsp.JSON200.Ok {
		return helpers.SlackError("post the message", rsp.StatusCode(), rsp.Body)
	}

	return nil
}
