package interfaces

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type CollectionCreatedEvent struct {
	BlockNumber       uint64
	CollectionId      *big.Int
	CollectionAddress common.Address
	Name              string
	Symbol            string
}

type CollectionCreatedEventHandlerInterface interface {
	Handle(ctx context.Context, event *CollectionCreatedEvent) error
}
