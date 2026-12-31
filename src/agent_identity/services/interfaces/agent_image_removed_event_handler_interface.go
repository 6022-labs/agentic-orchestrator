package interfaces

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type AgentImageRemovedEvent struct {
	BlockNumber       uint64
	CollectionAddress common.Address
	TokenId           *big.Int
	Key               common.Hash
}

type AgentImageRemovedEventHandlerInterface interface {
	Handle(ctx context.Context, event *AgentImageRemovedEvent) error
}
