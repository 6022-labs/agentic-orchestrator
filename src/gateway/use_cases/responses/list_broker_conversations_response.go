package responses

import "github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"

type ListBrokerConversationsResponse struct {
	Page            uint                          `json:"page"`
	ElementsPerPage uint                          `json:"elementsPerPage"`
	TotalElements   uint                          `json:"totalElements"`
	Conversations   []*BrokerConversationResponse `json:"conversations"`
}

func ListBrokerConversationsResponseFromBroker(
	source *interfaces.BrokerConversationPage,
) *ListBrokerConversationsResponse {
	if source == nil {
		return nil
	}
	// A missing list stays null in the JSON, as the runtime sent it.
	var conversations []*BrokerConversationResponse
	if source.Conversations != nil {
		conversations = make([]*BrokerConversationResponse, len(source.Conversations))
		for i, item := range source.Conversations {
			conversations[i] = BrokerConversationResponseFromBroker(item)
		}
	}

	return &ListBrokerConversationsResponse{
		Page:            source.Page,
		ElementsPerPage: source.ElementsPerPage,
		TotalElements:   source.TotalElements,
		Conversations:   conversations,
	}
}
