package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_swarm/services"
	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
	"go.uber.org/dig"
)

func AddChannelSlackAgentSwarmConfiguration(container *dig.Container) {
	if err := container.Provide(
		services.NewBridgeRegistrar,
		dig.Group("startup_tasks"),
		dig.As(new(runtime_common_interfaces.StartupTaskInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		services.NewConversationBroker,
		dig.As(new(interfaces.ConversationBrokerInterface)),
	); err != nil {
		panic(err)
	}
}
