package services_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services"
	runtime_common_repositories "github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
	"github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/services_mocks/interfaces_mocks"
	broker_requester_mocks "github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	runtime_common_mocks "github.com/6022-labs/agentic-orchestrator/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenSynchronizingUserTestingSuite struct {
	sut *services.SlackUserSynchronizer

	mockSlackUserRequester  *interfaces_mocks.MockSlackUserRequesterInterface
	mockSlackUserRepository *repositories_mocks.MockSlackUserRepositoryInterface
	mockBrokerRequester     *broker_requester_mocks.MockConversationBrokerInterface

	mockUnitOfWorkFactory *runtime_common_mocks.MockUnitOfWorkFactoryInterface
	mockUnitOfWork        *runtime_common_mocks.MockUnitOfWorkInterface
	unitOfWorkCtx         context.Context
}

func WhenSynchronizingUserBeforeEach(t *testing.T) *WhenSynchronizingUserTestingSuite {
	mockController := gomock.NewController(t)

	mockSlackUserRequester := interfaces_mocks.NewMockSlackUserRequesterInterface(mockController)
	mockSlackUserRepository := repositories_mocks.NewMockSlackUserRepositoryInterface(mockController)
	mockBrokerRequester := broker_requester_mocks.NewMockConversationBrokerInterface(mockController)

	mockUnitOfWorkFactory := runtime_common_mocks.NewMockUnitOfWorkFactoryInterface(mockController)
	mockUnitOfWork := runtime_common_mocks.NewMockUnitOfWorkInterface(mockController)
	unitOfWorkCtx := context.WithValue(context.Background(), unitOfWorkCtxKey{}, true)
	mockUnitOfWork.EXPECT().Context().Return(unitOfWorkCtx).AnyTimes()

	sut := services.NewSlackUserSynchronizer(
		zap.NewNop(),
		mockSlackUserRequester,
		mockSlackUserRepository,
		mockBrokerRequester,
		mockUnitOfWorkFactory,
	)

	return &WhenSynchronizingUserTestingSuite{
		sut: sut,

		mockSlackUserRequester:  mockSlackUserRequester,
		mockSlackUserRepository: mockSlackUserRepository,
		mockBrokerRequester:     mockBrokerRequester,

		mockUnitOfWorkFactory: mockUnitOfWorkFactory,
		mockUnitOfWork:        mockUnitOfWork,
		unitOfWorkCtx:         unitOfWorkCtx,
	}
}

