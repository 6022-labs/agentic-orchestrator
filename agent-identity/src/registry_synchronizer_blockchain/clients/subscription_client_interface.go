package clients

import (
	"context"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"
)

// SubscriptionClientInterface is the RPC surface live subscriptions need; *ethclient.Client satisfies it as-is.
type SubscriptionClientInterface interface {
	FilterLogs(ctx context.Context, query ethereum.FilterQuery) ([]types.Log, error)
	SubscribeFilterLogs(
		ctx context.Context,
		query ethereum.FilterQuery,
		logs chan<- types.Log,
	) (ethereum.Subscription, error)
}
