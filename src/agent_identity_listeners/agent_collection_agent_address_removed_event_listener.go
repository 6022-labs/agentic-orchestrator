package agent_identity_listeners

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity_listeners/metrics/interfaces"
	runtime_common_settings "github.com/6022-labs/agentic-orchestrator/src/runtime_common/settings"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"go.uber.org/zap"
)

type AgentCollectionAgentAddressRemovedListener struct {
	*AbstractUpdatableSubscriptionListener

	logger *zap.Logger

	chainEventMetrics metrics_interfaces.ChainEventMetricsInterface
	chainId           uint64

	agentCollectionRepository                repositories.AgentCollectionRepositoryInterface
	handleAgentAddressRemoved                use_cases.HandleAgentAddressRemovedInterface
	agentCollectionEventSubscriptionProvider interfaces.AgentCollectionEventSubscriptionProviderInterface
}

func NewAgentCollectionAgentAddressRemovedListener(
	logger *zap.Logger,
	chainEventMetrics metrics_interfaces.ChainEventMetricsInterface,
	blockchainSettings *runtime_common_settings.BlockchainSettings,
	agentCollectionRepository repositories.AgentCollectionRepositoryInterface,
	handleAgentAddressRemoved use_cases.HandleAgentAddressRemovedInterface,
	agentCollectionEventSubscriptionProvider interfaces.AgentCollectionEventSubscriptionProviderInterface,
) *AgentCollectionAgentAddressRemovedListener {
	el := &AgentCollectionAgentAddressRemovedListener{
		logger: logger,

		chainEventMetrics: chainEventMetrics,
		chainId:           uint64(blockchainSettings.ChainId),

		agentCollectionRepository:                agentCollectionRepository,
		handleAgentAddressRemoved:                handleAgentAddressRemoved,
		agentCollectionEventSubscriptionProvider: agentCollectionEventSubscriptionProvider,
	}
	el.AbstractUpdatableSubscriptionListener = NewAbstractUpdatableSubscriptionListener(el.rebuildSubscription)

	return el
}

func (listener *AgentCollectionAgentAddressRemovedListener) Listen(ctx context.Context) error {
	return listener.AbstractUpdatableSubscriptionListener.Listen(ctx)
}

func (listener *AgentCollectionAgentAddressRemovedListener) SubscribeAll(ctx context.Context) error {
	listener.reset()

	collections, err := listener.agentCollectionRepository.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("failed to get agent collections: %w", err)
	}

	collectionAddresses := make([]common.Address, 0, len(collections))
	for _, collection := range collections {
		collectionAddresses = append(collectionAddresses, common.HexToAddress(collection.Address))
	}

	if len(collectionAddresses) == 0 {
		listener.logger.Info(
			"no agent collections found, skipping subscription to AgentCollection.AgentAddressRemoved events",
		)
		return nil
	}

	listener.mu.Lock()
	listener.trackedAddresses = append([]common.Address(nil), collectionAddresses...)
	addressesToSubscribe := append([]common.Address(nil), collectionAddresses...)
	listener.mu.Unlock()

	events, subscription, err := listener.agentCollectionEventSubscriptionProvider.StartAgentAddressRemovedSubscription(
		ctx,
		addressesToSubscribe,
	)
	if err != nil {
		return fmt.Errorf("failed to subscribe to AgentCollection.AgentAddressRemoved events: %w", err)
	}

	listener.mu.Lock()
	listener.subscription = subscription
	listener.mu.Unlock()

	listener.startSubscriptionHandler(ctx, subscription, events)
	listener.logger.Info(
		"subscribed to AgentCollection.AgentAddressRemoved events",
		zap.Int("collectionCount", len(addressesToSubscribe)),
	)

	return nil
}

func (listener *AgentCollectionAgentAddressRemovedListener) Subscribe(collectionAddress common.Address) error {
	listener.mu.Lock()
	if slices.Contains(listener.trackedAddresses, collectionAddress) {
		listener.mu.Unlock()
		return nil
	}
	listener.trackedAddresses = append(listener.trackedAddresses, collectionAddress)
	listener.mu.Unlock()

	listener.markNeedsRebuild()
	return nil
}

func (listener *AgentCollectionAgentAddressRemovedListener) rebuildSubscription(ctx context.Context) error {
	listener.mu.Lock()
	addressesToSubscribe := append([]common.Address(nil), listener.trackedAddresses...)
	listener.mu.Unlock()

	events, subscription, err := listener.agentCollectionEventSubscriptionProvider.StartAgentAddressRemovedSubscription(
		ctx,
		addressesToSubscribe,
	)
	if err != nil {
		return fmt.Errorf("failed to rebuild AgentCollection.AgentAddressRemoved subscription: %w", err)
	}

	listener.mu.Lock()
	if listener.subscription != nil {
		listener.oldSubscriptions = append(listener.oldSubscriptions, listener.subscription)
	}
	listener.subscription = subscription
	listener.mu.Unlock()

	listener.startSubscriptionHandler(ctx, subscription, events)
	listener.logger.Info(
		"rebuilt AgentCollection.AgentAddressRemoved subscription",
		zap.Int("collectionCount", len(addressesToSubscribe)),
	)
	return nil
}

func (listener *AgentCollectionAgentAddressRemovedListener) startSubscriptionHandler(ctx context.Context,
	subscription ethereum.Subscription,
	eventChan <-chan *interfaces.AgentAddressRemovedEvent,
) {
	listener.chainEventMetrics.RecordSubscriptionOpened(ctx, "AgentAddressRemoved", listener.chainId)
	listener.wg.Add(1)
	go func() {
		defer listener.wg.Done()
		defer listener.chainEventMetrics.RecordSubscriptionClosed(ctx, "AgentAddressRemoved", listener.chainId)

		for {
			select {
			case event, ok := <-eventChan:
				if !ok {
					// Wait for the subscription error.
					eventChan = nil
					continue
				}
				if event == nil {
					continue
				}

				start := time.Now()
				err := listener.handleAgentAddressRemoved.Handle(ctx, event)
				outcome := metrics_interfaces.ChainEventOutcomeHandled
				if err != nil {
					outcome = metrics_interfaces.ChainEventOutcomeFailed
					listener.logger.Error(
						"failed to handle AgentCollection.AgentAddressRemoved event",
						zap.Uint64("blockNumber", event.BlockNumber),
						zap.Error(err),
					)
				}
				listener.chainEventMetrics.RecordEvent(
					ctx,
					"AgentAddressRemoved",
					listener.chainId,
					outcome,
					time.Since(start),
				)

				listener.onBlockSeen(event.BlockNumber)
			case <-ctx.Done():
				return
			case err := <-subscription.Err():
				if err == nil {
					return
				}
				listener.chainEventMetrics.RecordSubscriptionError(ctx, "AgentAddressRemoved", listener.chainId)
				select {
				case listener.errCh <- fmt.Errorf("agent collection agent address removed subscription error: %w", err):
				default:
				}
				return
			}
		}
	}()
}
