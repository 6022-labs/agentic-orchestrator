package repositories

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"github.com/google/uuid"
)

type ConversationParticipantRepository struct {
	AbstractRepository[models.ConversationParticipant]
}

func NewConversationParticipantRepository(
	client *runtime_db.DatabaseClient,
) *ConversationParticipantRepository {
	return &ConversationParticipantRepository{
		AbstractRepository: *NewAbstractRepository[models.ConversationParticipant](client),
	}
}

func (r *ConversationParticipantRepository) DeleteByConversationIdAndParticipantId(
	ctx context.Context,
	conversationId uuid.UUID,
	participantId uuid.UUID,
) error {
	return r.client.GetDB(ctx).
		Where("conversation_id = ? AND participant_id = ?", conversationId, participantId).
		Delete(&models.ConversationParticipant{}).
		Error
}
