package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_listeners"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_listeners/metrics"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity_listeners/metrics/interfaces"
	"go.uber.org/dig"
)

func AddAgentIdentityListenersConfiguration(container *dig.Container) {
	// Metrics
	if err := container.Provide(
		metrics.NewChainEventMetrics,
		dig.As(new(metrics_interfaces.ChainEventMetricsInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(agent_identity_listeners.NewSynchronizer); err != nil {
		panic(err)
	}

	err := addAgentCollectionMintedListenerConfiguration(container)
	if err != nil {
		panic(err)
	}

	err = addAgentCollectionTransferListenerConfiguration(container)
	if err != nil {
		panic(err)
	}

	err = addAgentCollectionAgentAttributeUpdatedListenerConfiguration(container)
	if err != nil {
		panic(err)
	}

	err = addAgentCollectionAgentAddressAddedListenerConfiguration(container)
	if err != nil {
		panic(err)
	}

	err = addAgentCollectionAgentAddressRemovedListenerConfiguration(container)
	if err != nil {
		panic(err)
	}

	err = addAgentCollectionAgentImageUpdatedListenerConfiguration(container)
	if err != nil {
		panic(err)
	}

	err = addAgentCollectionAgentImageRemovedListenerConfiguration(container)
	if err != nil {
		panic(err)
	}

	err = addAgentCollectionMintProposalCreatedListenerConfiguration(container)
	if err != nil {
		panic(err)
	}

	err = addAgentCollectionMintProposalRemovedListenerConfiguration(container)
	if err != nil {
		panic(err)
	}

	err = addAgentCollectionsManagerCollectionCreatedListenerConfiguration(container)
	if err != nil {
		panic(err)
	}
}

func addAgentCollectionMintedListenerConfiguration(container *dig.Container) error {
	err := container.Provide(agent_identity_listeners.NewAgentCollectionMintedListener)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionMintedListener) interfaces.CollectionEventSubscriberInterface {
			return l
		},
		dig.Group("collection_event_subscribers"),
		dig.As(new(interfaces.CollectionEventSubscriberInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionMintedListener) interfaces.OnBlockProcessedHandlerInterface {
			return l
		},
		dig.Group("on_block_processed_handlers"),
		dig.As(new(interfaces.OnBlockProcessedHandlerInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionMintedListener) agent_identity_listeners.EventListenerInterface {
			return l
		},
		dig.Group("event_listeners"),
		dig.As(new(agent_identity_listeners.EventListenerInterface)),
	)
	if err != nil {
		return err
	}

	return nil
}

func addAgentCollectionTransferListenerConfiguration(container *dig.Container) error {
	err := container.Provide(agent_identity_listeners.NewAgentCollectionTransferListener)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionTransferListener) interfaces.CollectionEventSubscriberInterface {
			return l
		},
		dig.Group("collection_event_subscribers"),
		dig.As(new(interfaces.CollectionEventSubscriberInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionTransferListener) interfaces.OnBlockProcessedHandlerInterface {
			return l
		},
		dig.Group("on_block_processed_handlers"),
		dig.As(new(interfaces.OnBlockProcessedHandlerInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionTransferListener) agent_identity_listeners.EventListenerInterface {
			return l
		},
		dig.Group("event_listeners"),
		dig.As(new(agent_identity_listeners.EventListenerInterface)),
	)
	if err != nil {
		return err
	}

	return nil
}

func addAgentCollectionAgentAttributeUpdatedListenerConfiguration(container *dig.Container) error {
	err := container.Provide(agent_identity_listeners.NewAgentCollectionAgentAttributeUpdatedListener)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentAttributeUpdatedListener) interfaces.CollectionEventSubscriberInterface {
			return l
		},
		dig.Group("collection_event_subscribers"),
		dig.As(new(interfaces.CollectionEventSubscriberInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentAttributeUpdatedListener) interfaces.OnBlockProcessedHandlerInterface {
			return l
		},
		dig.Group("on_block_processed_handlers"),
		dig.As(new(interfaces.OnBlockProcessedHandlerInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentAttributeUpdatedListener) agent_identity_listeners.EventListenerInterface {
			return l
		},
		dig.Group("event_listeners"),
		dig.As(new(agent_identity_listeners.EventListenerInterface)),
	)
	if err != nil {
		return err
	}

	return nil
}

func addAgentCollectionAgentAddressAddedListenerConfiguration(container *dig.Container) error {
	err := container.Provide(agent_identity_listeners.NewAgentCollectionAgentAddressAddedListener)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentAddressAddedListener) interfaces.CollectionEventSubscriberInterface {
			return l
		},
		dig.Group("collection_event_subscribers"),
		dig.As(new(interfaces.CollectionEventSubscriberInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentAddressAddedListener) interfaces.OnBlockProcessedHandlerInterface {
			return l
		},
		dig.Group("on_block_processed_handlers"),
		dig.As(new(interfaces.OnBlockProcessedHandlerInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentAddressAddedListener) agent_identity_listeners.EventListenerInterface {
			return l
		},
		dig.Group("event_listeners"),
		dig.As(new(agent_identity_listeners.EventListenerInterface)),
	)
	if err != nil {
		return err
	}

	return nil
}

func addAgentCollectionAgentAddressRemovedListenerConfiguration(container *dig.Container) error {
	err := container.Provide(agent_identity_listeners.NewAgentCollectionAgentAddressRemovedListener)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentAddressRemovedListener) interfaces.CollectionEventSubscriberInterface {
			return l
		},
		dig.Group("collection_event_subscribers"),
		dig.As(new(interfaces.CollectionEventSubscriberInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentAddressRemovedListener) interfaces.OnBlockProcessedHandlerInterface {
			return l
		},
		dig.Group("on_block_processed_handlers"),
		dig.As(new(interfaces.OnBlockProcessedHandlerInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentAddressRemovedListener) agent_identity_listeners.EventListenerInterface {
			return l
		},
		dig.Group("event_listeners"),
		dig.As(new(agent_identity_listeners.EventListenerInterface)),
	)
	if err != nil {
		return err
	}

	return nil
}

func addAgentCollectionAgentImageUpdatedListenerConfiguration(container *dig.Container) error {
	err := container.Provide(agent_identity_listeners.NewAgentCollectionAgentImageUpdatedListener)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentImageUpdatedListener) agent_identity_listeners.EventListenerInterface {
			return l
		},
		dig.Group("event_listeners"),
		dig.As(new(agent_identity_listeners.EventListenerInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentImageUpdatedListener) interfaces.OnBlockProcessedHandlerInterface {
			return l
		},
		dig.Group("on_block_processed_handlers"),
		dig.As(new(interfaces.OnBlockProcessedHandlerInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentImageUpdatedListener) interfaces.CollectionEventSubscriberInterface {
			return l
		},
		dig.Group("collection_event_subscribers"),
		dig.As(new(interfaces.CollectionEventSubscriberInterface)),
	)
	if err != nil {
		return err
	}

	return nil
}

func addAgentCollectionAgentImageRemovedListenerConfiguration(container *dig.Container) error {
	err := container.Provide(agent_identity_listeners.NewAgentCollectionAgentImageRemovedListener)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentImageRemovedListener) agent_identity_listeners.EventListenerInterface {
			return l
		},
		dig.Group("event_listeners"),
		dig.As(new(agent_identity_listeners.EventListenerInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentImageRemovedListener) interfaces.OnBlockProcessedHandlerInterface {
			return l
		},
		dig.Group("on_block_processed_handlers"),
		dig.As(new(interfaces.OnBlockProcessedHandlerInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionAgentImageRemovedListener) interfaces.CollectionEventSubscriberInterface {
			return l
		},
		dig.Group("collection_event_subscribers"),
		dig.As(new(interfaces.CollectionEventSubscriberInterface)),
	)
	if err != nil {
		return err
	}

	return nil
}

func addAgentCollectionMintProposalCreatedListenerConfiguration(container *dig.Container) error {
	err := container.Provide(agent_identity_listeners.NewAgentCollectionMintProposalCreatedListener)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionMintProposalCreatedListener) interfaces.CollectionEventSubscriberInterface {
			return l
		},
		dig.Group("collection_event_subscribers"),
		dig.As(new(interfaces.CollectionEventSubscriberInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionMintProposalCreatedListener) interfaces.OnBlockProcessedHandlerInterface {
			return l
		},
		dig.Group("on_block_processed_handlers"),
		dig.As(new(interfaces.OnBlockProcessedHandlerInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionMintProposalCreatedListener) agent_identity_listeners.EventListenerInterface {
			return l
		},
		dig.Group("event_listeners"),
		dig.As(new(agent_identity_listeners.EventListenerInterface)),
	)
	if err != nil {
		return err
	}

	return nil
}

func addAgentCollectionMintProposalRemovedListenerConfiguration(container *dig.Container) error {
	err := container.Provide(agent_identity_listeners.NewAgentCollectionMintProposalRemovedListener)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionMintProposalRemovedListener) interfaces.CollectionEventSubscriberInterface {
			return l
		},
		dig.Group("collection_event_subscribers"),
		dig.As(new(interfaces.CollectionEventSubscriberInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionMintProposalRemovedListener) interfaces.OnBlockProcessedHandlerInterface {
			return l
		},
		dig.Group("on_block_processed_handlers"),
		dig.As(new(interfaces.OnBlockProcessedHandlerInterface)),
	)
	if err != nil {
		return err
	}

	err = container.Provide(
		func(l *agent_identity_listeners.AgentCollectionMintProposalRemovedListener) agent_identity_listeners.EventListenerInterface {
			return l
		},
		dig.Group("event_listeners"),
		dig.As(new(agent_identity_listeners.EventListenerInterface)),
	)
	if err != nil {
		return err
	}

	return nil
}

func addAgentCollectionsManagerCollectionCreatedListenerConfiguration(container *dig.Container) error {
	err := container.Provide(
		agent_identity_listeners.NewAgentCollectionsManagerCollectionCreatedListener,
		dig.As(new(agent_identity_listeners.EventListenerInterface)),
		dig.Group("event_listeners"),
	)
	if err != nil {
		return err
	}

	return nil
}
