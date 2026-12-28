package configurations

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_listeners"
	agent_swarm_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services/interfaces"
	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/dig"
)

const synchronizerLeaseName = "agent_identity_synchronizer"

// ConfigureDaemon starts the background work and stops it, drained, before the server shuts down.
func ConfigureDaemon(container *dig.Container) {
	err := container.Invoke(func(
		app *fiber.App,
		conversationProcessorDaemon agent_swarm_interfaces.ConversationProcessorDaemonInterface,
		leasedJobRunner runtime_common_interfaces.LeasedJobRunnerInterface,
		synchronizer *agent_identity_listeners.Synchronizer,
	) {
		ctx, cancel := context.WithCancel(context.Background())
		synchronizerStopped := make(chan struct{})
		go func() {
			defer close(synchronizerStopped)
			leasedJobRunner.Run(ctx, synchronizerLeaseName, synchronizer.Run)
		}()
		conversationProcessorDaemon.Start(ctx)

		app.Hooks().OnPreShutdown(func() error {
			cancel()
			conversationProcessorDaemon.Stop()
			<-synchronizerStopped
			return nil
		})
	})
	if err != nil {
		panic(err)
	}
}
