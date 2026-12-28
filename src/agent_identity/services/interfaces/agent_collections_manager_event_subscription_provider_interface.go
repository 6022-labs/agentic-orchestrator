package interfaces

import (
	"context"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

type AgentCollectionsManagerEventSubscriptionProviderInterface interface {
	StartCollectionCreatedSubscription(
		ctx context.Context,
		addresses []common.Address,
	) (<-chan *CollectionCreatedEvent, ethereum.Subscription, error)
}
