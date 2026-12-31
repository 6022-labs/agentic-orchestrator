package use_cases

import (
	"context"
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	runtime_common_repositories "github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
)

type SetWalletOwnershipToSlackUserInterface interface {
	Set(ctx context.Context, request *requests.SetWalletOwnershipToSlackUserRequest) error
}

type SetWalletOwnershipToSlackUser struct {
	slackUserRepository      repositories.SlackUserRepositoryInterface
	walletOwnershipChallenge interfaces.WalletOwnershipChallengeInterface
	unitOfWorkFactory        runtime_common_interfaces.UnitOfWorkFactoryInterface
}

func NewSetWalletOwnershipToSlackUser(
	slackUserRepository repositories.SlackUserRepositoryInterface,
	walletOwnershipChallenge interfaces.WalletOwnershipChallengeInterface,
	unitOfWorkFactory runtime_common_interfaces.UnitOfWorkFactoryInterface,
) *SetWalletOwnershipToSlackUser {
	return &SetWalletOwnershipToSlackUser{
		slackUserRepository:      slackUserRepository,
		walletOwnershipChallenge: walletOwnershipChallenge,
		unitOfWorkFactory:        unitOfWorkFactory,
	}
}

func (uc *SetWalletOwnershipToSlackUser) Set(
	ctx context.Context,
	request *requests.SetWalletOwnershipToSlackUserRequest,
) error {
	err := request.ValidateAndSanitize()
	if err != nil {
		return err
	}

	userId, err := uc.walletOwnershipChallenge.ConsumeChallenge(ctx, &request.Challenge)
	if err != nil {
		return err
	}

	unitOfWork, err := uc.unitOfWorkFactory.Start(ctx)
	if err != nil {
		return fmt.Errorf("failed to start the unit of work: %w", err)
	}
	defer func() { _ = unitOfWork.Rollback() }()
	scopedCtx := unitOfWork.Context()

	slackUser, err := uc.slackUserRepository.GetById(scopedCtx, *userId, runtime_common_repositories.ToLock)
	if err != nil {
		return err
	}

	if slackUser == nil {
		return errors.NewValidationError("challenge", "belongs to an unknown Slack user")
	}

	slackUser.WalletAddress = &request.WalletAddress

	_, err = uc.slackUserRepository.Save(scopedCtx, slackUser)
	if err != nil {
		return err
	}

	if err := unitOfWork.Commit(); err != nil {
		return fmt.Errorf("failed to commit the unit of work: %w", err)
	}

	return nil
}
