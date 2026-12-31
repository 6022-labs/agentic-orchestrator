package mappings

import (
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/helpers"
	"github.com/samber/lo"
)

// ExternalParticipantResponse is the broker's generated participant wire shape, named locally to carry mapping.
type ExternalParticipantResponse clients.ResponsesParticipantResponse

func (participant *ExternalParticipantResponse) ToDomain() *interfaces.BrokerParticipant {
	if participant == nil {
		return nil
	}

	var collectionTokenId *uint64
	if participant.CollectionTokenId != nil {
		collectionTokenId = lo.ToPtr(uint64(*participant.CollectionTokenId))
	}

	return &interfaces.BrokerParticipant{
		ID:                helpers.ParseUuid(participant.Id),
		CollectionAddress: participant.CollectionAddress,
		CollectionTokenId: collectionTokenId,
		EnsDomain:         participant.EnsDomain,
		DisplayName:       participant.DisplayName,
	}
}
