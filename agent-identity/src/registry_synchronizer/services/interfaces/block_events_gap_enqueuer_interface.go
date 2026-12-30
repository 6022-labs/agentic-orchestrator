package interfaces

import (
	"context"

	"github.com/ethereum/go-ethereum/common"
)

type BlockEventsGapEnqueuerInterface interface {
	// EnqueueGapSinceCheckpoint must run once the listeners have subscribed, with the dequeue daemon started.
	EnqueueGapSinceCheckpoint(ctx context.Context) error
	EnqueueCollectionsGapSince(ctx context.Context, fromBlock uint64, collectionAddresses []common.Address) error
}
