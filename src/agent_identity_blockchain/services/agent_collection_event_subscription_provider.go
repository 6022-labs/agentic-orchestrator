package services

import (
	"context"
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/abi"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/clients"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/mappers"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
	"go.uber.org/dig"
	"go.uber.org/zap"
)

type AgentCollectionEventSubscriptionProvider struct {
	logger *zap.Logger
	client clients.SubscriptionClientInterface
	mapper mappers.AgentCollectionMapper
}

type NewAgentCollectionEventSubscriptionProviderParams struct {
	dig.In

	Logger *zap.Logger
	Client clients.SubscriptionClientInterface
}

func NewAgentCollectionEventSubscriptionProvider(
	params NewAgentCollectionEventSubscriptionProviderParams,
) *AgentCollectionEventSubscriptionProvider {
	return &AgentCollectionEventSubscriptionProvider{
		logger: params.Logger,
		client: params.Client,
	}
}

func (s *AgentCollectionEventSubscriptionProvider) StartAgentAttributeUpdatedSubscription(
	ctx context.Context,
	addresses []common.Address,
) (<-chan *interfaces.AgentAttributeUpdatedEvent, ethereum.Subscription, error) {
	abiSpec, err := abi.AgentCollectionV1MetaData.GetAbi()
	if err != nil {
		return nil, nil, err
	}

	eventDef, ok := abiSpec.Events["AgentAttributeUpdated"]
	if !ok {
		return nil, nil, fmt.Errorf("event AgentAttributeUpdated not found in AgentCollectionV1 ABI")
	}

	query := ethereum.FilterQuery{Topics: [][]common.Hash{{eventDef.ID}}, Addresses: addresses}
	subscriptionLogs := make(chan types.Log)
	sub, err := s.client.SubscribeFilterLogs(ctx, query, subscriptionLogs)
	if err != nil {
		return nil, nil, err
	}

	filterer, err := abi.NewAgentCollectionV1Filterer(common.Address{}, s.client)
	if err != nil {
		return nil, nil, err
	}

	logs := make(chan *interfaces.AgentAttributeUpdatedEvent, 64)

	wrappedSub := event.NewSubscription(func(quit <-chan struct{}) error {
		defer close(logs)
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-subscriptionLogs:
				parsedEvent, parseErr := filterer.ParseAgentAttributeUpdated(log)
				if parseErr != nil {
					return fmt.Errorf("failed to parse AgentAttributeUpdated log: %w", parseErr)
				}
				select {
				case logs <- s.mapper.ToAgentAttributeUpdatedEvent(parsedEvent):
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	})

	s.logger.Debug(
		"Subscribed to AgentCollection AgentAttributeUpdated events",
	)

	return logs, wrappedSub, nil
}

func (s *AgentCollectionEventSubscriptionProvider) StartAgentImageUpdatedSubscription(
	ctx context.Context,
	addresses []common.Address,
) (<-chan *interfaces.AgentImageUpdatedEvent, ethereum.Subscription, error) {
	abiSpec, err := abi.AgentCollectionV1MetaData.GetAbi()
	if err != nil {
		return nil, nil, err
	}

	eventDef, ok := abiSpec.Events["AgentImageUpdated"]
	if !ok {
		return nil, nil, fmt.Errorf("event AgentImageUpdated not found in AgentCollectionV1 ABI")
	}

	query := ethereum.FilterQuery{Topics: [][]common.Hash{{eventDef.ID}}, Addresses: addresses}
	subscriptionLogs := make(chan types.Log)
	sub, err := s.client.SubscribeFilterLogs(ctx, query, subscriptionLogs)
	if err != nil {
		return nil, nil, err
	}

	filterer, err := abi.NewAgentCollectionV1Filterer(common.Address{}, s.client)
	if err != nil {
		return nil, nil, err
	}

	logs := make(chan *interfaces.AgentImageUpdatedEvent, 64)

	wrappedSub := event.NewSubscription(func(quit <-chan struct{}) error {
		defer close(logs)
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-subscriptionLogs:
				parsedEvent, parseErr := filterer.ParseAgentImageUpdated(log)
				if parseErr != nil {
					return fmt.Errorf("failed to parse AgentImageUpdated log: %w", parseErr)
				}
				select {
				case logs <- s.mapper.ToAgentImageUpdatedEvent(parsedEvent):
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	})

	s.logger.Debug(
		"Subscribed to AgentCollection AgentImageUpdated events",
	)

	return logs, wrappedSub, nil
}

func (s *AgentCollectionEventSubscriptionProvider) StartAgentImageRemovedSubscription(
	ctx context.Context,
	addresses []common.Address,
) (<-chan *interfaces.AgentImageRemovedEvent, ethereum.Subscription, error) {
	abiSpec, err := abi.AgentCollectionV1MetaData.GetAbi()
	if err != nil {
		return nil, nil, err
	}

	eventDef, ok := abiSpec.Events["AgentImageRemoved"]
	if !ok {
		return nil, nil, fmt.Errorf("event AgentImageRemoved not found in AgentCollectionV1 ABI")
	}

	query := ethereum.FilterQuery{Topics: [][]common.Hash{{eventDef.ID}}, Addresses: addresses}
	subscriptionLogs := make(chan types.Log)
	sub, err := s.client.SubscribeFilterLogs(ctx, query, subscriptionLogs)
	if err != nil {
		return nil, nil, err
	}

	filterer, err := abi.NewAgentCollectionV1Filterer(common.Address{}, s.client)
	if err != nil {
		return nil, nil, err
	}

	logs := make(chan *interfaces.AgentImageRemovedEvent, 64)

	wrappedSub := event.NewSubscription(func(quit <-chan struct{}) error {
		defer close(logs)
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-subscriptionLogs:
				parsedEvent, parseErr := filterer.ParseAgentImageRemoved(log)
				if parseErr != nil {
					return fmt.Errorf("failed to parse AgentImageRemoved log: %w", parseErr)
				}
				select {
				case logs <- s.mapper.ToAgentImageRemovedEvent(parsedEvent):
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	})

	s.logger.Debug(
		"Subscribed to AgentCollection AgentImageRemoved events",
	)

	return logs, wrappedSub, nil
}

func (s *AgentCollectionEventSubscriptionProvider) StartMintProposalCreatedSubscription(
	ctx context.Context,
	addresses []common.Address,
) (<-chan *interfaces.MintProposalCreatedEvent, ethereum.Subscription, error) {
	abiSpec, err := abi.AgentCollectionV1MetaData.GetAbi()
	if err != nil {
		return nil, nil, err
	}

	eventDef, ok := abiSpec.Events["MintProposalCreated"]
	if !ok {
		return nil, nil, fmt.Errorf("event MintProposalCreated not found in AgentCollectionV1 ABI")
	}

	query := ethereum.FilterQuery{Topics: [][]common.Hash{{eventDef.ID}}, Addresses: addresses}
	subscriptionLogs := make(chan types.Log)
	sub, err := s.client.SubscribeFilterLogs(ctx, query, subscriptionLogs)
	if err != nil {
		return nil, nil, err
	}

	filterer, err := abi.NewAgentCollectionV1Filterer(common.Address{}, s.client)
	if err != nil {
		return nil, nil, err
	}

	logs := make(chan *interfaces.MintProposalCreatedEvent, 64)

	wrappedSub := event.NewSubscription(func(quit <-chan struct{}) error {
		defer close(logs)
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-subscriptionLogs:
				parsedEvent, parseErr := filterer.ParseMintProposalCreated(log)
				if parseErr != nil {
					return fmt.Errorf("failed to parse MintProposalCreated log: %w", parseErr)
				}
				select {
				case logs <- s.mapper.ToMintProposalCreatedEvent(parsedEvent):
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	})

	s.logger.Debug(
		"Subscribed to AgentCollection MintProposalCreated events",
	)

	return logs, wrappedSub, nil
}

func (s *AgentCollectionEventSubscriptionProvider) StartMintProposalRemovedSubscription(
	ctx context.Context,
	addresses []common.Address,
) (<-chan *interfaces.MintProposalRemovedEvent, ethereum.Subscription, error) {
	abiSpec, err := abi.AgentCollectionV1MetaData.GetAbi()
	if err != nil {
		return nil, nil, err
	}

	eventDef, ok := abiSpec.Events["MintProposalRemoved"]
	if !ok {
		return nil, nil, fmt.Errorf("event MintProposalRemoved not found in AgentCollectionV1 ABI")
	}

	query := ethereum.FilterQuery{Topics: [][]common.Hash{{eventDef.ID}}, Addresses: addresses}
	subscriptionLogs := make(chan types.Log)
	sub, err := s.client.SubscribeFilterLogs(ctx, query, subscriptionLogs)
	if err != nil {
		return nil, nil, err
	}

	filterer, err := abi.NewAgentCollectionV1Filterer(common.Address{}, s.client)
	if err != nil {
		return nil, nil, err
	}

	logs := make(chan *interfaces.MintProposalRemovedEvent, 64)

	wrappedSub := event.NewSubscription(func(quit <-chan struct{}) error {
		defer close(logs)
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-subscriptionLogs:
				parsedEvent, parseErr := filterer.ParseMintProposalRemoved(log)
				if parseErr != nil {
					return fmt.Errorf("failed to parse MintProposalRemoved log: %w", parseErr)
				}
				select {
				case logs <- s.mapper.ToMintProposalRemovedEvent(parsedEvent):
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	})

	s.logger.Debug(
		"Subscribed to AgentCollection MintProposalRemoved events",
	)

	return logs, wrappedSub, nil
}

func (s *AgentCollectionEventSubscriptionProvider) StartAgentAddressAddedSubscription(
	ctx context.Context,
	addresses []common.Address,
) (<-chan *interfaces.AgentAddressAddedEvent, ethereum.Subscription, error) {
	abiSpec, err := abi.AgentCollectionV1MetaData.GetAbi()
	if err != nil {
		return nil, nil, err
	}

	eventDef, ok := abiSpec.Events["AgentAddressAdded"]
	if !ok {
		return nil, nil, fmt.Errorf("event AgentAddressAdded not found in AgentCollectionV1 ABI")
	}

	query := ethereum.FilterQuery{Topics: [][]common.Hash{{eventDef.ID}}, Addresses: addresses}
	subscriptionLogs := make(chan types.Log)
	sub, err := s.client.SubscribeFilterLogs(ctx, query, subscriptionLogs)
	if err != nil {
		return nil, nil, err
	}

	filterer, err := abi.NewAgentCollectionV1Filterer(common.Address{}, s.client)
	if err != nil {
		return nil, nil, err
	}

	logs := make(chan *interfaces.AgentAddressAddedEvent, 64)

	wrappedSub := event.NewSubscription(func(quit <-chan struct{}) error {
		defer close(logs)
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-subscriptionLogs:
				parsedEvent, parseErr := filterer.ParseAgentAddressAdded(log)
				if parseErr != nil {
					return fmt.Errorf("failed to parse AgentAddressAdded log: %w", parseErr)
				}
				select {
				case logs <- s.mapper.ToAgentAddressAddedEvent(parsedEvent):
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	})

	s.logger.Debug(
		"Subscribed to AgentCollection AgentAddressAdded events",
	)

	return logs, wrappedSub, nil
}

func (s *AgentCollectionEventSubscriptionProvider) StartAgentAddressRemovedSubscription(
	ctx context.Context,
	addresses []common.Address,
) (<-chan *interfaces.AgentAddressRemovedEvent, ethereum.Subscription, error) {
	abiSpec, err := abi.AgentCollectionV1MetaData.GetAbi()
	if err != nil {
		return nil, nil, err
	}

	eventDef, ok := abiSpec.Events["AgentAddressRemoved"]
	if !ok {
		return nil, nil, fmt.Errorf("event AgentAddressRemoved not found in AgentCollectionV1 ABI")
	}

	query := ethereum.FilterQuery{Topics: [][]common.Hash{{eventDef.ID}}, Addresses: addresses}
	subscriptionLogs := make(chan types.Log)
	sub, err := s.client.SubscribeFilterLogs(ctx, query, subscriptionLogs)
	if err != nil {
		return nil, nil, err
	}

	filterer, err := abi.NewAgentCollectionV1Filterer(common.Address{}, s.client)
	if err != nil {
		return nil, nil, err
	}

	logs := make(chan *interfaces.AgentAddressRemovedEvent, 64)

	wrappedSub := event.NewSubscription(func(quit <-chan struct{}) error {
		defer close(logs)
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-subscriptionLogs:
				parsedEvent, parseErr := filterer.ParseAgentAddressRemoved(log)
				if parseErr != nil {
					return fmt.Errorf("failed to parse AgentAddressRemoved log: %w", parseErr)
				}
				select {
				case logs <- s.mapper.ToAgentAddressRemovedEvent(parsedEvent):
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	})

	s.logger.Debug(
		"Subscribed to AgentCollection AgentAddressRemoved events",
	)

	return logs, wrappedSub, nil
}

func (s *AgentCollectionEventSubscriptionProvider) StartMintedSubscription(
	ctx context.Context,
	addresses []common.Address,
) (<-chan *interfaces.MintedEvent, ethereum.Subscription, error) {
	abiSpec, err := abi.AgentCollectionV1MetaData.GetAbi()
	if err != nil {
		return nil, nil, err
	}

	eventDef, ok := abiSpec.Events["Minted"]
	if !ok {
		return nil, nil, fmt.Errorf("event Minted not found in AgentCollectionV1 ABI")
	}

	query := ethereum.FilterQuery{Topics: [][]common.Hash{{eventDef.ID}}, Addresses: addresses}
	subscriptionLogs := make(chan types.Log)
	sub, err := s.client.SubscribeFilterLogs(ctx, query, subscriptionLogs)
	if err != nil {
		return nil, nil, err
	}

	filterer, err := abi.NewAgentCollectionV1Filterer(common.Address{}, s.client)
	if err != nil {
		return nil, nil, err
	}

	logs := make(chan *interfaces.MintedEvent, 64)

	wrappedSub := event.NewSubscription(func(quit <-chan struct{}) error {
		defer close(logs)
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-subscriptionLogs:
				parsedEvent, parseErr := filterer.ParseMinted(log)
				if parseErr != nil {
					return fmt.Errorf("failed to parse Minted log: %w", parseErr)
				}
				select {
				case logs <- s.mapper.ToMintedEvent(parsedEvent):
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	})

	s.logger.Debug(
		"Subscribed to AgentCollection Minted events",
	)

	return logs, wrappedSub, nil
}

func (s *AgentCollectionEventSubscriptionProvider) StartTransferSubscription(
	ctx context.Context,
	addresses []common.Address,
) (<-chan *interfaces.TransferEvent, ethereum.Subscription, error) {
	abiSpec, err := abi.AgentCollectionV1MetaData.GetAbi()
	if err != nil {
		return nil, nil, err
	}

	eventDef, ok := abiSpec.Events["Transfer"]
	if !ok {
		return nil, nil, fmt.Errorf("event Transfer not found in AgentCollectionV1 ABI")
	}

	query := ethereum.FilterQuery{Topics: [][]common.Hash{{eventDef.ID}}, Addresses: addresses}
	subscriptionLogs := make(chan types.Log)
	sub, err := s.client.SubscribeFilterLogs(ctx, query, subscriptionLogs)
	if err != nil {
		return nil, nil, err
	}

	filterer, err := abi.NewAgentCollectionV1Filterer(common.Address{}, s.client)
	if err != nil {
		return nil, nil, err
	}

	logs := make(chan *interfaces.TransferEvent, 64)

	wrappedSub := event.NewSubscription(func(quit <-chan struct{}) error {
		defer close(logs)
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-subscriptionLogs:
				parsedEvent, parseErr := filterer.ParseTransfer(log)
				if parseErr != nil {
					return fmt.Errorf("failed to parse Transfer log: %w", parseErr)
				}
				select {
				case logs <- s.mapper.ToTransferEvent(parsedEvent):
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	})

	s.logger.Debug(
		"Subscribed to AgentCollection Transfer events",
	)

	return logs, wrappedSub, nil
}
