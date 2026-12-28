package interfaces

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type TransferEvent struct {
	BlockNumber       uint64
	CollectionAddress common.Address
	From              common.Address
	To                common.Address
	TokenId           *big.Int
}

type TransferEventHandlerInterface interface {
	Handle(ctx context.Context, event *TransferEvent) error
}
