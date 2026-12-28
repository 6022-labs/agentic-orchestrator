package repositories

import (
	"context"

	"errors"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	runtime_common_repositories "github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SlackUserRepository struct {
	AbstractRepository[models.SlackUser]
}

func NewSlackUserRepository(
	client *runtime_db.DatabaseClient,
) *SlackUserRepository {
	return &SlackUserRepository{
		AbstractRepository: *NewAbstractRepository[models.SlackUser](client),
	}
}

func (r *SlackUserRepository) CreateIfMissing(ctx context.Context, entity *models.SlackUser) error {
	return r.client.GetDB(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoNothing: true}).
		Create(entity).
		Error
}

func (r *SlackUserRepository) GetById(
	ctx context.Context,
	id string,
	options ...runtime_common_repositories.ReadOption,
) (*models.SlackUser, error) {
	var entity models.SlackUser
	err := r.client.GetDB(ctx, options...).
		Where("id = ?", id).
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

func (r *SlackUserRepository) ListByIds(ctx context.Context, ids []string) ([]*models.SlackUser, error) {
	if len(ids) == 0 {
		return []*models.SlackUser{}, nil
	}
	var entities []*models.SlackUser
	err := r.client.GetDB(ctx).
		Where("id IN ?", ids).
		Find(&entities).
		Error
	if err != nil {
		return nil, err
	}
	return entities, nil
}

func (r *SlackUserRepository) GetByPairedHumanAgent(
	ctx context.Context,
	collectionAddress string,
	collectionTokenId uint64,
) (*models.SlackUser, error) {
	var entity models.SlackUser
	err := r.client.GetDB(ctx).
		Where(
			"paired_human_agent_collection_address = ? AND paired_human_agent_collection_token_id = ?",
			collectionAddress,
			collectionTokenId,
		).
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
