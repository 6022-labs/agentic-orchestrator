package repositories

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
)

type AgentPromptTemplateRepositoryInterface interface {
	Save(ctx context.Context, entity *models.AgentPromptTemplate) (*models.AgentPromptTemplate, error)
	GetByAgentAndKey(
		ctx context.Context,
		collectionAddress string,
		collectionTokenId uint64,
		key enums.AgentPromptTemplateKey,
	) (*models.AgentPromptTemplate, error)
}
