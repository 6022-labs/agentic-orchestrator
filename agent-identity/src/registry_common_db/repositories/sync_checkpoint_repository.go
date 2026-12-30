package repositories

import (
	"context"

	"errors"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common/db_clients"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SyncCheckpointRepository struct {
	*AbstractRepository[models.SyncCheckpoint]
	client db_clients.DatabaseClientInterface
}

func NewSyncCheckpointRepository(client db_clients.DatabaseClientInterface) *SyncCheckpointRepository {
	abstractRepository := NewAbstractRepository[models.SyncCheckpoint](client)

	return &SyncCheckpointRepository{
		client:             client,
		AbstractRepository: abstractRepository,
	}
}

func (r *SyncCheckpointRepository) Get(ctx context.Context) (*models.SyncCheckpoint, error) {
	checkpoint := &models.SyncCheckpoint{}

	tx := r.client.GetDB().WithContext(ctx).First(checkpoint)
	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if tx.Error != nil {
		return nil, tx.Error
	}

	return checkpoint, nil
}

func (r *SyncCheckpointRepository) Advance(ctx context.Context, block uint64) (bool, error) {
	tx := r.client.GetDB().WithContext(ctx).
		Model(&models.SyncCheckpoint{}).
		Where("block < ?", block).
		Update("block", block)
	if tx.Error != nil {
		return false, tx.Error
	}
	if tx.RowsAffected > 0 {
		return true, nil
	}

	checkpoint, err := r.Get(ctx)
	if err != nil || checkpoint != nil {
		return false, err
	}

	if _, err := r.Save(ctx, &models.SyncCheckpoint{ID: uuid.New(), Block: block}); err != nil {
		return false, err
	}

	return true, nil
}
