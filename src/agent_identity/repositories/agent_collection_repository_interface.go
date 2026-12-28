package repositories

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models"
)

type AgentCollectionRepositoryInterface interface {
	RepositoryInterface[models.AgentCollection]
	GetAll(ctx context.Context) ([]*models.AgentCollection, error)
	GetByAddress(ctx context.Context, address string) (*models.AgentCollection, error)
}
