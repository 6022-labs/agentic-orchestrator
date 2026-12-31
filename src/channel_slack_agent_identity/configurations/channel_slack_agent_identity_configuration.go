package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_identity/services"
	"go.uber.org/dig"
)

func AddChannelSlackAgentIdentityConfiguration(container *dig.Container) {
	if err := container.Provide(
		services.NewAgentDirectory,
		dig.As(new(interfaces.AgentDirectoryInterface)),
	); err != nil {
		panic(err)
	}
}
