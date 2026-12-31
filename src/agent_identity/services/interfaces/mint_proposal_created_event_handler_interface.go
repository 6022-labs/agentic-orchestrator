package interfaces

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type MintProposalCreatedEvent struct {
	BlockNumber       uint64
	CollectionAddress common.Address
	From              common.Address
	ProposalId        *big.Int
}

type MintProposalCreatedEventHandlerInterface interface {
	Handle(ctx context.Context, event *MintProposalCreatedEvent) error
}
