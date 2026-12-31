package interfaces

import (
	"context"
)

type AgentCollectionsManagerBlockchainRequesterInterface interface {
	GetAgentCollectionsManagerCollectionCreatedEvent(
		ctx context.Context,
		from, to uint64,
	) ([]*CollectionCreatedEvent, error)
}
