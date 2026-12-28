package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/src/common/recovery"
	"github.com/6022-labs/agentic-orchestrator/src/common/settings"
	gateway_configurations "github.com/6022-labs/agentic-orchestrator/src/gateway/configurations"
	gateway_http_runtime_configurations "github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/configurations"
	gateway_mvc_configurations "github.com/6022-labs/agentic-orchestrator/src/gateway_mvc/configurations"
	gateway_redis_configurations "github.com/6022-labs/agentic-orchestrator/src/gateway_redis/configurations"
	"github.com/knadh/koanf/v2"
	"go.uber.org/dig"
	"go.uber.org/zap"
)

const (
	hostSettingsKey = "gateway_host"
	defaultApiPort  = 3000
)

func ConfigureDI(config *koanf.Koanf) *dig.Container {
	container := dig.New()

	if err := container.Provide(func() *koanf.Koanf { return config }); err != nil {
		panic(err)
	}
	if err := container.Provide(recovery.NewPanicRecoverer); err != nil {
		panic(err)
	}
	if err := container.Provide(func(logger *zap.Logger, k *koanf.Koanf) *settings.HostSettings {
		return settings.NewHostSettings(logger, k, hostSettingsKey, defaultApiPort)
	}); err != nil {
		panic(err)
	}

	gateway_configurations.AddGatewayConfiguration(container)
	gateway_mvc_configurations.AddGatewayMvcConfiguration(container)
	gateway_redis_configurations.AddGatewayRedisConfiguration(container)
	gateway_http_runtime_configurations.AddGatewayHttpRuntimeConfiguration(container)

	return container
}
