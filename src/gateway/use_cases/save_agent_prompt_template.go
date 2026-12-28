package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
)

type SaveAgentPromptTemplateInterface interface {
	Save(
		ctx context.Context,
		request *requests.SaveAgentPromptTemplateRequest,
	) (*responses.AgentPromptTemplateResponse, error)
}

type SaveAgentPromptTemplate struct {
	agentAccessVerifier interfaces.AgentAccessVerifierInterface
	conversationBroker  interfaces.ConversationBrokerInterface
}

func NewSaveAgentPromptTemplate(
	agentAccessVerifier interfaces.AgentAccessVerifierInterface,
	conversationBroker interfaces.ConversationBrokerInterface,
) *SaveAgentPromptTemplate {
	return &SaveAgentPromptTemplate{
		agentAccessVerifier: agentAccessVerifier,
		conversationBroker:  conversationBroker,
	}
}

func (uc *SaveAgentPromptTemplate) Save(
	ctx context.Context,
	request *requests.SaveAgentPromptTemplateRequest,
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

	source, err := uc.conversationBroker.SaveAgentPromptTemplate(ctx,
		request.AgentCollectionAddress,
		request.AgentCollectionTokenId,
		request.Key,
		request.Content,
	)
	if err != nil {
		return nil, err
	}

	return responses.AgentPromptTemplateResponseFromBroker(source), nil
}
