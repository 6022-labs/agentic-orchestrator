package use_cases

import (
	"context"
	"errors"
	"fmt"
	"time"

	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	traces_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/traces/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	common_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	runtime_common_repositories "github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
)

type PairSlackUserToHumanAgentInterface interface {
	Pair(ctx context.Context, request *requests.PairSlackUserToHumanAgentRequest) error
}

type PairSlackUserToHumanAgent struct {
	channelMetrics metrics_interfaces.ChannelMetricsInterface
	channelTracer  traces_interfaces.ChannelTracerInterface

	slackUserRepository         repositories.SlackUserRepositoryInterface
	slackAgentSynchronizer      interfaces.SlackAgentSynchronizerInterface
	slackUserSynchronizerCached interfaces.SlackUserSynchronizerCachedInterface
	unitOfWorkFactory           runtime_common_interfaces.UnitOfWorkFactoryInterface
}

func NewPairSlackUserToHumanAgent(
	channelMetrics metrics_interfaces.ChannelMetricsInterface,
	channelTracer traces_interfaces.ChannelTracerInterface,
	slackUserRepository repositories.SlackUserRepositoryInterface,
	slackAgentSynchronizer interfaces.SlackAgentSynchronizerInterface,
	slackUserSynchronizerCached interfaces.SlackUserSynchronizerCachedInterface,
	unitOfWorkFactory runtime_common_interfaces.UnitOfWorkFactoryInterface,
) *PairSlackUserToHumanAgent {
	return &PairSlackUserToHumanAgent{
		channelMetrics: channelMetrics,
		channelTracer:  channelTracer,

		slackUserRepository:         slackUserRepository,
		slackAgentSynchronizer:      slackAgentSynchronizer,
		slackUserSynchronizerCached: slackUserSynchronizerCached,
		unitOfWorkFactory:           unitOfWorkFactory,
	}
}

func (p *PairSlackUserToHumanAgent) Pair(
	ctx context.Context,
	request *requests.PairSlackUserToHumanAgentRequest,
) (err error) {
	ctx, span := p.channelTracer.StartCommandHandling(ctx, "user.pair")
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
		p.channelMetrics.RecordCommand(
			ctx,
			"user.pair",
			metrics_interfaces.CommandTriggerFrom(ctx),
			outcome,
			time.Since(start),
		)
		span.End()
	}()

	if err = request.ValidateAndSanitize(); err != nil {
		return err
	}

	requesterUser, err := p.slackUserSynchronizerCached.Sync(ctx, request.RequesterSlackUserId)
	if err != nil {
		return fmt.Errorf("failed to sync requester user : %w", err)
	}
	if requesterUser.WalletAddress == nil {
		return fmt.Errorf("requester needs to verify their wallet first before pairing a human agent")
	}

	agent, err := p.slackAgentSynchronizer.Sync(ctx,
		request.HumanAgentCollectionAddress,
		request.HumanAgentCollectionTokenId,
	)
	if err != nil {
		return fmt.Errorf("failed to sync human agent: %w", err)
	}
	if agent.Role != enums.AgentRoleHuman {
		return fmt.Errorf(
			"the specified agent %s %d is not a human agent, role is: %s",
			request.HumanAgentCollectionAddress,
			request.HumanAgentCollectionTokenId,
			agent.Role,
		)
	}
	if agent.OwnerWallet != *requesterUser.WalletAddress {
		return fmt.Errorf(
			"requester does not own the human agent %s %d, owner is: %s",
			request.HumanAgentCollectionAddress,
			request.HumanAgentCollectionTokenId,
			agent.OwnerWallet,
		)
	}

	alreadyPairedUserForAgent, err := p.slackUserRepository.GetByPairedHumanAgent(ctx,
		request.HumanAgentCollectionAddress,
		request.HumanAgentCollectionTokenId,
	)
	if err != nil {
		return fmt.Errorf("failed to check if human agent is already paired: %w", err)
	}
	if alreadyPairedUserForAgent != nil {
		return fmt.Errorf(
			"the specified human agent %s %d is already paired to another slack user",
			request.HumanAgentCollectionAddress,
			request.HumanAgentCollectionTokenId,
		)
	}

	if _, err = p.slackUserSynchronizerCached.Sync(ctx, request.SlackUserId); err != nil {
		return fmt.Errorf("failed to sync slack user to pair: %w", err)
	}

	unitOfWork, err := p.unitOfWorkFactory.Start(ctx)
	if err != nil {
		return fmt.Errorf("failed to start the unit of work: %w", err)
	}
	defer func() { _ = unitOfWork.Rollback() }()
	scopedCtx := unitOfWork.Context()

	slackUserToPair, err := p.slackUserRepository.GetById(
		scopedCtx,
		request.SlackUserId,
		runtime_common_repositories.ToLock,
	)
	if err != nil {
		return fmt.Errorf("failed to get slack user to pair: %w", err)
	}
	if slackUserToPair == nil {
		return fmt.Errorf("slack user to pair %s not found", request.SlackUserId)
	}

	slackUserToPair.PairedHumanAgentCollectionAddress = &request.HumanAgentCollectionAddress
	slackUserToPair.PairedHumanAgentCollectionTokenId = &request.HumanAgentCollectionTokenId

	_, err = p.slackUserRepository.Save(scopedCtx, slackUserToPair)
	if err != nil {
		return fmt.Errorf("failed to save pairing: %w", err)
	}

	if err := unitOfWork.Commit(); err != nil {
		return fmt.Errorf("failed to commit the unit of work: %w", err)
	}

	return nil
}
