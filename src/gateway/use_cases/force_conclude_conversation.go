package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
)

type ForceConcludeConversationInterface interface {
	Conclude(ctx context.Context, request *requests.ConversationByIdRequest) error
}

type ForceConcludeConversation struct {
	conversationAccessVerifier interfaces.ConversationAccessVerifierInterface
	conversationBroker         interfaces.ConversationBrokerInterface
}

func NewForceConcludeConversation(
	conversationAccessVerifier interfaces.ConversationAccessVerifierInterface,
	conversationBroker interfaces.ConversationBrokerInterface,
) *ForceConcludeConversation {
	return &ForceConcludeConversation{
		conversationAccessVerifier: conversationAccessVerifier,
		conversationBroker:         conversationBroker,
	}
}

func (uc *ForceConcludeConversation) Conclude(ctx context.Context, request *requests.ConversationByIdRequest) error {
	if err := request.Validate(); err != nil {
		return err
	}
	callerId, err := helpers.RequireCallerId(ctx)
	if err != nil {
		return err
	}

	if err := uc.conversationAccessVerifier.EnsureAccess(ctx,
		callerId,
		request.ConversationId,
	); err != nil {
		return err
	}

	return uc.conversationBroker.ForceConcludeConversation(ctx, request.ConversationId)
}
