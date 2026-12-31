package configurations

import (
	common_metrics "github.com/6022-labs/agentic-orchestrator/src/common/metrics"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/common/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc"
	mvc_interfaces "github.com/6022-labs/agentic-orchestrator/src/common/mvc/interfaces"
	mvc_middlewares "github.com/6022-labs/agentic-orchestrator/src/common/mvc/middlewares"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_common_mvc"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_common_mvc/middlewares"
	"go.uber.org/dig"
)

func AddRuntimeCommonMvcConfiguration(container *dig.Container) {
	if err := container.Provide(func() metrics_interfaces.ApiRequestMetricsInterface {
		return common_metrics.NewApiRequestMetrics("agentic_orchestrator_runtime_api")
	}); err != nil {
		panic(err)
	}
	if err := container.Provide(mvc_middlewares.NewApiRequestMetricsMiddleware); err != nil {
		panic(err)
	}
	if err := container.Provide(mvc_middlewares.NewPanicRecoveryMiddleware); err != nil {
		panic(err)
	}
	if err := container.Provide(mvc.NewErrorWriter); err != nil {
		panic(err)
	}
	if err := container.Provide(middlewares.NewCallerContextMiddleware); err != nil {
		panic(err)
	}
	if err := container.Provide(
		runtime_common_mvc.NewReadinessController,
		dig.Group("controllers"),
		dig.As(new(mvc_interfaces.ControllerInterface)),
	); err != nil {
		panic(err)
	}
}
