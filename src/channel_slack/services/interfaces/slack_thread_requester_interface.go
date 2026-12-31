package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
)

// AGENT_MESSAGE_CREATED_METADATA_EVENT_TYPE marks a message posted for an agent, so its echo event is recognized.
const AGENT_MESSAGE_CREATED_METADATA_EVENT_TYPE = "agent_message_created"

type SlackThreadRequesterInterface interface {
	PushCompletionToThread(
		ctx context.Context,
		completion string,
		slackAgent *models.SlackAgent,
		slackChannelId string,
		slackThreadId string,
	) error
}
