package services_test

import (
	"context"

	"errors"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	runtime_common_repositories "github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	runtime_common_mocks "github.com/6022-labs/agentic-orchestrator/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type WhenConcludingConversationTestingSuite struct {
	sut *services.ConversationConclude

	mockConversationRepository *repositories_mocks.MockConversationRepositoryInterface

	mockUnitOfWorkFactory *runtime_common_mocks.MockUnitOfWorkFactoryInterface
	mockUnitOfWork        *runtime_common_mocks.MockUnitOfWorkInterface
	unitOfWorkCtx         context.Context
}

func WhenConcludingConversationBeforeEach(t *testing.T) *WhenConcludingConversationTestingSuite {
	mockController := gomock.NewController(t)

	mockConversationRepository := repositories_mocks.NewMockConversationRepositoryInterface(mockController)

	mockUnitOfWorkFactory := runtime_common_mocks.NewMockUnitOfWorkFactoryInterface(mockController)
	mockUnitOfWork := runtime_common_mocks.NewMockUnitOfWorkInterface(mockController)
	unitOfWorkCtx := context.WithValue(context.Background(), unitOfWorkCtxKey{}, true)
	mockUnitOfWork.EXPECT().Context().Return(unitOfWorkCtx).AnyTimes()

	sut := services.NewConversationConclude(mockConversationRepository, mockUnitOfWorkFactory)

	return &WhenConcludingConversationTestingSuite{
		sut: sut,

		mockConversationRepository: mockConversationRepository,

		mockUnitOfWorkFactory: mockUnitOfWorkFactory,
		mockUnitOfWork:        mockUnitOfWork,
		unitOfWorkCtx:         unitOfWorkCtx,
	}
}

func TestWhenConcludingConversation(t *testing.T) {
	t.Parallel()

	t.Run("Given the unit of work fails to start", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().Build()

		initSuite := func(suite *WhenConcludingConversationTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(nil, assert.AnError).Times(1)
		}

		t.Run("Should return the error without concluding the conversation", func(t *testing.T) {
			t.Parallel()

			suite := WhenConcludingConversationBeforeEach(t)
			initSuite(suite)

			concluded, err := suite.sut.Conclude(context.Background(), conversation.ID)

			assert.False(t, concluded)
			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to start the unit of work")
		})
	})

	t.Run("Given getting the conversation fails", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().Build()

		initSuite := func(suite *WhenConcludingConversationTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, conversation.ID, runtime_common_repositories.ToLock).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenConcludingConversationBeforeEach(t)
			initSuite(suite)

			concluded, err := suite.sut.Conclude(context.Background(), conversation.ID)

			assert.False(t, concluded)
			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to load conversation")
		})
	})

	t.Run("Given conversation does not exist", func(t *testing.T) {
		t.Parallel()

		conversationId := uuid.New()

		initSuite := func(suite *WhenConcludingConversationTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, conversationId, runtime_common_repositories.ToLock).
				Return(nil, nil).
				Times(1)
		}

		t.Run("Should return a not found error", func(t *testing.T) {
			t.Parallel()

			suite := WhenConcludingConversationBeforeEach(t)
			initSuite(suite)

			concluded, err := suite.sut.Conclude(context.Background(), conversationId)

			assert.Equal(t, false, concluded)

			var notFoundErr *cb_errors.NotFoundError
			require.ErrorAs(t, err, &notFoundErr)
			assert.Equal(t, "conversation_not_found", notFoundErr.Code)
		})
	})

	t.Run("Given the repository fails on save", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().Build()

		saveError := errors.New("boom")

		initSuite := func(suite *WhenConcludingConversationTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, conversation.ID, runtime_common_repositories.ToLock).
				Return(conversation, nil).
				Times(1)
			suite.mockConversationRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				Return(nil, saveError).
				Times(1)
		}

		t.Run("Should propagate the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenConcludingConversationBeforeEach(t)
			initSuite(suite)

			concluded, err := suite.sut.Conclude(context.Background(), conversation.ID)

			assert.Equal(t, false, concluded)

			assert.ErrorIs(t, err, saveError)
		})
	})

	t.Run("Given the unit of work fails to commit", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().Build()

		initSuite := func(suite *WhenConcludingConversationTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, conversation.ID, runtime_common_repositories.ToLock).
				Return(conversation, nil).
				Times(1)
			suite.mockConversationRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				Return(conversation, nil).
				Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(assert.AnError).Times(1)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenConcludingConversationBeforeEach(t)
			initSuite(suite)

			concluded, err := suite.sut.Conclude(context.Background(), conversation.ID)

			assert.False(t, concluded)
			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to commit the unit of work")
		})
	})

	t.Run("Given conversation exists", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().Build()

		initSuite := func(suite *WhenConcludingConversationTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, conversation.ID, runtime_common_repositories.ToLock).
				Return(conversation, nil).
				Times(1)
			suite.mockConversationRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, c *models.Conversation) (*models.Conversation, error) {
					assert.Equal(t, enums.ConversationStatusConcluded, c.Status)
					assert.NotNil(t, c.ConcludedAt)
					assert.Nil(t, c.UnconcludedAt)
					return c, nil
				}).
				Times(1)
		}

		t.Run("Should mark the conversation as concluded", func(t *testing.T) {
			t.Parallel()

			suite := WhenConcludingConversationBeforeEach(t)
			initSuite(suite)

			concluded, err := suite.sut.Conclude(context.Background(), conversation.ID)

			assert.Equal(t, true, concluded)

			assert.NoError(t, err)
		})
	})

	t.Run("Given conversation is already concluded", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().
			WithStatus(enums.ConversationStatusConcluded).
			Build()

		initSuite := func(suite *WhenConcludingConversationTestingSuite) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, conversation.ID, runtime_common_repositories.ToLock).
				Return(conversation, nil).
				Times(1)
		}

		t.Run("Should leave the conversation untouched", func(t *testing.T) {
			t.Parallel()

			suite := WhenConcludingConversationBeforeEach(t)
			initSuite(suite)

			concluded, err := suite.sut.Conclude(context.Background(), conversation.ID)

			assert.Equal(t, false, concluded)

			assert.NoError(t, err)
		})
	})
}
