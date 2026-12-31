package repositories

import (
	"context"

	"errors"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"gorm.io/gorm"
)

type SlackMessageRepository struct {
	AbstractRepository[models.SlackMessage]
}

func NewSlackMessageRepository(client *runtime_db.DatabaseClient) *SlackMessageRepository {
	return &SlackMessageRepository{
		AbstractRepository: *NewAbstractRepository[models.SlackMessage](client),
	}
}

func (r *SlackMessageRepository) Create(
	ctx context.Context,
	entity *models.SlackMessage,
) (*models.SlackMessage, error) {
	if err := r.client.GetDB(ctx).Create(entity).Error; err != nil {
		return nil, err
	}
	return entity, nil
}

func (r *SlackMessageRepository) GetBySlackIds(
	ctx context.Context,
	slackChannelId, slackMessageTs string,
) (*models.SlackMessage, error) {
	var entity models.SlackMessage
	err := r.client.GetDB(ctx).
		Where("slack_channel_id = ? AND slack_message_ts = ?", slackChannelId, slackMessageTs).
		First(&entity).
		Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &entity, nil
}

func (r *SlackMessageRepository) UpdateChannelId(ctx context.Context, oldChannelId, newChannelId string) error {
	return r.client.GetDB(ctx).
		Model(&models.SlackMessage{}).
		Where("slack_channel_id = ?", oldChannelId).
		Update("slack_channel_id", newChannelId).
		Error
}
