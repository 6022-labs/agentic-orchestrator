package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
)

type GetAgentPromptTemplateInterface interface {
	Get(
		ctx context.Context,
		request *requests.GetAgentPromptTemplateRequest,
	) (*responses.AgentPromptTemplateResponse, error)
}

type GetAgentPromptTemplate struct {
	agentAccessVerifier interfaces.AgentAccessVerifierInterface
	conversationBroker  interfaces.ConversationBrokerInterface
}

func NewGetAgentPromptTemplate(
	agentAccessVerifier interfaces.AgentAccessVerifierInterface,
	conversationBroker interfaces.ConversationBrokerInterface,
) *GetAgentPromptTemplate {
	return &GetAgentPromptTemplate{
		agentAccessVerifier: agentAccessVerifier,
		conversationBroker:  conversationBroker,
	}
}

func (uc *GetAgentPromptTemplate) Get(
	ctx context.Context,
	request *requests.GetAgentPromptTemplateRequest,
) (*responses.AgentPromptTemplateResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}
	callerId, err := helpers.RequireCallerId(ctx)
	if err != nil {
		return nil, err
	}

	if err := uc.agentAccessVerifier.EnsureAccess(ctx,
		callerId,
		request.AgentCollectionAddress,
		request.AgentCollectionTokenId,
	); err != nil {
		return nil, err
	}

	source, err := uc.conversationBroker.GetAgentPromptTemplate(ctx,
		request.AgentCollectionAddress,
		request.AgentCollectionTokenId,
		request.Key,
	)
	if err != nil {
		return nil, err
	}

	return responses.AgentPromptTemplateResponseFromBroker(source), nil
}
