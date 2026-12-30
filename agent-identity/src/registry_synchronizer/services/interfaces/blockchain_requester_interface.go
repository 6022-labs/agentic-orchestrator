package interfaces

import "context"

type BlockchainRequesterInterface interface {
	GetLatestBlockNumber(ctx context.Context) (*uint64, error)
	// GetLiveBlockNumber is the WebSocket node's head, which may be ahead of the latest.
	GetLiveBlockNumber(ctx context.Context) (*uint64, error)
}
