package services

import (
	"context"

	"fmt"
	"strings"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	channel_slack_interfaces "github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	runtime_common_repositories "github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
	"go.uber.org/zap"
)

type SlackUserSynchronizer struct {
	logger              *zap.Logger
	slackUserRequester  interfaces.SlackUserRequesterInterface
	slackUserRepository repositories.SlackUserRepositoryInterface
	conversationBroker  channel_slack_interfaces.ConversationBrokerInterface
	unitOfWorkFactory   runtime_common_interfaces.UnitOfWorkFactoryInterface
}

func NewSlackUserSynchronizer(
	logger *zap.Logger,
	slackUserRequester interfaces.SlackUserRequesterInterface,
	slackUserRepository repositories.SlackUserRepositoryInterface,
	conversationBroker channel_slack_interfaces.ConversationBrokerInterface,
	unitOfWorkFactory runtime_common_interfaces.UnitOfWorkFactoryInterface,
) *SlackUserSynchronizer {
	return &SlackUserSynchronizer{
		logger:              logger,
		slackUserRequester:  slackUserRequester,
		slackUserRepository: slackUserRepository,
		conversationBroker:  conversationBroker,
		unitOfWorkFactory:   unitOfWorkFactory,
	}
}

func (s *SlackUserSynchronizer) Sync(ctx context.Context, id string) (*models.SlackUser, error) {
	s.logger.Debug("Starting user synchronization", zap.String("id", id))

	existingUserInSlack, err := s.slackUserRequester.GetUserInformation(ctx, id)
	if err != nil {
		return nil, err
	}
	if existingUserInSlack == nil {
		return nil, fmt.Errorf("user with ID %s not found in Slack", id)
	}

	unitOfWork, err := s.unitOfWorkFactory.Start(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to start the unit of work: %w", err)
	}
	defer func() { _ = unitOfWork.Rollback() }()
	scopedCtx := unitOfWork.Context()

	// Created then locked, so a concurrent sync or pairing of the same user is neither overwritten nor registered twice.
	if err := s.slackUserRepository.CreateIfMissing(scopedCtx, &models.SlackUser{
		Id:       id,
		Name:     existingUserInSlack.Name,
		RealName: existingUserInSlack.RealName,
	}); err != nil {
		return nil, fmt.Errorf("failed to create slack user %s: %w", id, err)
	}
	slackUser, err := s.slackUserRepository.GetById(scopedCtx, id, runtime_common_repositories.ToLock)
	if err != nil {
		return nil, err
	}
	if slackUser == nil {
		return nil, fmt.Errorf("slack user %s vanished during its synchronization", id)
	}

	slackUser.Name = existingUserInSlack.Name
	slackUser.RealName = existingUserInSlack.RealName

	if slackUser.BrokerParticipantId == nil {
		brokerParticipantId, err := s.conversationBroker.RegisterUser(scopedCtx, s.pickDisplayName(slackUser))
		if err != nil {
			return nil, fmt.Errorf("failed to register user participant with broker: %w", err)
		}
		slackUser.BrokerParticipantId = &brokerParticipantId
	}

	saved, err := s.slackUserRepository.Save(scopedCtx, slackUser)
	if err != nil {
		return nil, err
	}

	if err := unitOfWork.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit the unit of work: %w", err)
	}

	return saved, nil
}

func (s *SlackUserSynchronizer) pickDisplayName(slackUser *models.SlackUser) string {
	if name := strings.TrimSpace(slackUser.RealName); name != "" {
		return name
	}
	if name := strings.TrimSpace(slackUser.Name); name != "" {
		return name
	}
	return slackUser.Id
}
