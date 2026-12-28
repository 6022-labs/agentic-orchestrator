package configurations

import (
	agent_identity_configurations "github.com/6022-labs/agentic-orchestrator/src/agent_identity/configurations"
	agent_identity_blockchain_configurations "github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/configurations"
	agent_identity_listeners_configurations "github.com/6022-labs/agentic-orchestrator/src/agent_identity_listeners/configurations"
	agent_identity_mvc_configurations "github.com/6022-labs/agentic-orchestrator/src/agent_identity_mvc/configurations"
	agent_swarm_configurations "github.com/6022-labs/agentic-orchestrator/src/agent_swarm/configurations"
	agent_swarm_agent_identity_configurations "github.com/6022-labs/agentic-orchestrator/src/agent_swarm_agent_identity/configurations"
	agent_swarm_blockchain_configurations "github.com/6022-labs/agentic-orchestrator/src/agent_swarm_blockchain/configurations"
	agent_swarm_channel_slack_configurations "github.com/6022-labs/agentic-orchestrator/src/agent_swarm_channel_slack/configurations"
	agent_swarm_http_remote_agent_configurations "github.com/6022-labs/agentic-orchestrator/src/agent_swarm_http_remote_agent/configurations"
	agent_swarm_mvc_configurations "github.com/6022-labs/agentic-orchestrator/src/agent_swarm_mvc/configurations"
	channel_slack_configurations "github.com/6022-labs/agentic-orchestrator/src/channel_slack/configurations"
	channel_slack_settings "github.com/6022-labs/agentic-orchestrator/src/channel_slack/settings"
	channel_slack_agent_identity_configurations "github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_identity/configurations"
	channel_slack_agent_swarm_configurations "github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_swarm/configurations"
	channel_slack_http_slack_configurations "github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/configurations"
	channel_slack_mvc_configurations "github.com/6022-labs/agentic-orchestrator/src/channel_slack_mvc/configurations"
	"github.com/6022-labs/agentic-orchestrator/src/common/recovery"
	"github.com/6022-labs/agentic-orchestrator/src/common/settings"
	runtime_common_configurations "github.com/6022-labs/agentic-orchestrator/src/runtime_common/configurations"
	runtime_common_mvc_configurations "github.com/6022-labs/agentic-orchestrator/src/runtime_common_mvc/configurations"
	runtime_db_configurations "github.com/6022-labs/agentic-orchestrator/src/runtime_db/configurations"
	runtime_redis_configurations "github.com/6022-labs/agentic-orchestrator/src/runtime_redis/configurations"
	"github.com/knadh/koanf/v2"
	"go.uber.org/dig"
	"go.uber.org/zap"
)

const (
	hostSettingsKey      = "runtime_host"
	defaultApiPort       = 5001
	defaultListenAddress = "127.0.0.1"
)

func ConfigureDI(config *koanf.Koanf) *dig.Container {
	container := dig.New()

	if err := container.Provide(func() *koanf.Koanf { return config }); err != nil {
		panic(err)
	}
	if err := container.Provide(recovery.NewPanicRecoverer); err != nil {
		panic(err)
	}
	if err := container.Provide(newHostSettings); err != nil {
		panic(err)
	}

	// Shared infrastructure
	runtime_common_configurations.AddRuntimeCommonConfiguration(container)
	runtime_common_mvc_configurations.AddRuntimeCommonMvcConfiguration(container)
	runtime_db_configurations.AddRuntimeDbConfiguration(container)
	runtime_redis_configurations.AddRuntimeRedisConfiguration(container)

	// Agent identity
	agent_identity_configurations.AddAgentIdentityConfiguration(container)
	agent_identity_mvc_configurations.AddAgentIdentityMvcConfiguration(container)
	agent_identity_blockchain_configurations.AddAgentIdentityBlockchainConfiguration(container)
	agent_identity_listeners_configurations.AddAgentIdentityListenersConfiguration(container)

	// Agent swarm
	agent_swarm_configurations.AddAgentSwarmConfiguration(container)
	agent_swarm_mvc_configurations.AddAgentSwarmMvcConfiguration(container)
	agent_swarm_blockchain_configurations.AddAgentSwarmBlockchainConfiguration(container)
	agent_swarm_http_remote_agent_configurations.AddAgentSwarmHttpRemoteAgentConfiguration(container)
	agent_swarm_agent_identity_configurations.AddAgentSwarmAgentIdentityConfiguration(container)

	// Channels: each one is optional
	if config.Bool(channel_slack_settings.SlackSettingsKey + ".enabled") {
		addSlackChannel(container)
	}

	return container
}

func addSlackChannel(container *dig.Container) {
	channel_slack_configurations.AddChannelSlackConfiguration(container)
	channel_slack_mvc_configurations.AddChannelSlackMvcConfiguration(container)
	channel_slack_http_slack_configurations.AddChannelSlackHttpSlackConfiguration(container)
	channel_slack_agent_swarm_configurations.AddChannelSlackAgentSwarmConfiguration(container)
	channel_slack_agent_identity_configurations.AddChannelSlackAgentIdentityConfiguration(container)
	agent_swarm_channel_slack_configurations.AddAgentSwarmChannelSlackConfiguration(container)
}

// newHostSettings stays on loopback unless told otherwise: the runtime trusts whoever can reach it.
func newHostSettings(logger *zap.Logger, k *koanf.Koanf) *settings.HostSettings {
	hostSettings := settings.NewHostSettings(logger, k, hostSettingsKey, defaultApiPort)
	if hostSettings.ListenAddress == "" {
		hostSettings.ListenAddress = defaultListenAddress
	}
	return hostSettings
}
