package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
)

// RemoteAgentCardRequesterInterface fetches a node's /.well-known/6022 card.
type RemoteAgentCardRequesterInterface interface {
	// GetCard also returns the body verbatim — signature verification runs over those bytes.
	GetCard(ctx context.Context, agentUrl string) (*models.RemoteAgentCard, []byte, error)
}
