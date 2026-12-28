package mappings

import (
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
)

// ExternalListConversationsResponse is the broker's generated list wire shape, named locally to carry mapping.
type ExternalListConversationsResponse clients.ResponsesListConversationsResponse

func (response *ExternalListConversationsResponse) ToDomain() *interfaces.BrokerConversationPage {
	if response == nil {
		return nil
	}

	var conversations []*interfaces.BrokerConversation
	if response.Conversations != nil {
		conversations = make([]*interfaces.BrokerConversation, len(*response.Conversations))
		for i := range *response.Conversations {
			conversation := ExternalConversationResponse((*response.Conversations)[i])
			conversations[i] = conversation.ToDomain()
		}
	}

	out := &interfaces.BrokerConversationPage{Conversations: conversations}
	if response.Page != nil {
		out.Page = uint(*response.Page)
	}
	if response.ElementsPerPage != nil {
		out.ElementsPerPage = uint(*response.ElementsPerPage)
	}
	if response.TotalElements != nil {
		out.TotalElements = uint(*response.TotalElements)
	}
	return out
}
