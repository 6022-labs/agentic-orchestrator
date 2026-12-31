package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
)

type SlackUserSynchronizerCachedInterface interface {
	Sync(ctx context.Context, userId string) (*models.SlackUser, error)
}
