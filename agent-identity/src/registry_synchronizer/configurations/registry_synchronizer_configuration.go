package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/metrics"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/services"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/settings"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/traces"
	traces_interfaces "github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/traces/interfaces"
	"go.uber.org/dig"
)

func AddRegistrySynchronizerConfiguration(container *dig.Container) {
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

	// Services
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
}
