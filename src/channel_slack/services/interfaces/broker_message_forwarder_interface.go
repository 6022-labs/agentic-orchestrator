package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
)

type BrokerMessageForwarderInterface interface {
	Forward(
		ctx context.Context,
		slackChannel *models.SlackChannel,
		parentMessageTs, messageTs, content string,
		authorSlackUser *models.SlackUser,
		authorSlackAgent *models.SlackAgent,
	) error
}
