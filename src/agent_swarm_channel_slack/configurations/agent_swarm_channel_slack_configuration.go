package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_channel_slack/services"
	"go.uber.org/dig"
)

func AddAgentSwarmChannelSlackConfiguration(container *dig.Container) {
	if err := container.Provide(
		services.NewSlackCompletionDeliveryStrategy,
		dig.Group("conversation_completion_delivery_strategies"),
		dig.As(new(interfaces.ConversationCompletionDeliveryStrategyInterface)),
	); err != nil {
		panic(err)
	}
}
