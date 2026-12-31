package repositories

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/google/uuid"
)

type SlackConversationRepositoryInterface interface {
	// Create fails when the mapping exists, so a concurrent delivery of the same event is rolled back.
	Create(ctx context.Context, entity *models.SlackConversation) (*models.SlackConversation, error)
	GetBySlackIds(ctx context.Context, slackChannelId, slackThreadTs string) (*models.SlackConversation, error)
	GetByBrokerConversationId(ctx context.Context, brokerConversationId uuid.UUID) (*models.SlackConversation, error)
	ListByChannelId(ctx context.Context, slackChannelId string) ([]*models.SlackConversation, error)
	UpdateChannelId(ctx context.Context, oldChannelId, newChannelId string) error
}
