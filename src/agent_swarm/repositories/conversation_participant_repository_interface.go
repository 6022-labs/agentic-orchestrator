package repositories

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/google/uuid"
)

type ConversationParticipantRepositoryInterface interface {
	Save(ctx context.Context, entity *models.ConversationParticipant) (*models.ConversationParticipant, error)
	DeleteByConversationIdAndParticipantId(ctx context.Context, conversationId uuid.UUID, participantId uuid.UUID) error
}
