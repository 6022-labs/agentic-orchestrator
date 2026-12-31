package interfaces

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type MintProposalRemovedEvent struct {
	BlockNumber       uint64
	CollectionAddress common.Address
	Owner             common.Address
	ProposalId        *big.Int
}

type MintProposalRemovedEventHandlerInterface interface {
	Handle(ctx context.Context, event *MintProposalRemovedEvent) error
}
