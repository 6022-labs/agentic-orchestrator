package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_agent_identity/services"
	"go.uber.org/dig"
)

func AddAgentSwarmAgentIdentityConfiguration(container *dig.Container) {
	if err := container.Provide(
		services.NewAgentDirectory,
		dig.As(new(interfaces.AgentDirectoryInterface)),
	); err != nil {
		panic(err)
	}
}
