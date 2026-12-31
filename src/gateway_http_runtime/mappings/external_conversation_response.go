package mappings

import (
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/helpers"
)

// ExternalConversationResponse is the broker's generated conversation wire shape, named locally to carry mapping.
type ExternalConversationResponse clients.ResponsesConversationResponse

func (conversation *ExternalConversationResponse) ToDomain() *interfaces.BrokerConversation {
	if conversation == nil {
		return nil
	}

	var status string
	if conversation.Status != nil {
		status = string(*conversation.Status)
	}

	return &interfaces.BrokerConversation{
		ID:          helpers.ParseUuid(conversation.Id),
		BridgeId:    helpers.ParseUuid(conversation.BridgeId),
		Description: conversation.Description,
		Status:      status,
		ConcludedAt: helpers.ParseTimePtr(conversation.ConcludedAt),
		CreatedAt:   helpers.ParseTime(conversation.CreatedAt),
		UpdatedAt:   helpers.ParseTime(conversation.UpdatedAt),
	}
}
