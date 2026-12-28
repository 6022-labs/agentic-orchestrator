package repositories

import (
	"context"

	"errors"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BridgeRepository struct {
	AbstractRepository[models.Bridge]
}

func NewBridgeRepository(client *runtime_db.DatabaseClient) *BridgeRepository {
	return &BridgeRepository{
		AbstractRepository: *NewAbstractRepository[models.Bridge](client),
	}
}

func (r *BridgeRepository) GetById(ctx context.Context, id uuid.UUID) (*models.Bridge, error) {
	var entity models.Bridge
	err := r.client.GetDB(ctx).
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
