package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_mvc"
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc/interfaces"
	"go.uber.org/dig"
)

func AddAgentIdentityMvcConfiguration(container *dig.Container) {
	if err := container.Provide(
		agent_identity_mvc.NewAgentController,
		dig.Group("controllers"),
		dig.As(new(interfaces.ControllerInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		agent_identity_mvc.NewAgentCollectionController,
		dig.Group("controllers"),
		dig.As(new(interfaces.ControllerInterface)),
	); err != nil {
		panic(err)
	}
}
