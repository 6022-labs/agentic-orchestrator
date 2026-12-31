package responses

import (
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/google/uuid"
)

// BrokerParticipantResponse is the broker participant projection re-exposed to the console.
type BrokerParticipantResponse struct {
	ID                uuid.UUID `json:"id"`
	CollectionAddress *string   `json:"collectionAddress,omitempty"`
	CollectionTokenId *uint64   `json:"collectionTokenId,omitempty"`
	EnsDomain         *string   `json:"ensDomain,omitempty"`
	DisplayName       *string   `json:"displayName,omitempty"`
}

func BrokerParticipantResponseFromBroker(source *interfaces.BrokerParticipant) *BrokerParticipantResponse {
	if source == nil {
		return nil
	}
	return &BrokerParticipantResponse{
		ID:                source.ID,
		CollectionAddress: source.CollectionAddress,
		CollectionTokenId: source.CollectionTokenId,
		EnsDomain:         source.EnsDomain,
		DisplayName:       source.DisplayName,
	}
}
