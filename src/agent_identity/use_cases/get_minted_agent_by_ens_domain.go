package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/responses"
	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
)

type GetMintedAgentByEnsDomainInterface interface {
	Get(ctx context.Context, request *requests.GetAgentByEnsDomainRequest) (*responses.AgentResponse, error)
}

type GetMintedAgentByEnsDomain struct {
	agentRepository        repositories.AgentRepositoryInterface
	agentAddressRepository repositories.AgentAddressRepositoryInterface
}

func NewGetMintedAgentByEnsDomain(
	agentRepository repositories.AgentRepositoryInterface,
	agentAddressRepository repositories.AgentAddressRepositoryInterface,
) *GetMintedAgentByEnsDomain {
	return &GetMintedAgentByEnsDomain{
		agentRepository:        agentRepository,
		agentAddressRepository: agentAddressRepository,
	}
}

func (s *GetMintedAgentByEnsDomain) Get(
	ctx context.Context,
	request *requests.GetAgentByEnsDomainRequest,
) (*responses.AgentResponse, error) {
	request.Sanitize()

	agent, err := s.agentRepository.GetMintedByEnsDomain(ctx, request.EnsDomain)
	if err != nil {
		return nil, err
	}
	if agent == nil {
		return nil, errors.NewNotFoundError("agent_not_found", "Agent not found")
	}

	agentAddresses, err := s.agentAddressRepository.GetAllByAgentId(ctx, agent.ID)
	if err != nil {
		return nil, err
	}

	return responses.AgentResponseFromModel(agent, agentAddresses), nil
}
