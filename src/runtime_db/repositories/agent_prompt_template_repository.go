package repositories

import (
	"context"

	"errors"

	"gorm.io/gorm"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
)

type AgentPromptTemplateRepository struct {
	AbstractRepository[models.AgentPromptTemplate]
}

func NewAgentPromptTemplateRepository(client *runtime_db.DatabaseClient) *AgentPromptTemplateRepository {
	return &AgentPromptTemplateRepository{
		AbstractRepository: *NewAbstractRepository[models.AgentPromptTemplate](client),
	}
}

func (r *AgentPromptTemplateRepository) GetByAgentAndKey(
	ctx context.Context,
	collectionAddress string,
	collectionTokenId uint64,
	key enums.AgentPromptTemplateKey,
) (*models.AgentPromptTemplate, error) {
	var entity models.AgentPromptTemplate
	err := r.client.GetDB(ctx).
		Where("collection_address = ?", collectionAddress).
		Where("collection_token_id = ?", collectionTokenId).
		Where("key = ?", key).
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
