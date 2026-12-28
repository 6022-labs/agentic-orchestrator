package use_cases

import (
	"context"
	"errors"
	"fmt"
	"time"

	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	traces_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/traces/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	common_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"go.uber.org/zap"
)

type RemoveAgentFromChannelInterface interface {
	Remove(ctx context.Context, request *requests.RemoveAgentFromChannelRequest) error
}

type RemoveAgentFromChannel struct {
	channelMetrics metrics_interfaces.ChannelMetricsInterface
	channelTracer  traces_interfaces.ChannelTracerInterface

	logger                      *zap.Logger
	slackAgentRepository        repositories.SlackAgentRepositoryInterface
	slackChannelSynchronizer    interfaces.SlackChannelSynchronizerInterface
	slackChannelRepository      repositories.SlackChannelRepositoryInterface
	slackConversationRepository repositories.SlackConversationRepositoryInterface
	conversationBroker          interfaces.ConversationBrokerInterface
	unitOfWorkFactory           runtime_common_interfaces.UnitOfWorkFactoryInterface
}

func NewRemoveAgentFromChannel(
	channelMetrics metrics_interfaces.ChannelMetricsInterface,
	channelTracer traces_interfaces.ChannelTracerInterface,
	logger *zap.Logger,
	slackAgentRepository repositories.SlackAgentRepositoryInterface,
	slackChannelRepository repositories.SlackChannelRepositoryInterface,
	slackChannelSynchronizer interfaces.SlackChannelSynchronizerInterface,
	slackConversationRepository repositories.SlackConversationRepositoryInterface,
	conversationBroker interfaces.ConversationBrokerInterface,
	unitOfWorkFactory runtime_common_interfaces.UnitOfWorkFactoryInterface,
) *RemoveAgentFromChannel {
	return &RemoveAgentFromChannel{
		channelMetrics: channelMetrics,
		channelTracer:  channelTracer,

		logger:                      logger,
		slackAgentRepository:        slackAgentRepository,
		slackChannelRepository:      slackChannelRepository,
		slackChannelSynchronizer:    slackChannelSynchronizer,
		slackConversationRepository: slackConversationRepository,
		conversationBroker:          conversationBroker,
		unitOfWorkFactory:           unitOfWorkFactory,
	}
}

func (h *RemoveAgentFromChannel) Remove(
	ctx context.Context,
	request *requests.RemoveAgentFromChannelRequest,
) (err error) {
	ctx, span := h.channelTracer.StartCommandHandling(ctx, "agent.remove")
	start := time.Now()
	defer func() {
		outcome := metrics_interfaces.ChannelOutcomeHandled
		switch {
		case errors.As(err, new(*common_errors.ValidationError)):
			outcome = metrics_interfaces.ChannelOutcomeRejected
		case err != nil:
			outcome = metrics_interfaces.ChannelOutcomeFailed
			span.Fail(err)
		}
		h.channelMetrics.RecordCommand(
			ctx,
			"agent.remove",
			metrics_interfaces.CommandTriggerFrom(ctx),
			outcome,
			time.Since(start),
		)
		span.End()
	}()

	if err = request.ValidateAndSanitize(); err != nil {
		return err
	}

	slackChannel, err := h.slackChannelRepository.GetById(ctx, request.ChannelID)
	if err != nil {
		return fmt.Errorf("failed to get channel with ID %s: %w", request.ChannelID, err)
	}
	if slackChannel != nil {
		channelContainAgent := lo.ContainsBy(slackChannel.Agents, func(agent models.SlackAgent) bool {
			return agent.CollectionAddress == request.CollectionAddress &&
				agent.CollectionTokenId == request.CollectionTokenId
		})

		if !channelContainAgent { // Do not attempt to remove the agent if it's not in the channel
			return nil
		}
	}

	slackChannel, err = h.slackChannelSynchronizer.Sync(ctx, request.ChannelID)
	if err != nil {
		return err
	}

	slackAgent, err := h.slackAgentRepository.GetByCollectionAddressAndCollectionTokenId(ctx,
		request.CollectionAddress,
		request.CollectionTokenId,
	)
	if err != nil {
		return fmt.Errorf("failed to get agent with collection address %s and token ID %d: %w",
			request.CollectionAddress,
			request.CollectionTokenId,
			err,
		)
	}
	if slackAgent == nil {
		return nil
	}

	h.logger.Debug("removing agent from channel",
		zap.Any("agent", slackAgent),
		zap.String("channel_id", request.ChannelID),
	)

	// One scope, so a retry never finds the link changed with some conversations left behind.
	unitOfWork, err := h.unitOfWorkFactory.Start(ctx)
	if err != nil {
		return fmt.Errorf("failed to start the unit of work: %w", err)
	}
	defer func() { _ = unitOfWork.Rollback() }()
	scopedCtx := unitOfWork.Context()

	if _, err = h.slackChannelRepository.RemoveAgent(scopedCtx, slackChannel, slackAgent); err != nil {
		return fmt.Errorf("failed to remove agent from channel: %w", err)
	}

	// An agent the broker never knew takes part in no conversation.
	if slackAgent.BrokerParticipantId != nil {
		if err := h.detachFromConversations(scopedCtx, request.ChannelID, *slackAgent.BrokerParticipantId); err != nil {
			return err
		}
	}

	if err := unitOfWork.Commit(); err != nil {
		return fmt.Errorf("failed to commit the unit of work: %w", err)
	}

	return nil
}

func (h *RemoveAgentFromChannel) detachFromConversations(
	ctx context.Context,
	channelId string,
	participantId uuid.UUID,
) error {
	conversations, err := h.slackConversationRepository.ListByChannelId(ctx, channelId)
	if err != nil {
		return fmt.Errorf("failed to list slack conversations for channel %s: %w", channelId, err)
	}
	for _, conversation := range conversations {
		if err := h.conversationBroker.DetachParticipant(ctx,
			conversation.BrokerConversationID,
			participantId,
		); err != nil {
			return fmt.Errorf(
				"failed to detach agent from broker conversation %s: %w",
				conversation.BrokerConversationID,
				err,
			)
		}
	}

	return nil
}
