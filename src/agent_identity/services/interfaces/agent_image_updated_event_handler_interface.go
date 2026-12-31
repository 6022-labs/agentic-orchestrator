package interfaces

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type AgentImageUpdatedEvent struct {
	BlockNumber       uint64
	CollectionAddress common.Address
	TokenId           *big.Int
	Key               common.Hash
	OldValue          string
	NewValue          string
}

type AgentImageUpdatedEventHandlerInterface interface {
	Handle(ctx context.Context, event *AgentImageUpdatedEvent) error
}
