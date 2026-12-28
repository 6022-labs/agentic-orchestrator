package responses

import (
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/google/uuid"
)

// BrokerMessageResponse is the broker message projection re-exposed to the console.
type BrokerMessageResponse struct {
	ID             uuid.UUID `json:"id"`
	ConversationId uuid.UUID `json:"conversationId"`
	ParticipantId  uuid.UUID `json:"participantId"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"createdAt"`
}

func BrokerMessageResponseFromBroker(source *interfaces.BrokerMessage) *BrokerMessageResponse {
	if source == nil {
		return nil
	}
	return &BrokerMessageResponse{
		ID:             source.ID,
		ConversationId: source.ConversationId,
		ParticipantId:  source.ParticipantId,
		Content:        source.Content,
		CreatedAt:      source.CreatedAt,
	}
}
