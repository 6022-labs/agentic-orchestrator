package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/samber/lo"
)

type ListAgentCollectionsInterface interface {
	List(ctx context.Context) ([]*responses.AgentCollectionResponse, error)
}

type ListAgentCollections struct {
	agentDirectory interfaces.AgentDirectoryInterface
}

func NewListAgentCollections(agentDirectory interfaces.AgentDirectoryInterface) *ListAgentCollections {
	return &ListAgentCollections{
		agentDirectory: agentDirectory,
	}
}

func (s *ListAgentCollections) List(ctx context.Context) ([]*responses.AgentCollectionResponse, error) {
	agentCollections, err := s.agentDirectory.ListAgentCollections(ctx)
	if err != nil {
		return nil, errors.NewUnavailableError("agent_registry_unavailable", "agent registry is unavailable", err)
	}

	return lo.Map(
		agentCollections,
		func(item *interfaces.DirectoryAgentCollection, _ int) *responses.AgentCollectionResponse {
			return responses.AgentCollectionResponseFromDirectory(item)
		},
	), nil
}
