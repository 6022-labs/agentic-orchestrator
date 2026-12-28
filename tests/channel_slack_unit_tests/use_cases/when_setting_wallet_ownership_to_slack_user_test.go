package use_cases_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	common_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	runtime_common_repositories "github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
	"github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	runtime_common_mocks "github.com/6022-labs/agentic-orchestrator/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenSettingWalletOwnershipToSlackUserTestingSuite struct {
	sut *use_cases.SetWalletOwnershipToSlackUser

	mockSlackUserRepository      *repositories_mocks.MockSlackUserRepositoryInterface
	mockWalletOwnershipChallenge *interfaces_mocks.MockWalletOwnershipChallengeInterface

	mockUnitOfWorkFactory *runtime_common_mocks.MockUnitOfWorkFactoryInterface
	mockUnitOfWork        *runtime_common_mocks.MockUnitOfWorkInterface
	unitOfWorkCtx         context.Context
}

func WhenSettingWalletOwnershipToSlackUserBeforeEach(t *testing.T) *WhenSettingWalletOwnershipToSlackUserTestingSuite {
	mockController := gomock.NewController(t)

	mockSlackUserRepository := repositories_mocks.NewMockSlackUserRepositoryInterface(mockController)
	mockWalletOwnershipChallenge := interfaces_mocks.NewMockWalletOwnershipChallengeInterface(mockController)

	mockUnitOfWorkFactory := runtime_common_mocks.NewMockUnitOfWorkFactoryInterface(mockController)
	mockUnitOfWork := runtime_common_mocks.NewMockUnitOfWorkInterface(mockController)
	unitOfWorkCtx := context.WithValue(context.Background(), unitOfWorkCtxKey{}, true)
	mockUnitOfWork.EXPECT().Context().Return(unitOfWorkCtx).AnyTimes()

	sut := use_cases.NewSetWalletOwnershipToSlackUser(
		mockSlackUserRepository,
		mockWalletOwnershipChallenge,
		mockUnitOfWorkFactory,
	)

	return &WhenSettingWalletOwnershipToSlackUserTestingSuite{
		sut: sut,

		mockSlackUserRepository:      mockSlackUserRepository,
		mockWalletOwnershipChallenge: mockWalletOwnershipChallenge,

		mockUnitOfWorkFactory: mockUnitOfWorkFactory,
		mockUnitOfWork:        mockUnitOfWork,
		unitOfWorkCtx:         unitOfWorkCtx,
	}
}

func generateValidSetWalletOwnershipToSlackUserRequest() *requests.SetWalletOwnershipToSlackUserRequest {
	return &requests.SetWalletOwnershipToSlackUserRequest{
		Challenge:     uuid.New(),
		WalletAddress: common_tests.RandomEthAddress().Hex(),
	}
}

