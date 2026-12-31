package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/samber/lo"
)

type GetConversationMessagesInterface interface {
	Get(ctx context.Context, request *requests.ConversationByIdRequest) ([]*responses.BrokerMessageResponse, error)
}

type GetConversationMessages struct {
	conversationAccessVerifier interfaces.ConversationAccessVerifierInterface
	conversationBroker         interfaces.ConversationBrokerInterface
}

func NewGetConversationMessages(
	conversationAccessVerifier interfaces.ConversationAccessVerifierInterface,
	conversationBroker interfaces.ConversationBrokerInterface,
) *GetConversationMessages {
	return &GetConversationMessages{
		conversationAccessVerifier: conversationAccessVerifier,
		conversationBroker:         conversationBroker,
	}
}

func (uc *GetConversationMessages) Get(
	ctx context.Context,
	request *requests.ConversationByIdRequest,
) ([]*responses.BrokerMessageResponse, error) {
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

	messages, err := uc.conversationBroker.GetConversationMessages(ctx, request.ConversationId)
	if err != nil {
		return nil, err
	}

	return lo.Map(messages, func(item *interfaces.BrokerMessage, _ int) *responses.BrokerMessageResponse {
		return responses.BrokerMessageResponseFromBroker(item)
	}), nil
}
