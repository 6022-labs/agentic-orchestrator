package repositories

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	runtime_common_repositories "github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
	"github.com/google/uuid"
)

type ConversationRepositoryInterface interface {
	Save(ctx context.Context, entity *models.Conversation) (*models.Conversation, error)
	GetById(
		ctx context.Context,
		id uuid.UUID,
		options ...runtime_common_repositories.ReadOption,
	) (*models.Conversation, error)
	List(ctx context.Context, page, elementsPerPage uint) ([]*models.Conversation, error)
	Count(ctx context.Context) (uint, error)

	// ListProcessableForParticipant returns active conversations the given
	// participant should be considered for in the current swarm tick.
	// Facilitators are additionally throttled: a conversation is returned
	// only when the facilitator's last message in it is older than
	// facilitatorTickIntervalSeconds (or no message at all).
	ListProcessableForParticipant(
		ctx context.Context,
		participant *models.Participant,
		role *enums.ParticipantRole,
		facilitatorTickIntervalSeconds uint64,
	) ([]*models.Conversation, error)
}
