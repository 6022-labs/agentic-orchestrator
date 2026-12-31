package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/samber/lo"
)

type ListConversationParticipantsInterface interface {
	List(ctx context.Context, request *requests.ConversationByIdRequest) ([]*responses.BrokerParticipantResponse, error)
}

type ListConversationParticipants struct {
	conversationAccessVerifier interfaces.ConversationAccessVerifierInterface
	conversationBroker         interfaces.ConversationBrokerInterface
}

func NewListConversationParticipants(
	conversationAccessVerifier interfaces.ConversationAccessVerifierInterface,
	conversationBroker interfaces.ConversationBrokerInterface,
) *ListConversationParticipants {
	return &ListConversationParticipants{
		conversationAccessVerifier: conversationAccessVerifier,
		conversationBroker:         conversationBroker,
	}
}

func (uc *ListConversationParticipants) List(
	ctx context.Context,
	request *requests.ConversationByIdRequest,
) ([]*responses.BrokerParticipantResponse, error) {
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

	participants, err := uc.conversationBroker.ListConversationParticipants(ctx, request.ConversationId)
	if err != nil {
		return nil, err
	}

	return lo.Map(participants, func(item *interfaces.BrokerParticipant, _ int) *responses.BrokerParticipantResponse {
		return responses.BrokerParticipantResponseFromBroker(item)
	}), nil
}
