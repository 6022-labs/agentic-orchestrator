package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
)

type GetConversationInterface interface {
	Get(ctx context.Context, request *requests.ConversationByIdRequest) (*responses.BrokerConversationResponse, error)
}

type GetConversation struct {
	conversationAccessVerifier interfaces.ConversationAccessVerifierInterface
	conversationBroker         interfaces.ConversationBrokerInterface
}

func NewGetConversation(
	conversationAccessVerifier interfaces.ConversationAccessVerifierInterface,
	conversationBroker interfaces.ConversationBrokerInterface,
) *GetConversation {
	return &GetConversation{
		conversationAccessVerifier: conversationAccessVerifier,
		conversationBroker:         conversationBroker,
	}
}

func (uc *GetConversation) Get(
	ctx context.Context,
	request *requests.ConversationByIdRequest,
) (*responses.BrokerConversationResponse, error) {
	if err := request.Validate(); err != nil {
		return nil, err
	}
	callerId, err := helpers.RequireCallerId(ctx)
	if err != nil {
		return nil, err
	}

	if err := uc.conversationAccessVerifier.EnsureAccess(ctx,
		callerId,
		request.ConversationId,
	); err != nil {
		return nil, err
	}

	source, err := uc.conversationBroker.GetConversation(ctx, request.ConversationId)
	if err != nil {
		return nil, err
	}

	return responses.BrokerConversationResponseFromBroker(source), nil
}
