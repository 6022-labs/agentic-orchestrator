package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/metrics"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/settings"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/traces"
	traces_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/traces/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases"
	"go.uber.org/dig"
)

func AddAgentIdentityConfiguration(container *dig.Container) {
	// Metrics
	if err := container.Provide(
		metrics.NewSyncMetrics,
		dig.As(new(metrics_interfaces.SyncMetricsInterface)),
	); err != nil {
		panic(err)
	}

	// Traces
	if err := container.Provide(
		traces.NewSyncTracer,
		dig.As(new(traces_interfaces.SyncTracerInterface)),
	); err != nil {
		panic(err)
	}

	// Settings
	err := container.Provide(settings.NewSyncSettings)
	if err != nil {
		panic(err)
	}

	err = container.Provide(settings.NewDecentralizedDomainNameProviderSettings)
	if err != nil {
		panic(err)
	}

	// Services
	err = container.Provide(
		services.NewDecentralizedDomainNameBuilder,
		dig.As(new(interfaces.DecentralizedDomainNameBuilderInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewBlockEventsQueue,
		dig.As(new(interfaces.BlockEventsQueueInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewBlockFinalizer,
		dig.As(new(interfaces.BlockFinalizerInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewBlockEventsProcessor,
		dig.As(new(interfaces.BlockEventsProcessorInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewBlockEventsGapEnqueuer,
		dig.As(new(interfaces.BlockEventsGapEnqueuerInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewBlockEventsDequeueDaemon,
		dig.As(new(interfaces.BlockEventsDequeueDaemonInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewCollectionCreatedEventHandler,
		dig.As(new(interfaces.CollectionCreatedEventHandlerInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewMintedEventHandler,
		dig.As(new(interfaces.MintedEventHandlerInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewTransferEventHandler,
		dig.As(new(interfaces.TransferEventHandlerInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewAgentAttributeUpdatedEventHandler,
		dig.As(new(interfaces.AgentAttributeUpdatedEventHandlerInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewAgentAddressAddedEventHandler,
		dig.As(new(interfaces.AgentAddressAddedEventHandlerInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewAgentAddressRemovedEventHandler,
		dig.As(new(interfaces.AgentAddressRemovedEventHandlerInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewAgentImageUpdatedEventHandler,
		dig.As(new(interfaces.AgentImageUpdatedEventHandlerInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewAgentImageRemovedEventHandler,
		dig.As(new(interfaces.AgentImageRemovedEventHandlerInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewMintProposalCreatedEventHandler,
		dig.As(new(interfaces.MintProposalCreatedEventHandlerInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewMintProposalRemovedEventHandler,
		dig.As(new(interfaces.MintProposalRemovedEventHandlerInterface)),
	)
	if err != nil {
		panic(err)
	}

	// Use cases
	err = container.Provide(
		use_cases.NewGetAgent,
		dig.As(new(use_cases.GetAgentInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewListAgents,
		dig.As(new(use_cases.ListAgentsInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewListAgentCollections,
		dig.As(new(use_cases.ListAgentCollectionsInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewGetMintedAgentByEnsDomain,
		dig.As(new(use_cases.GetMintedAgentByEnsDomainInterface)),
	)
	if err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewHandleAgentAddressAdded,
		dig.As(new(use_cases.HandleAgentAddressAddedInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewHandleAgentAddressRemoved,
		dig.As(new(use_cases.HandleAgentAddressRemovedInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewHandleAgentAttributeUpdated,
		dig.As(new(use_cases.HandleAgentAttributeUpdatedInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewHandleAgentImageRemoved,
		dig.As(new(use_cases.HandleAgentImageRemovedInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewHandleAgentImageUpdated,
		dig.As(new(use_cases.HandleAgentImageUpdatedInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewHandleMintProposalCreated,
		dig.As(new(use_cases.HandleMintProposalCreatedInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewHandleMintProposalRemoved,
		dig.As(new(use_cases.HandleMintProposalRemovedInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewHandleMinted,
		dig.As(new(use_cases.HandleMintedInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewHandleTransfer,
		dig.As(new(use_cases.HandleTransferInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		use_cases.NewHandleCollectionCreated,
		dig.As(new(use_cases.HandleCollectionCreatedInterface)),
	); err != nil {
		panic(err)
	}
}
