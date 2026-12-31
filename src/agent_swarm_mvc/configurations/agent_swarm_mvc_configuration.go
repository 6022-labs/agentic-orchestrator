package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_mvc"
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc/interfaces"
	"go.uber.org/dig"
)

func AddAgentSwarmMvcConfiguration(container *dig.Container) {
	if err := container.Provide(
		agent_swarm_mvc.NewConversationsController,
		dig.Group("controllers"),
		dig.As(new(interfaces.ControllerInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		agent_swarm_mvc.NewPromptTemplatesController,
		dig.Group("controllers"),
		dig.As(new(interfaces.ControllerInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		agent_swarm_mvc.NewRemoteAgentsController,
		dig.Group("controllers"),
		dig.As(new(interfaces.ControllerInterface)),
	); err != nil {
		panic(err)
	}
}
