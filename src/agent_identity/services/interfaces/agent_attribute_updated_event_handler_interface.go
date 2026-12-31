package interfaces

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type AgentAttributeUpdatedEvent struct {
	BlockNumber       uint64
	CollectionAddress common.Address
	TokenId           *big.Int
	Key               common.Hash
	OldValue          string
	NewValue          string
}

type AgentAttributeUpdatedEventHandlerInterface interface {
	Handle(ctx context.Context, event *AgentAttributeUpdatedEvent) error
}
