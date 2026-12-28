package use_cases

import (
	"context"
	"fmt"
	"time"

	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/repositories"
	traces_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/traces/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
	"go.uber.org/zap"
)

type HandleChannelIdChangedInterface interface {
	Handle(ctx context.Context, request *requests.ChannelIdChangedRequest) error
}

type HandleChannelIdChanged struct {
	channelMetrics metrics_interfaces.ChannelMetricsInterface
	channelTracer  traces_interfaces.ChannelTracerInterface

	logger                      *zap.Logger
	slackChannelRepository      repositories.SlackChannelRepositoryInterface
	slackConversationRepository repositories.SlackConversationRepositoryInterface
	slackMessageRepository      repositories.SlackMessageRepositoryInterface
	unitOfWorkFactory           runtime_common_interfaces.UnitOfWorkFactoryInterface
}

func NewHandleChannelIdChanged(
	channelMetrics metrics_interfaces.ChannelMetricsInterface,
	channelTracer traces_interfaces.ChannelTracerInterface,
	logger *zap.Logger,
	slackChannelRepository repositories.SlackChannelRepositoryInterface,
	slackConversationRepository repositories.SlackConversationRepositoryInterface,
	slackMessageRepository repositories.SlackMessageRepositoryInterface,
	unitOfWorkFactory runtime_common_interfaces.UnitOfWorkFactoryInterface,
) *HandleChannelIdChanged {
	return &HandleChannelIdChanged{
		channelMetrics: channelMetrics,
		channelTracer:  channelTracer,

		logger:                      logger,
		slackChannelRepository:      slackChannelRepository,
		slackConversationRepository: slackConversationRepository,
		slackMessageRepository:      slackMessageRepository,
		unitOfWorkFactory:           unitOfWorkFactory,
	}
}

func (c *HandleChannelIdChanged) Handle(ctx context.Context, request *requests.ChannelIdChangedRequest) (err error) {
	ctx, span := c.channelTracer.StartEventHandling(ctx, "channel.id_changed")
	start := time.Now()
	defer func() {
		outcome := metrics_interfaces.ChannelOutcomeHandled
		if err != nil {
			outcome = metrics_interfaces.ChannelOutcomeFailed
			span.Fail(err)
		}
		c.channelMetrics.RecordEvent(ctx, "channel.id_changed", outcome, time.Since(start))
		span.End()
	}()

	if err = c.moveChannel(ctx, request.Event.OldChannelId, request.Event.NewChannelId); err != nil {
		return err
	}

	c.logger.Info("Channel id changed event handled successfully",
		zap.String("old_channel_id", request.Event.OldChannelId),
		zap.String("new_channel_id", request.Event.NewChannelId),
	)

	return nil
}

// moveChannel takes the threads and messages along: no foreign key ties them to the channel.
func (c *HandleChannelIdChanged) moveChannel(ctx context.Context, oldId, newId string) error {
	unitOfWork, err := c.unitOfWorkFactory.Start(ctx)
	if err != nil {
		return fmt.Errorf("failed to start the unit of work: %w", err)
	}
	defer func() { _ = unitOfWork.Rollback() }()
	scopedCtx := unitOfWork.Context()

	if err := c.slackChannelRepository.UpdateId(scopedCtx, oldId, newId); err != nil {
		return fmt.Errorf("failed to update the channel id: %w", err)
	}
	if err := c.slackConversationRepository.UpdateChannelId(scopedCtx, oldId, newId); err != nil {
		return fmt.Errorf("failed to update the channel id of the conversations: %w", err)
	}
	if err := c.slackMessageRepository.UpdateChannelId(scopedCtx, oldId, newId); err != nil {
		return fmt.Errorf("failed to update the channel id of the messages: %w", err)
	}

	if err := unitOfWork.Commit(); err != nil {
		return fmt.Errorf("failed to commit the unit of work: %w", err)
	}
	return nil
}
