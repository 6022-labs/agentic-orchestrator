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
	"github.com/samber/lo"
)

type AddAgentToChannelInterface interface {
	Add(ctx context.Context, request *requests.AddAgentToChannelRequest) error
}

type AddAgentToChannel struct {
	channelMetrics metrics_interfaces.ChannelMetricsInterface
	channelTracer  traces_interfaces.ChannelTracerInterface

	slackAgentSynchronizer      interfaces.SlackAgentSynchronizerInterface
	slackChannelSynchronizer    interfaces.SlackChannelSynchronizerInterface
	slackChannelRepository      repositories.SlackChannelRepositoryInterface
	slackConversationRepository repositories.SlackConversationRepositoryInterface
	conversationBroker          interfaces.ConversationBrokerInterface
	unitOfWorkFactory           runtime_common_interfaces.UnitOfWorkFactoryInterface
}

func NewAddAgentToChannel(
	channelMetrics metrics_interfaces.ChannelMetricsInterface,
	channelTracer traces_interfaces.ChannelTracerInterface,
	slackAgentSynchronizer interfaces.SlackAgentSynchronizerInterface,
	slackChannelRepository repositories.SlackChannelRepositoryInterface,
	slackChannelSynchronizer interfaces.SlackChannelSynchronizerInterface,
	slackConversationRepository repositories.SlackConversationRepositoryInterface,
	conversationBroker interfaces.ConversationBrokerInterface,
	unitOfWorkFactory runtime_common_interfaces.UnitOfWorkFactoryInterface,
) *AddAgentToChannel {
	return &AddAgentToChannel{
		channelMetrics: channelMetrics,
		channelTracer:  channelTracer,

		slackAgentSynchronizer:      slackAgentSynchronizer,
		slackChannelRepository:      slackChannelRepository,
		slackChannelSynchronizer:    slackChannelSynchronizer,
		slackConversationRepository: slackConversationRepository,
		conversationBroker:          conversationBroker,
		unitOfWorkFactory:           unitOfWorkFactory,
	}
}

func (h *AddAgentToChannel) Add(ctx context.Context, request *requests.AddAgentToChannelRequest) (err error) {
	ctx, span := h.channelTracer.StartCommandHandling(ctx, "agent.add")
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
			"agent.add",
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

		if channelContainAgent { // Do not add the agent if it's already in the channel
			return nil
		}
	}

	slackChannel, err = h.slackChannelSynchronizer.Sync(ctx, request.ChannelID)
	if err != nil {
		return err
	}

	slackAgent, err := h.slackAgentSynchronizer.Sync(ctx, request.CollectionAddress, request.CollectionTokenId)
	if err != nil {
		return fmt.Errorf("failed to sync agent with collection address %s and token ID %d: %w",
			request.CollectionAddress,
			request.CollectionTokenId,
			err,
		)
	}
	if slackAgent.BrokerParticipantId == nil {
		return fmt.Errorf("slack agent %s/%d has no broker participant id; SlackAgentSynchronizer must populate it",
			slackAgent.CollectionAddress, slackAgent.CollectionTokenId)
	}

	// One scope, so a retry never finds the link changed with some conversations left behind.
	unitOfWork, err := h.unitOfWorkFactory.Start(ctx)
	if err != nil {
		return fmt.Errorf("failed to start the unit of work: %w", err)
	}
	defer func() { _ = unitOfWork.Rollback() }()
	scopedCtx := unitOfWork.Context()

	if _, err := h.slackChannelRepository.AddAgent(scopedCtx, slackChannel, slackAgent); err != nil {
		return fmt.Errorf("failed to add agent to channel: %w", err)
	}

	conversations, err := h.slackConversationRepository.ListByChannelId(scopedCtx, request.ChannelID)
	if err != nil {
		return fmt.Errorf("failed to list slack conversations for channel %s: %w", request.ChannelID, err)
	}
	for _, conversation := range conversations {
		if err := h.conversationBroker.AttachParticipant(scopedCtx,
			conversation.BrokerConversationID,
			*slackAgent.BrokerParticipantId,
		); err != nil {
			return fmt.Errorf(
				"failed to attach agent to broker conversation %s: %w",
				conversation.BrokerConversationID,
				err,
			)
		}
	}

	if err := unitOfWork.Commit(); err != nil {
		return fmt.Errorf("failed to commit the unit of work: %w", err)
	}

	return nil
}
