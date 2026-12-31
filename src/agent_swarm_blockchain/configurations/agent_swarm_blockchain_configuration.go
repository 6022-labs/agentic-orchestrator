package configurations

import (
	service_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_blockchain/factories"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_blockchain/services"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_blockchain/settings"
	"go.uber.org/dig"
)

func AddAgentSwarmBlockchainConfiguration(container *dig.Container) {
	err := container.Provide(settings.NewAgentEnsRegistrySettings)
	if err != nil {
		panic(err)
	}

	err = container.Provide(factories.NewEthClient)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewEnsUrlResolver,
		dig.As(new(service_interfaces.EnsUrlResolverInterface)),
	)
	if err != nil {
		panic(err)
	}
}
