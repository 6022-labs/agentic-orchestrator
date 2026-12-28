package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/metrics"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/settings"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/traces"
	traces_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/traces/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases"
	"go.uber.org/dig"
)

func AddChannelSlackConfiguration(container *dig.Container) {
	err := container.Provide(func() metrics_interfaces.ChannelMetricsInterface {
		return metrics.NewChannelMetrics(metrics_interfaces.PlatformSlack)
	})
	if err != nil {
		panic(err)
	}

	err = container.Provide(func() traces_interfaces.ChannelTracerInterface {
		return traces.NewChannelTracer(metrics_interfaces.PlatformSlack)
	})
	if err != nil {
		panic(err)
	}

	// Settings
	err = container.Provide(settings.NewSlackSettings)
	if err != nil {
		panic(err)
	}

	// Services
	err = container.Provide(
		services.NewWalletOwnershipChallenge,
		dig.As(new(interfaces.WalletOwnershipChallengeInterface)),
	)
	if err != nil {
		panic(err)
	}

	// Settings
	err = container.Provide(settings.NewCacheSettings)
	if err != nil {
		panic(err)
	}

	err = container.Provide(settings.NewVerifyWalletOwnershipSettings)
	if err != nil {
		panic(err)
	}

	// Services
	err = container.Provide(
		services.NewSlackChannelSynchronizer,
		dig.As(new(interfaces.SlackChannelSynchronizerInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewBrokerMessageForwarder,
		dig.As(new(interfaces.BrokerMessageForwarderInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewSlackChannelSynchronizerCached,
		dig.As(new(interfaces.SlackChannelSynchronizerCachedInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewSlackAgentSynchronizer,
		dig.As(new(interfaces.SlackAgentSynchronizerInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewSlackUserSynchronizer,
		dig.As(new(interfaces.SlackUserSynchronizerInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		services.NewSlackUserSynchronizerCached,
		dig.As(new(interfaces.SlackUserSynchronizerCachedInterface)),
	)
	if err != nil {
		panic(err)
	}

	// Event handlers
	err = container.Provide(
		use_cases.NewHandleMessageCreated,
		dig.As(new(use_cases.HandleMessageCreatedInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewHandleMessageChanged,
		dig.As(new(use_cases.HandleMessageChangedInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewHandleMessageDeleted,
		dig.As(new(use_cases.HandleMessageDeletedInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewHandleChannelLeft,
		dig.As(new(use_cases.HandleChannelLeftInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewHandleChannelArchive,
		dig.As(new(use_cases.HandleChannelArchiveInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewHandleChannelCreated,
		dig.As(new(use_cases.HandleChannelCreatedInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewHandleChannelDeleted,
		dig.As(new(use_cases.HandleChannelDeletedInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewHandleChannelIdChanged,
		dig.As(new(use_cases.HandleChannelIdChangedInterface)),
	)
	if err != nil {
		panic(err)
	}

	// Command handlers
	err = container.Provide(
		use_cases.NewAddAgentToChannel,
		dig.As(new(use_cases.AddAgentToChannelInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewRemoveAgentFromChannel,
		dig.As(new(use_cases.RemoveAgentFromChannelInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewListAgentInChannel,
		dig.As(new(use_cases.ListAgentInChannelInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewVerifyWalletOwnership,
		dig.As(new(use_cases.VerifyWalletOwnershipInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewPairSlackUserToHumanAgent,
		dig.As(new(use_cases.PairSlackUserToHumanAgentInterface)),
	)
	if err != nil {
		panic(err)
	}

	// Use cases
	err = container.Provide(
		use_cases.NewSetWalletOwnershipToSlackUser,
		dig.As(new(use_cases.SetWalletOwnershipToSlackUserInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		use_cases.NewPostBrokerCompletionToSlack,
		dig.As(new(use_cases.PostBrokerCompletionToSlackInterface)),
	)
	if err != nil {
		panic(err)
	}
}
