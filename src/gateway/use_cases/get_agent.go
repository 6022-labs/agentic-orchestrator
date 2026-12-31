package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
)

type GetAgentInterface interface {
	Get(ctx context.Context, request *requests.AgentByCollectionTokenIdRequest) (*responses.AgentResponse, error)
}

type GetAgent struct {
	agentDirectory interfaces.AgentDirectoryInterface
}

func NewGetAgent(agentDirectory interfaces.AgentDirectoryInterface) *GetAgent {
	return &GetAgent{agentDirectory: agentDirectory}
}

func (s *GetAgent) Get(
	ctx context.Context,
	request *requests.AgentByCollectionTokenIdRequest,
) (*responses.AgentResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	agent, err := s.agentDirectory.GetAgent(ctx,
		request.AgentCollectionAddress,
		request.AgentCollectionTokenId,
	)
	if err != nil {
		return nil, errors.NewUnavailableError("agent_registry_unavailable", "agent registry is unavailable", err)
	}
	if agent == nil {
		return nil, errors.NewNotFoundError("agent_not_found", "agent not found")
	}

	return responses.AgentResponseFromDirectory(agent), nil
}
