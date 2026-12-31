package interfaces

import (
	"context"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

type AgentCollectionEventSubscriptionProviderInterface interface {
	StartAgentAttributeUpdatedSubscription(
		ctx context.Context,
		addresses []common.Address,
	) (<-chan *AgentAttributeUpdatedEvent, ethereum.Subscription, error)
	StartAgentAddressAddedSubscription(
		ctx context.Context,
		addresses []common.Address,
	) (<-chan *AgentAddressAddedEvent, ethereum.Subscription, error)
	StartAgentAddressRemovedSubscription(
		ctx context.Context,
		addresses []common.Address,
	) (<-chan *AgentAddressRemovedEvent, ethereum.Subscription, error)
	StartAgentImageUpdatedSubscription(
		ctx context.Context,
		addresses []common.Address,
	) (<-chan *AgentImageUpdatedEvent, ethereum.Subscription, error)
	StartAgentImageRemovedSubscription(
		ctx context.Context,
		addresses []common.Address,
	) (<-chan *AgentImageRemovedEvent, ethereum.Subscription, error)

	StartMintProposalCreatedSubscription(
		ctx context.Context,
		addresses []common.Address,
	) (<-chan *MintProposalCreatedEvent, ethereum.Subscription, error)
	StartMintProposalRemovedSubscription(
		ctx context.Context,
		addresses []common.Address,
	) (<-chan *MintProposalRemovedEvent, ethereum.Subscription, error)
	StartMintedSubscription(
		ctx context.Context,
		addresses []common.Address,
	) (<-chan *MintedEvent, ethereum.Subscription, error)

	StartTransferSubscription(
		ctx context.Context,
		addresses []common.Address,
	) (<-chan *TransferEvent, ethereum.Subscription, error)
}