func TestWhenSettingWalletOwnershipToSlackUser(t *testing.T) {
	t.Parallel()

	t.Run("Because the request is invalid", func(t *testing.T) {
		t.Parallel()

		t.Run("Due to a wallet address without the 0x prefix, it should return a validation error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettingWalletOwnershipToSlackUserBeforeEach(t)
			request := generateValidSetWalletOwnershipToSlackUserRequest()
			request.WalletAddress = strings.TrimPrefix(request.WalletAddress, "0x")

			err := suite.sut.Set(context.Background(), request)

			var validationError *common_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "walletAddress", validationError.Field)
		})
	})

	t.Run("Given the unit of work fails to start", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSettingWalletOwnershipToSlackUserTestingSuite, request *requests.SetWalletOwnershipToSlackUserRequest) {
			userId := "some-user-id"

			suite.mockWalletOwnershipChallenge.EXPECT().
				ConsumeChallenge(gomock.Any(), &request.Challenge).
				Return(&userId, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(nil, assert.AnError).Times(1)
		}

		t.Run("Should return the error without saving the slack user", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettingWalletOwnershipToSlackUserBeforeEach(t)
			request := generateValidSetWalletOwnershipToSlackUserRequest()

			initSuite(suite, request)

			err := suite.sut.Set(context.Background(), request)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to start the unit of work")
		})
	})

	t.Run("Given an error occurs while getting the slack user", func(t *testing.T) {
		t.Parallel()

		dependencyErr := errors.New("some error")

		initSuite := func(suite *WhenSettingWalletOwnershipToSlackUserTestingSuite, request *requests.SetWalletOwnershipToSlackUserRequest) {
			userId := "some-user-id"

			suite.mockWalletOwnershipChallenge.EXPECT().
				ConsumeChallenge(gomock.Any(), &request.Challenge).
				Return(&userId, nil)

			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackUserRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, userId, runtime_common_repositories.ToLock).
				Return(nil, dependencyErr)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettingWalletOwnershipToSlackUserBeforeEach(t)
			request := generateValidSetWalletOwnershipToSlackUserRequest()

			initSuite(suite, request)

			err := suite.sut.Set(context.Background(), request)

			assert.ErrorIs(t, err, dependencyErr)
		})
	})

	t.Run("Given the slack user does not exist", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSettingWalletOwnershipToSlackUserTestingSuite, request *requests.SetWalletOwnershipToSlackUserRequest) {
			userId := "some-user-id"

			suite.mockWalletOwnershipChallenge.EXPECT().
				ConsumeChallenge(gomock.Any(), &request.Challenge).
				Return(&userId, nil)

			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackUserRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, userId, runtime_common_repositories.ToLock).
				Return(nil, nil)
		}

		t.Run("Should return a validation error on challenge", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettingWalletOwnershipToSlackUserBeforeEach(t)
			request := generateValidSetWalletOwnershipToSlackUserRequest()

			initSuite(suite, request)

			err := suite.sut.Set(context.Background(), request)

			var validationErr *common_errors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.Equal(t, "challenge", validationErr.Field)
		})
	})

	t.Run("Given an error occurs while saving the slack user", func(t *testing.T) {
		t.Parallel()

		dependencyErr := errors.New("some error")

		initSuite := func(suite *WhenSettingWalletOwnershipToSlackUserTestingSuite, request *requests.SetWalletOwnershipToSlackUserRequest) {
			userId := "some-user-id"

			suite.mockWalletOwnershipChallenge.EXPECT().
				ConsumeChallenge(gomock.Any(), &request.Challenge).
				Return(&userId, nil)

			slackUser := model_builders.NewSlackUserBuilder().
				WithId(userId).
				WithWalletAddress(&request.WalletAddress).
				Build()
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackUserRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, userId, runtime_common_repositories.ToLock).
				Return(slackUser, nil)

			suite.mockSlackUserRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				Return(nil, dependencyErr)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettingWalletOwnershipToSlackUserBeforeEach(t)
			request := generateValidSetWalletOwnershipToSlackUserRequest()

			initSuite(suite, request)

			err := suite.sut.Set(context.Background(), request)

			assert.ErrorIs(t, err, dependencyErr)
		})
	})

	t.Run("Given the unit of work fails to commit", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSettingWalletOwnershipToSlackUserTestingSuite, request *requests.SetWalletOwnershipToSlackUserRequest) {
			userId := "some-user-id"

			suite.mockWalletOwnershipChallenge.EXPECT().
				ConsumeChallenge(gomock.Any(), &request.Challenge).
				Return(&userId, nil)

			slackUser := model_builders.NewSlackUserBuilder().WithId(userId).Build()
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackUserRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, userId, runtime_common_repositories.ToLock).
				Return(slackUser, nil)
			suite.mockSlackUserRepository.EXPECT().Save(suite.unitOfWorkCtx, slackUser).Return(slackUser, nil)
			suite.mockUnitOfWork.EXPECT().Commit().Return(assert.AnError).Times(1)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettingWalletOwnershipToSlackUserBeforeEach(t)
			request := generateValidSetWalletOwnershipToSlackUserRequest()

			initSuite(suite, request)

			err := suite.sut.Set(context.Background(), request)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to commit the unit of work")
		})
	})

	t.Run("Given challenge exists and slack user is updated successfully", func(t *testing.T) {
		t.Parallel()

		var savedUser *models.SlackUser
		checksumWalletAddress := common_tests.RandomEthAddress().Hex()

		initSuite := func(suite *WhenSettingWalletOwnershipToSlackUserTestingSuite, request *requests.SetWalletOwnershipToSlackUserRequest) {
			userId := "some-user-id"

			suite.mockWalletOwnershipChallenge.EXPECT().
				ConsumeChallenge(gomock.Any(), &request.Challenge).
				Return(&userId, nil)

			slackUser := model_builders.NewSlackUserBuilder().
				WithId(userId).
				WithWalletAddress(&request.WalletAddress).
				Build()
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.mockSlackUserRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, userId, runtime_common_repositories.ToLock).
				Return(slackUser, nil)

			suite.mockSlackUserRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, user *models.SlackUser) (*models.SlackUser, error) {
					savedUser = user
					return nil, nil
				})
		}

		t.Run("Should save the wallet address lowercased", func(t *testing.T) {
			t.Parallel()

			suite := WhenSettingWalletOwnershipToSlackUserBeforeEach(t)
			request := generateValidSetWalletOwnershipToSlackUserRequest()
			request.WalletAddress = checksumWalletAddress

			initSuite(suite, request)

			err := suite.sut.Set(context.Background(), request)

			assert.Nil(t, err)
			assert.Equal(t, strings.ToLower(checksumWalletAddress), *savedUser.WalletAddress)
		})
	})
}
