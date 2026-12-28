package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
)

type ListConversationsInterface interface {
	List(
		ctx context.Context,
		request *requests.ListConversationsRequest,
	) (*responses.ListBrokerConversationsResponse, error)
}

type ListConversations struct {
	conversationBroker interfaces.ConversationBrokerInterface
}

func NewListConversations(
	conversationBroker interfaces.ConversationBrokerInterface,
) *ListConversations {
	return &ListConversations{conversationBroker: conversationBroker}
}

func (uc *ListConversations) List(
	ctx context.Context,
	request *requests.ListConversationsRequest,
) (*responses.ListBrokerConversationsResponse, error) {
	request.Sanitize()

	source, err := uc.conversationBroker.ListConversations(ctx, request.Page, request.ElementsPerPage)
	if err != nil {
		return nil, err
	}

	return responses.ListBrokerConversationsResponseFromBroker(source), nil
}
