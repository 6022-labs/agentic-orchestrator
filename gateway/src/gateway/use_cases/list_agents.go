package use_cases

import (
	"context"

	"github.com/samber/lo"

	"github.com/6022-labs/agentic-orchestrator/gateway/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/gateway/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/gateway/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/gateway/src/gateway/use_cases/responses"
)

type ListAgentsInterface interface {
	List(ctx context.Context, request *requests.ListAgentsRequest) (*responses.ListAgentsResponse, error)
}

type ListAgents struct {
	agentRegistryRequester interfaces.AgentRegistryRequesterInterface
}

func NewListAgents(agentRegistryRequester interfaces.AgentRegistryRequesterInterface) *ListAgents {
	return &ListAgents{agentRegistryRequester: agentRegistryRequester}
}

func (s *ListAgents) List(
	ctx context.Context,
	request *requests.ListAgentsRequest,
) (*responses.ListAgentsResponse, error) {
	request.Sanitize()

	registryResponse, err := s.agentRegistryRequester.ListAgents(ctx, &interfaces.ListRegistryAgentsRequest{
		Page:            request.Page,
		SortBy:          lo.ToPtr(request.SortBy.String()),
		SortDirection:   request.SortDirection.ToDatabaseDirection(),
		ElementsPerPage: request.ElementsPerPage,
		IsMinted:        request.IsMinted,
	})
	if err != nil {
		return nil, errors.NewUnavailableError("agent_registry_unavailable", "agent registry is unavailable", err)
	}

	return &responses.ListAgentsResponse{
		PaginateResponse: responses.PaginateResponse{
			Page:            registryResponse.Page,
			ElementsPerPage: registryResponse.ElementsPerPage,
			TotalElements:   registryResponse.TotalElements,
		},
		Agents: registryResponse.Agents,
	}, nil
}
