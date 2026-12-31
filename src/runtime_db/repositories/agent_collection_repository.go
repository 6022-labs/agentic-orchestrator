package repositories

import (
	"context"

	"errors"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"gorm.io/gorm"
)

type AgentCollectionRepository struct {
	*AbstractRepository[models.AgentCollection]
	client *runtime_db.DatabaseClient
}

func NewAgentCollectionRepository(client *runtime_db.DatabaseClient) *AgentCollectionRepository {
	abstractRepository := NewAbstractRepository[models.AgentCollection](client)

	return &AgentCollectionRepository{
		client:             client,
		AbstractRepository: abstractRepository,
	}
}

func (r *AgentCollectionRepository) GetAll(ctx context.Context) ([]*models.AgentCollection, error) {
	collections := []*models.AgentCollection{}

	tx := r.client.GetDB(ctx).Find(&collections)
	if tx.Error != nil {
		return nil, tx.Error
	}

	return collections, nil
}

func (r *AgentCollectionRepository) GetByAddress(ctx context.Context, address string) (*models.AgentCollection, error) {
	collection := &models.AgentCollection{}

	tx := r.client.GetDB(ctx).Where("address = ?", address).First(collection)
	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if tx.Error != nil {
		return nil, tx.Error
	}

	return collection, nil
}
