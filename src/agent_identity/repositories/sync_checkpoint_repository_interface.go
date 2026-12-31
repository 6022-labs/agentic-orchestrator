package repositories

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models"
)

type SyncCheckpointRepositoryInterface interface {
	RepositoryInterface[models.SyncCheckpoint]
	Get(ctx context.Context) (*models.SyncCheckpoint, error)
	// Advance never moves back, and returns whether it moved.
	Advance(ctx context.Context, block uint64) (bool, error)
}
