package services

import (
	"context"
	"fmt"
	"net/http"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/mappings"
	"github.com/samber/lo"
)

type AgentDirectory struct {
	client clients.ClientWithResponsesInterface
}

func NewAgentDirectory(client clients.ClientWithResponsesInterface) *AgentDirectory {
	return &AgentDirectory{client: client}
}

func (r *AgentDirectory) ListAgents(
	ctx context.Context,
	request *interfaces.ListRegistryAgentsRequest,
) (*interfaces.DirectoryAgentPage, error) {
	params := &clients.GetAgentsParams{
		SortBy:        request.SortBy,
		SortDirection: request.SortDirection,
		IsMinted:      request.IsMinted,
	}
	if request.Page != nil {
		params.Page = lo.ToPtr(int(*request.Page))
	}
	if request.ElementsPerPage != nil {
		params.ElementsPerPage = lo.ToPtr(int(*request.ElementsPerPage))
	}

	rsp, err := r.client.GetAgentsWithResponse(ctx, params)
	if err != nil {
		return nil, err
	}
	if rsp.JSON200 == nil {
		return nil, fmt.Errorf("unexpected status code: %d, response: %s", rsp.StatusCode(), string(rsp.Body))
	}

	return (*mappings.ExternalListAgentsResponse)(rsp.JSON200).ToDomain(), nil
}

func (r *AgentDirectory) GetAgent(
	ctx context.Context,
	agentCollectionAddress string,
	agentCollectionTokenId uint64,
) (*interfaces.DirectoryAgent, error) {
	rsp, err := r.client.GetAgentAgentCollectionAddressAgentCollectionTokenIdWithResponse(
		ctx,
		agentCollectionAddress,
		int(agentCollectionTokenId),
	)
	if err != nil {
		return nil, err
	}
	if rsp.StatusCode() == http.StatusNotFound {
		return nil, nil
	}
	if rsp.JSON200 == nil {
		return nil, fmt.Errorf("unexpected status code: %d, response: %s", rsp.StatusCode(), string(rsp.Body))
	}

	return (*mappings.ExternalAgentResponse)(rsp.JSON200).ToDomain(), nil
}

func (r *AgentDirectory) ListAgentCollections(
	ctx context.Context,
) ([]*interfaces.DirectoryAgentCollection, error) {
	rsp, err := r.client.GetAgentCollectionsWithResponse(ctx)
	if err != nil {
		return nil, err
	}
	if rsp.JSON200 == nil {
		return nil, fmt.Errorf("unexpected status code: %d, response: %s", rsp.StatusCode(), string(rsp.Body))
	}

	collections := make([]*interfaces.DirectoryAgentCollection, len(*rsp.JSON200))
	for i := range *rsp.JSON200 {
		external := mappings.ExternalAgentCollectionResponse((*rsp.JSON200)[i])
		collections[i] = external.ToDomain()
	}
	return collections, nil
}
