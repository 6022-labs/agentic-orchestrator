package interfaces

import (
	"context"

	"github.com/ethereum/go-ethereum/common"
)

type BlockEventsGapEnqueuerInterface interface {
	// EnqueueGapSinceCheckpoint must run once the listeners have subscribed.
	EnqueueGapSinceCheckpoint(ctx context.Context) error
	EnqueueCollectionsGapSince(ctx context.Context, fromBlock uint64, collectionAddresses []common.Address) error
}
