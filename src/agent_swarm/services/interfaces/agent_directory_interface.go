package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
)

// AgentDirectoryInterface is the broker's outbound port to the
// agent-identity registry. Returns nil (no error) when the agent is not found.
type AgentDirectoryInterface interface {
	GetAgent(ctx context.Context, collectionAddress string, collectionTokenId uint64) (*models.RegistryAgent, error)
	GetMintedAgentByEnsDomain(ctx context.Context, ensDomain string) (*models.RegistryAgent, error)
}
