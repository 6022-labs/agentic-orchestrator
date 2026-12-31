package interfaces

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type MintedEvent struct {
	BlockNumber       uint64
	CollectionAddress common.Address
	To                common.Address
	TokenId           *big.Int
}

type MintedEventHandlerInterface interface {
	Handle(ctx context.Context, event *MintedEvent) error
}
