package repositories

import (
	"context"
	"errors"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ConversationMemoryBindingRepository struct {
	AbstractRepository[models.ConversationMemoryBinding]
}

func NewConversationMemoryBindingRepository(
	client *runtime_db.DatabaseClient,
) *ConversationMemoryBindingRepository {
	return &ConversationMemoryBindingRepository{
		AbstractRepository: *NewAbstractRepository[models.ConversationMemoryBinding](client),
	}
}

func (r *ConversationMemoryBindingRepository) GetByConversationAndParticipant(
	ctx context.Context,
	conversationId uuid.UUID,
	participantId uuid.UUID,
) (*models.ConversationMemoryBinding, error) {
	var entity models.ConversationMemoryBinding
	err := r.client.GetDB(ctx).
		Where("conversation_id = ? AND participant_id = ?", conversationId, participantId).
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

func (r *ConversationMemoryBindingRepository) Bind(
	ctx context.Context,
	binding *models.ConversationMemoryBinding,
) error {
	return r.client.GetDB(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "conversation_id"}, {Name: "participant_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"memory_session_id", "bound_at"}),
		}).
		Create(binding).
		Error
}
