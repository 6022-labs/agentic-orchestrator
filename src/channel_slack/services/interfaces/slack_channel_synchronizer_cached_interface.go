package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
)

type SlackChannelSynchronizerCachedInterface interface {
	Sync(ctx context.Context, channelId string) (*models.SlackChannel, error)
}
