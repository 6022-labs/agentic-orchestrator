package responses

import (
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/google/uuid"
)

// BrokerConversationResponse is the broker conversation projection re-exposed to the console.
type BrokerConversationResponse struct {
	ID          uuid.UUID  `json:"id"`
	BridgeId    uuid.UUID  `json:"bridgeId"`
	Description *string    `json:"description,omitempty"`
	Status      string     `json:"status"`
	ConcludedAt *time.Time `json:"concludedAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

func BrokerConversationResponseFromBroker(source *interfaces.BrokerConversation) *BrokerConversationResponse {
	if source == nil {
		return nil
	}
	return &BrokerConversationResponse{
		ID:          source.ID,
		BridgeId:    source.BridgeId,
		Description: source.Description,
		Status:      source.Status,
		ConcludedAt: source.ConcludedAt,
		CreatedAt:   source.CreatedAt,
		UpdatedAt:   source.UpdatedAt,
	}
}
