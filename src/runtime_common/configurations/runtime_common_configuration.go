package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/src/runtime_common/metrics"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_common/services"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_common/settings"
	"go.uber.org/dig"
)

func AddRuntimeCommonConfiguration(container *dig.Container) {
	provideBlockchain(container)

	if err := container.Provide(settings.NewLeaseSettings); err != nil {
		panic(err)
	}
	if err := container.Provide(
		services.NewLeasedJobRunner,
		dig.As(new(interfaces.LeasedJobRunnerInterface)),
	); err != nil {
		panic(err)
	}
}

func provideBlockchain(container *dig.Container) {
	if err := container.Provide(settings.NewBlockchainSettings); err != nil {
		panic(err)
	}
	if err := container.Provide(settings.NewRpcNodeSettings); err != nil {
		panic(err)
	}
	if err := container.Provide(
		metrics.NewBlockchainRpcMetrics,
		dig.As(new(metrics_interfaces.BlockchainRpcMetricsInterface)),
	); err != nil {
		panic(err)
	}
}
