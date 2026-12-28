package use_cases

import (
	"context"
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/responses"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
)

type RegisterAgentInterface interface {
	Register(ctx context.Context, request *requests.RegisterAgentRequest) (*responses.ParticipantResponse, error)
}

// RegisterAgent returns the known participant, or creates it from the identity domain.
type RegisterAgent struct {
	agentDirectory        interfaces.AgentDirectoryInterface
	participantRepository repositories.ParticipantRepositoryInterface
}

func NewRegisterAgent(
	agentDirectory interfaces.AgentDirectoryInterface,
	participantRepository repositories.ParticipantRepositoryInterface,
) *RegisterAgent {
	return &RegisterAgent{
		agentDirectory:        agentDirectory,
		participantRepository: participantRepository,
	}
}

func (uc *RegisterAgent) Register(
	ctx context.Context,
	request *requests.RegisterAgentRequest,
) (*responses.ParticipantResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	existing, err := uc.participantRepository.GetByCollectionAddressAndCollectionTokenId(ctx,
		request.CollectionAddress,
		request.CollectionTokenId,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to lookup agent participant: %w", err)
	}
	if existing != nil {
		return responses.ParticipantResponseFromModel(existing), nil
	}

	registryAgent, err := uc.agentDirectory.GetAgent(ctx, request.CollectionAddress, request.CollectionTokenId)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch agent from registry: %w", err)
	}
	if registryAgent == nil {
		agentKey := fmt.Sprintf("%s/%d", request.CollectionAddress, request.CollectionTokenId)
		return nil, cb_errors.NewNotFoundError("agent_not_found", "agent not found: "+agentKey)
	}

	participant := registryAgent.ToParticipant()
	participant.CollectionAddress = &request.CollectionAddress

	saved, err := uc.participantRepository.Save(ctx, participant)
	if err != nil {
		return nil, fmt.Errorf("failed to save agent participant: %w", err)
	}
	return responses.ParticipantResponseFromModel(saved), nil
}
