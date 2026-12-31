package services

import (
	"context"

	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services/interfaces"
)

// ParticipantRoleResolver reads the role from the registry, which owns the attributes.
type ParticipantRoleResolver struct {
	agentDirectory interfaces.AgentDirectoryInterface
}

func NewParticipantRoleResolver(
	agentDirectory interfaces.AgentDirectoryInterface,
) *ParticipantRoleResolver {
	return &ParticipantRoleResolver{
		agentDirectory: agentDirectory,
	}
}

func (r *ParticipantRoleResolver) Resolve(
	ctx context.Context,
	participant *models.Participant,
) (*enums.ParticipantRole, error) {
	if participant == nil || !participant.IsAgent() {
		return nil, nil
	}

	agent, err := r.agentDirectory.GetAgent(ctx,
		*participant.CollectionAddress,
		*participant.CollectionTokenId,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve role for participant %s: %w", participant.ID, err)
	}

	// An unknown agent gets the same default an unset attribute would.
	var attributes map[string]string
	if agent != nil {
		attributes = agent.Attributes
	}
	role := enums.ParticipantRoleFromAttributes(attributes)
	return &role, nil
}
