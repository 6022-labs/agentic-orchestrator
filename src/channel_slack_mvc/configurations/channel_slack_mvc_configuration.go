package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_mvc"
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc/interfaces"
	"go.uber.org/dig"
)

func AddChannelSlackMvcConfiguration(container *dig.Container) {
	if err := container.Provide(
		channel_slack_mvc.NewEventHandlerController,
		dig.Group("controllers"),
		dig.As(new(interfaces.ControllerInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		channel_slack_mvc.NewCommandHandlerController,
		dig.Group("controllers"),
		dig.As(new(interfaces.ControllerInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		channel_slack_mvc.NewWalletController,
		dig.Group("controllers"),
		dig.As(new(interfaces.ControllerInterface)),
	); err != nil {
		panic(err)
	}
}
