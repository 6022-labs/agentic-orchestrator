package interfaces

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type AgentAddressRemovedEvent struct {
	BlockNumber       uint64
	CollectionAddress common.Address
	TokenId           *big.Int
	AddressType       string
	Value             string
}

func (e *AgentAddressRemovedEvent) ValidateAndSanitize() error {
	address := AgentAddress{AddressType: e.AddressType, Value: e.Value}
	if err := address.ValidateAndSanitize(); err != nil {
		return err
	}

	e.Value = address.Value
	return nil
}

type AgentAddressRemovedEventHandlerInterface interface {
	Handle(ctx context.Context, event *AgentAddressRemovedEvent) error
}
