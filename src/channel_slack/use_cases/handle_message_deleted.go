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

type HandleMessageDeletedInterface interface {
	Handle(ctx context.Context, request *requests.MessageDeletedRequest) error
}

type HandleMessageDeleted struct {
	channelMetrics metrics_interfaces.ChannelMetricsInterface
	channelTracer  traces_interfaces.ChannelTracerInterface

	logger                      *zap.Logger
	slackConversationRepository repositories.SlackConversationRepositoryInterface
	conversationBroker          channel_slack_interfaces.ConversationBrokerInterface
}

func NewHandleMessageDeleted(
	channelMetrics metrics_interfaces.ChannelMetricsInterface,
	channelTracer traces_interfaces.ChannelTracerInterface,
	logger *zap.Logger,
	slackConversationRepository repositories.SlackConversationRepositoryInterface,
	conversationBroker channel_slack_interfaces.ConversationBrokerInterface,
) *HandleMessageDeleted {
	return &HandleMessageDeleted{
		channelMetrics: channelMetrics,
		channelTracer:  channelTracer,

		logger:                      logger,
		slackConversationRepository: slackConversationRepository,
		conversationBroker:          conversationBroker,
	}
}

func (h *HandleMessageDeleted) Handle(ctx context.Context, request *requests.MessageDeletedRequest) (err error) {
	ctx, span := h.channelTracer.StartEventHandling(ctx, "message.deleted")
	start := time.Now()
	defer func() {
		outcome := metrics_interfaces.ChannelOutcomeHandled
		if err != nil {
			outcome = metrics_interfaces.ChannelOutcomeFailed
			span.Fail(err)
		}
		h.channelMetrics.RecordEvent(ctx, "message.deleted", outcome, time.Since(start))
		span.End()
	}()

	messageTs := request.Event.PreviousMessage.TS

	h.logger.Debug("Handling message deleted event", zap.String("message_ts", messageTs))

	conversation, err := h.slackConversationRepository.GetBySlackIds(ctx, request.Event.Channel, messageTs)
	if err != nil {
		return fmt.Errorf("failed to lookup slack conversation: %w", err)
	}
	if conversation == nil {
		return nil
	}

	if err := h.conversationBroker.ForceConcludeConversation(
		ctx,
		conversation.BrokerConversationID,
	); err != nil {
		return fmt.Errorf("failed to force-conclude broker conversation %s: %w", conversation.BrokerConversationID, err)
	}

	return nil
}
