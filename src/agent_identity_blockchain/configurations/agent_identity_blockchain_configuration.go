package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/clients"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/factories"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/services"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/settings"
	"go.uber.org/dig"
)

func AddAgentIdentityBlockchainConfiguration(container *dig.Container) {
	err := container.Provide(settings.NewAgentCollectionsManagerSettings)
	if err != nil {
		panic(err)
	}

	// Services (requesters)
	err = container.Provide(
		services.NewBlockchainRequester,
		dig.As(new(interfaces.BlockchainRequesterInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewAgentCollectionRequester,
		dig.As(new(interfaces.AgentCollectionBlockchainRequesterInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewAgentCollectionsManagerRequester,
		dig.As(new(interfaces.AgentCollectionsManagerBlockchainRequesterInterface)),
	)
	if err != nil {
		panic(err)
	}

	// Services (subscription providers)
	err = container.Provide(
		services.NewAgentCollectionEventSubscriptionProvider,
		dig.As(new(interfaces.AgentCollectionEventSubscriptionProviderInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewAgentCollectionsManagerEventSubscriptionProvider,
		dig.As(new(interfaces.AgentCollectionsManagerEventSubscriptionProviderInterface)),
	)
	if err != nil {
		panic(err)
	}

	// Clients
	err = container.Provide(
		clients.NewSubscriptionClient,
		dig.As(new(clients.SubscriptionClientInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(factories.NewHttpClient, dig.Name("http"))
	if err != nil {
		panic(err)
	}
}
