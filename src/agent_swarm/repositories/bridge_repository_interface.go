package repositories

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/google/uuid"
)

type BridgeRepositoryInterface interface {
	Save(ctx context.Context, entity *models.Bridge) (*models.Bridge, error)
	GetById(ctx context.Context, id uuid.UUID) (*models.Bridge, error)
}
