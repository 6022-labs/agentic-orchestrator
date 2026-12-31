package repositories

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
)

type SlackMessageRepositoryInterface interface {
	// Create fails when the mapping exists, so a concurrent delivery of the same event is rolled back.
	Create(ctx context.Context, entity *models.SlackMessage) (*models.SlackMessage, error)
	GetBySlackIds(ctx context.Context, slackChannelId, slackMessageTs string) (*models.SlackMessage, error)
	UpdateChannelId(ctx context.Context, oldChannelId, newChannelId string) error
}
