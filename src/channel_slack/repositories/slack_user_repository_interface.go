package repositories

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	runtime_common_repositories "github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
)

type SlackUserRepositoryInterface interface {
	Save(ctx context.Context, entity *models.SlackUser) (*models.SlackUser, error)
	// CreateIfMissing keeps the stored row when the user exists; it waits for a concurrent creation to end.
	CreateIfMissing(ctx context.Context, entity *models.SlackUser) error
	GetById(
		ctx context.Context,
		id string,
		options ...runtime_common_repositories.ReadOption,
	) (*models.SlackUser, error)
	ListByIds(ctx context.Context, ids []string) ([]*models.SlackUser, error)
	GetByPairedHumanAgent(
		ctx context.Context,
		collectionAddress string,
		collectionTokenId uint64,
	) (*models.SlackUser, error)
}
