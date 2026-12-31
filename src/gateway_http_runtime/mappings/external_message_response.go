package mappings

import (
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/helpers"
	"github.com/samber/lo"
)

// ExternalMessageResponse is the broker's generated message wire shape, named locally to carry mapping.
type ExternalMessageResponse clients.ResponsesConversationMessageResponse

func (message *ExternalMessageResponse) ToDomain() *interfaces.BrokerMessage {
	if message == nil {
		return nil
	}
	return &interfaces.BrokerMessage{
		ID:             helpers.ParseUuid(message.Id),
		ConversationId: helpers.ParseUuid(message.ConversationId),
		ParticipantId:  helpers.ParseUuid(message.ParticipantId),
		Content:        lo.FromPtr(message.Content),
		CreatedAt:      helpers.ParseTime(message.CreatedAt),
	}
}