func TestWhenSynchronizingUser(t *testing.T) {
	t.Parallel()

	t.Run("Given error occurs while getting user from Slack", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSynchronizingUserTestingSuite) {
			suite.mockSlackUserRequester.EXPECT().
				GetUserInformation(gomock.Any(), "some-user-id").
				Return(nil, assert.AnError)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSynchronizingUserBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Sync(context.Background(), "some-user-id")

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given user does not exist in Slack", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSynchronizingUserTestingSuite) {
			suite.mockSlackUserRequester.EXPECT().
				GetUserInformation(gomock.Any(), "some-user-id").
				Return(nil, nil)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSynchronizingUserBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Sync(context.Background(), "some-user-id")

			assert.ErrorContains(t, err, "user with ID some-user-id not found in Slack")
		})
	})

	t.Run("Given the unit of work fails to start", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSynchronizingUserTestingSuite) {
			slackUser := model_builders.NewSlackUserBuilder().
				WithId("some-user-id").
				WithName("some-name").
				WithRealName("Some Real Name").
				Build()
			suite.mockSlackUserRequester.EXPECT().
				GetUserInformation(gomock.Any(), "some-user-id").
				Return(slackUser, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(nil, assert.AnError).Times(1)
		}

		t.Run("Should return the error without saving the user", func(t *testing.T) {
			t.Parallel()

			suite := WhenSynchronizingUserBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Sync(context.Background(), "some-user-id")

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to start the unit of work")
		})
	})

	t.Run("Given error occurs while creating the missing user", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSynchronizingUserTestingSuite) {
			slackUser := model_builders.NewSlackUserBuilder().
				WithId("some-user-id").
				WithName("some-name").
				WithRealName("Some Real Name").
				Build()
			suite.mockSlackUserRequester.EXPECT().
				GetUserInformation(gomock.Any(), "some-user-id").
				Return(slackUser, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackUserRepository.EXPECT().
				CreateIfMissing(suite.unitOfWorkCtx, &models.SlackUser{
					Id:       "some-user-id",
					Name:     "some-name",
					RealName: "Some Real Name",
				}).
				Return(assert.AnError)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSynchronizingUserBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Sync(context.Background(), "some-user-id")

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to create slack user some-user-id")
		})
	})

	t.Run("Given error occurs while getting user from the database", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSynchronizingUserTestingSuite) {
			slackUser := model_builders.NewSlackUserBuilder().
				WithId("some-user-id").
				WithName("some-name").
				WithRealName("Some Real Name").
				Build()
			suite.mockSlackUserRequester.EXPECT().
				GetUserInformation(gomock.Any(), "some-user-id").
				Return(slackUser, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackUserRepository.EXPECT().
				CreateIfMissing(suite.unitOfWorkCtx, &models.SlackUser{
					Id:       "some-user-id",
					Name:     "some-name",
					RealName: "Some Real Name",
				}).
				Return(nil)
			suite.mockSlackUserRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, "some-user-id", runtime_common_repositories.ToLock).
				Return(nil, assert.AnError)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSynchronizingUserBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Sync(context.Background(), "some-user-id")

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given error occurs while registering the user with the broker", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSynchronizingUserTestingSuite) {
			slackUser := model_builders.NewSlackUserBuilder().
				WithId("some-user-id").
				WithName("some-name").
				WithRealName("Some Real Name").
				Build()
			suite.mockSlackUserRequester.EXPECT().
				GetUserInformation(gomock.Any(), "some-user-id").
				Return(slackUser, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackUserRepository.EXPECT().
				CreateIfMissing(suite.unitOfWorkCtx, &models.SlackUser{
					Id:       "some-user-id",
					Name:     "some-name",
					RealName: "Some Real Name",
				}).
				Return(nil)
			suite.mockSlackUserRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, "some-user-id", runtime_common_repositories.ToLock).
				Return(&models.SlackUser{Id: "some-user-id"}, nil)
			suite.mockBrokerRequester.EXPECT().
				RegisterUser(suite.unitOfWorkCtx, "Some Real Name").
				Return(uuid.Nil, assert.AnError)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSynchronizingUserBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Sync(context.Background(), "some-user-id")

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to register user participant with broker")
		})
	})

	t.Run("Given error occurs while saving user to the database", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSynchronizingUserTestingSuite) {
			slackUser := model_builders.NewSlackUserBuilder().
				WithId("some-user-id").
				WithName("some-name").
				WithRealName("Some Real Name").
				Build()
			suite.mockSlackUserRequester.EXPECT().
				GetUserInformation(gomock.Any(), "some-user-id").
				Return(slackUser, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackUserRepository.EXPECT().
				CreateIfMissing(suite.unitOfWorkCtx, &models.SlackUser{
					Id:       "some-user-id",
					Name:     "some-name",
					RealName: "Some Real Name",
				}).
				Return(nil)
			suite.mockSlackUserRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, "some-user-id", runtime_common_repositories.ToLock).
				Return(&models.SlackUser{Id: "some-user-id"}, nil)
			suite.mockBrokerRequester.EXPECT().
				RegisterUser(suite.unitOfWorkCtx, "Some Real Name").
				Return(uuid.New(), nil)
			suite.mockSlackUserRepository.EXPECT().Save(suite.unitOfWorkCtx, gomock.Any()).Return(nil, assert.AnError)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSynchronizingUserBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Sync(context.Background(), "some-user-id")

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given the unit of work fails to commit", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenSynchronizingUserTestingSuite) {
			slackUser := model_builders.NewSlackUserBuilder().
				WithId("some-user-id").
				WithName("some-name").
				WithRealName("Some Real Name").
				Build()
			suite.mockSlackUserRequester.EXPECT().
				GetUserInformation(gomock.Any(), "some-user-id").
				Return(slackUser, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockSlackUserRepository.EXPECT().
				CreateIfMissing(suite.unitOfWorkCtx, &models.SlackUser{
					Id:       "some-user-id",
					Name:     "some-name",
					RealName: "Some Real Name",
				}).
				Return(nil)
			suite.mockSlackUserRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, "some-user-id", runtime_common_repositories.ToLock).
				Return(&models.SlackUser{Id: "some-user-id"}, nil)
			suite.mockBrokerRequester.EXPECT().
				RegisterUser(suite.unitOfWorkCtx, "Some Real Name").
				Return(uuid.New(), nil)
			suite.mockSlackUserRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				Return(&models.SlackUser{Id: "some-user-id"}, nil)
			suite.mockUnitOfWork.EXPECT().Commit().Return(assert.AnError).Times(1)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenSynchronizingUserBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Sync(context.Background(), "some-user-id")

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to commit the unit of work")
		})
	})

	t.Run("Given user is new to the bridge", func(t *testing.T) {
		t.Parallel()

		brokerUserId := uuid.New()

		initSuite := func(suite *WhenSynchronizingUserTestingSuite) {
			slackUser := model_builders.NewSlackUserBuilder().
				WithId("some-user-id").
				WithName("some-name").
				WithRealName("Some Real Name").
				Build()
			suite.mockSlackUserRequester.EXPECT().
				GetUserInformation(gomock.Any(), "some-user-id").
				Return(slackUser, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.mockSlackUserRepository.EXPECT().
				CreateIfMissing(suite.unitOfWorkCtx, &models.SlackUser{
					Id:       "some-user-id",
					Name:     "some-name",
					RealName: "Some Real Name",
				}).
				Return(nil)
			suite.mockSlackUserRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, "some-user-id", runtime_common_repositories.ToLock).
				Return(&models.SlackUser{Id: "some-user-id"}, nil)
			suite.mockBrokerRequester.EXPECT().
				RegisterUser(suite.unitOfWorkCtx, "Some Real Name").
				Return(brokerUserId, nil)
			suite.mockSlackUserRepository.EXPECT().
				Save(suite.unitOfWorkCtx, &models.SlackUser{
					Id:                  "some-user-id",
					Name:                "some-name",
					RealName:            "Some Real Name",
					BrokerParticipantId: &brokerUserId,
				}).
				DoAndReturn(func(_ context.Context, user *models.SlackUser) (*models.SlackUser, error) { return user, nil })
		}

		t.Run("Should register the user with the broker and store its participant id", func(t *testing.T) {
			t.Parallel()

			suite := WhenSynchronizingUserBeforeEach(t)
			initSuite(suite)

			user, err := suite.sut.Sync(context.Background(), "some-user-id")

			assert.NoError(t, err)
			assert.Equal(t, brokerUserId, *user.BrokerParticipantId)
		})
	})

	t.Run("Given user already exists with a broker participant id", func(t *testing.T) {
		t.Parallel()

		existingBrokerId := uuid.New()

		initSuite := func(suite *WhenSynchronizingUserTestingSuite) {
			slackUser := model_builders.NewSlackUserBuilder().
				WithId("some-user-id").
				WithName("some-name").
				WithRealName("Some Real Name").
				Build()
			suite.mockSlackUserRequester.EXPECT().
				GetUserInformation(gomock.Any(), "some-user-id").
				Return(slackUser, nil)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.mockSlackUserRepository.EXPECT().
				CreateIfMissing(suite.unitOfWorkCtx, &models.SlackUser{
					Id:       "some-user-id",
					Name:     "some-name",
					RealName: "Some Real Name",
				}).
				Return(nil)
			suite.mockSlackUserRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, "some-user-id", runtime_common_repositories.ToLock).
				Return(&models.SlackUser{
					Id:                  "some-user-id",
					Name:                "old-name",
					BrokerParticipantId: &existingBrokerId,
				}, nil)
			suite.mockSlackUserRepository.EXPECT().
				Save(suite.unitOfWorkCtx, &models.SlackUser{
					Id:                  "some-user-id",
					Name:                "some-name",
					RealName:            "Some Real Name",
					BrokerParticipantId: &existingBrokerId,
				}).
				DoAndReturn(func(_ context.Context, user *models.SlackUser) (*models.SlackUser, error) { return user, nil })
		}

		t.Run("Should skip the broker call and just refresh the profile", func(t *testing.T) {
			t.Parallel()

			suite := WhenSynchronizingUserBeforeEach(t)
			initSuite(suite)

			user, err := suite.sut.Sync(context.Background(), "some-user-id")

			assert.NoError(t, err)
			assert.Equal(t, existingBrokerId, *user.BrokerParticipantId)
		})
	})
}
