package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/samber/lo"
)

type ListAgentsInterface interface {
	List(ctx context.Context, request *requests.ListAgentsRequest) (*responses.ListAgentsResponse, error)
}

type ListAgents struct {
	agentDirectory interfaces.AgentDirectoryInterface
}

func NewListAgents(agentDirectory interfaces.AgentDirectoryInterface) *ListAgents {
	return &ListAgents{agentDirectory: agentDirectory}
}

func (s *ListAgents) List(
	ctx context.Context,
	request *requests.ListAgentsRequest,
) (*responses.ListAgentsResponse, error) {
	request.Sanitize()

	registryResponse, err := s.agentDirectory.ListAgents(ctx, &interfaces.ListRegistryAgentsRequest{
		Page:            request.Page,
		SortBy:          lo.ToPtr(request.SortBy.String()),
		SortDirection:   request.SortDirection.ToDatabaseDirection(),
		ElementsPerPage: request.ElementsPerPage,
		IsMinted:        request.IsMinted,
	})
	if err != nil {
		return nil, errors.NewUnavailableError("agent_registry_unavailable", "agent registry is unavailable", err)
	}

	return responses.ListAgentsResponseFromDirectory(registryResponse), nil
}
