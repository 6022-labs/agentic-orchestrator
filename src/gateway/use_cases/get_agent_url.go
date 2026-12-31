package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
)

type GetAgentUrlInterface interface {
	Get(ctx context.Context, request *requests.AgentByCollectionTokenIdRequest) (*responses.AgentUrlResponse, error)
}

type GetAgentUrl struct {
	agentDirectory     interfaces.AgentDirectoryInterface
	conversationBroker interfaces.ConversationBrokerInterface
}

func NewGetAgentUrl(
	agentDirectory interfaces.AgentDirectoryInterface,
	conversationBroker interfaces.ConversationBrokerInterface,
) *GetAgentUrl {
	return &GetAgentUrl{
		agentDirectory:     agentDirectory,
		conversationBroker: conversationBroker,
	}
}

func (uc *GetAgentUrl) Get(
	ctx context.Context,
	request *requests.AgentByCollectionTokenIdRequest,
) (*responses.AgentUrlResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	agent, err := uc.agentDirectory.GetAgent(
		ctx,
		request.AgentCollectionAddress,
		request.AgentCollectionTokenId,
	)
	if err != nil {
		return nil, errors.NewUnavailableError("agent_registry_unavailable", "agent registry is unavailable", err)
	}
	if agent == nil {
		return nil, errors.NewNotFoundError("agent_not_found", "agent not found: "+request.AgentCollectionAddress)
	}
	if agent.EnsDomain == "" {
		return nil, errors.NewNotFoundError(
			"agent_ens_domain_not_found",
			"agent has no ens domain: "+request.AgentCollectionAddress,
		)
	}

	url, err := uc.conversationBroker.GetAgentUrl(ctx, agent.EnsDomain)
	if err != nil {
		return nil, errors.NewUnavailableError("agent_url_unresolved", "agent url could not be resolved", err)
	}

	return responses.AgentUrlResponseFromBroker(url), nil
}
