package use_cases

import (
	"context"
	"time"

	"fmt"

	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/repositories"
	channel_slack_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	traces_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/traces/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	"go.uber.org/zap"
)

type HandleChannelDeletedInterface interface {
	Handle(ctx context.Context, request *requests.ChannelDeletedRequest) error
}

type HandleChannelDeleted struct {
	channelMetrics metrics_interfaces.ChannelMetricsInterface
	channelTracer  traces_interfaces.ChannelTracerInterface

	logger                      *zap.Logger
	slackConversationRepository repositories.SlackConversationRepositoryInterface
	conversationBroker          channel_slack_interfaces.ConversationBrokerInterface
}

func NewHandleChannelDeleted(
	channelMetrics metrics_interfaces.ChannelMetricsInterface,
	channelTracer traces_interfaces.ChannelTracerInterface,
	logger *zap.Logger,
	slackConversationRepository repositories.SlackConversationRepositoryInterface,
	conversationBroker channel_slack_interfaces.ConversationBrokerInterface,
) *HandleChannelDeleted {
	return &HandleChannelDeleted{
		channelMetrics: channelMetrics,
		channelTracer:  channelTracer,

		logger:                      logger,
		slackConversationRepository: slackConversationRepository,
		conversationBroker:          conversationBroker,
	}
}

func (c *HandleChannelDeleted) Handle(ctx context.Context, request *requests.ChannelDeletedRequest) (err error) {
	ctx, span := c.channelTracer.StartEventHandling(ctx, "channel.deleted")
	start := time.Now()
	defer func() {
		outcome := metrics_interfaces.ChannelOutcomeHandled
		if err != nil {
			outcome = metrics_interfaces.ChannelOutcomeFailed
			span.Fail(err)
		}
		c.channelMetrics.RecordEvent(ctx, "channel.deleted", outcome, time.Since(start))
		span.End()
	}()

	conversations, err := c.slackConversationRepository.ListByChannelId(ctx, request.Event.Channel)
	if err != nil {
		return fmt.Errorf("failed to list slack conversations for channel %s: %w", request.Event.Channel, err)
	}

	for _, conversation := range conversations {
		if err := c.conversationBroker.ForceConcludeConversation(ctx,
			conversation.BrokerConversationID,
		); err != nil {
			return fmt.Errorf(
				"failed to force-conclude broker conversation %s: %w",
				conversation.BrokerConversationID,
				err,
			)
		}
	}

	c.logger.Info("Channel deleted event handled successfully",
		zap.String("channel_id", request.Event.Channel),
		zap.Int("conversationsConcluded", len(conversations)),
	)

	return nil
}
