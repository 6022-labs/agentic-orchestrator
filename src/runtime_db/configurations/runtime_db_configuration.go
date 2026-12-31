package configurations

import (
	agent_identity_repositories "github.com/6022-labs/agentic-orchestrator/src/agent_identity/repositories"
	agent_swarm_repositories "github.com/6022-labs/agentic-orchestrator/src/agent_swarm/repositories"
	channel_slack_repositories "github.com/6022-labs/agentic-orchestrator/src/channel_slack/repositories"
	runtime_common_repositories "github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/factories"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/metrics"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_db/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/services"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/settings"
	semconv "go.opentelemetry.io/otel/semconv/v1.34.0"
	"go.uber.org/dig"
	"go.uber.org/zap"
)

func AddRuntimeDbConfiguration(container *dig.Container) {
	provideInfrastructure(container)
	provideLeaseRepository(container)
	provideAgentIdentityRepositories(container)
	provideAgentSwarmRepositories(container)
	provideChannelSlackRepositories(container)
}

func provideInfrastructure(container *dig.Container) {
	if err := container.Provide(
		func() *metrics.DbQueryMetrics { return metrics.NewDbQueryMetrics(semconv.DBSystemNamePostgreSQL) },
		dig.As(new(metrics_interfaces.DbQueryMetricsInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(settings.NewDatabaseSettings); err != nil {
		panic(err)
	}
	if err := container.Provide(settings.NewMigrationsSettings); err != nil {
		panic(err)
	}
	if err := container.Provide(factories.NewDatabaseClientFactory); err != nil {
		panic(err)
	}
	if err := container.Provide(
		func(databaseClientFactory *factories.DatabaseClientFactory, logger *zap.Logger) *runtime_db.DatabaseClient {
			databaseClient, err := databaseClientFactory.CreateDatabaseClient()
			if err != nil {
				logger.Fatal("Failed to create database client", zap.Error(err))
			}
			return databaseClient
		},
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		services.NewUnitOfWorkFactory,
		dig.As(new(runtime_common_interfaces.UnitOfWorkFactoryInterface)),
	); err != nil {
		panic(err)
	}
}

func provideAgentIdentityRepositories(container *dig.Container) {
	if err := container.Provide(
		repositories.NewAgentRepository,
		dig.As(new(agent_identity_repositories.AgentRepositoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		repositories.NewAgentAddressRepository,
		dig.As(new(agent_identity_repositories.AgentAddressRepositoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		repositories.NewAgentCollectionRepository,
		dig.As(new(agent_identity_repositories.AgentCollectionRepositoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		repositories.NewSyncCheckpointRepository,
		dig.As(new(agent_identity_repositories.SyncCheckpointRepositoryInterface)),
	); err != nil {
		panic(err)
	}
}

func provideAgentSwarmRepositories(container *dig.Container) {
	if err := container.Provide(
		repositories.NewBridgeRepository,
		dig.As(new(agent_swarm_repositories.BridgeRepositoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		repositories.NewParticipantRepository,
		dig.As(new(agent_swarm_repositories.ParticipantRepositoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		repositories.NewConversationRepository,
		dig.As(new(agent_swarm_repositories.ConversationRepositoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		repositories.NewConversationParticipantRepository,
		dig.As(new(agent_swarm_repositories.ConversationParticipantRepositoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		repositories.NewConversationMemoryBindingRepository,
		dig.As(new(agent_swarm_repositories.ConversationMemoryBindingRepositoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		repositories.NewConversationMessageRepository,
		dig.As(new(agent_swarm_repositories.ConversationMessageRepositoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		repositories.NewAgentPromptTemplateRepository,
		dig.As(new(agent_swarm_repositories.AgentPromptTemplateRepositoryInterface)),
	); err != nil {
		panic(err)
	}
}

func provideChannelSlackRepositories(container *dig.Container) {
	if err := container.Provide(
		repositories.NewSlackUserRepository,
		dig.As(new(channel_slack_repositories.SlackUserRepositoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		repositories.NewSlackChannelRepository,
		dig.As(new(channel_slack_repositories.SlackChannelRepositoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		repositories.NewSlackAgentRepository,
		dig.As(new(channel_slack_repositories.SlackAgentRepositoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		repositories.NewSlackConversationRepository,
		dig.As(new(channel_slack_repositories.SlackConversationRepositoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		repositories.NewSlackMessageRepository,
		dig.As(new(channel_slack_repositories.SlackMessageRepositoryInterface)),
	); err != nil {
		panic(err)
	}
}

func provideLeaseRepository(container *dig.Container) {
	if err := container.Provide(
		repositories.NewLeaseRepository,
		dig.As(new(runtime_common_repositories.LeaseRepositoryInterface)),
	); err != nil {
		panic(err)
	}
}
