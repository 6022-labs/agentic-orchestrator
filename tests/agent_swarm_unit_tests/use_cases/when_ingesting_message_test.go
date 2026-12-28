package use_cases_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	runtime_common_repositories "github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
	broker_metrics_mocks "github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/metrics_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	runtime_common_mocks "github.com/6022-labs/agentic-orchestrator/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type WhenIngestingMessageTestingSuite struct {
	mockBrokerMetrics *broker_metrics_mocks.MockBrokerMetricsInterface
	sut               *use_cases.IngestMessage

	mockParticipantRoleResolver       *interfaces_mocks.MockParticipantRoleResolverInterface
	mockConversationRepository        *repositories_mocks.MockConversationRepositoryInterface
	mockParticipantRepository         *repositories_mocks.MockParticipantRepositoryInterface
	mockConversationMessageRepository *repositories_mocks.MockConversationMessageRepositoryInterface

	mockUnitOfWorkFactory *runtime_common_mocks.MockUnitOfWorkFactoryInterface
	mockUnitOfWork        *runtime_common_mocks.MockUnitOfWorkInterface
	unitOfWorkCtx         context.Context
}

func WhenIngestingMessageBeforeEach(t *testing.T) *WhenIngestingMessageTestingSuite {
	mockController := gomock.NewController(t)

	mockBrokerMetrics := broker_metrics_mocks.NewMockBrokerMetricsInterface(mockController)

	mockConversationRepository := repositories_mocks.NewMockConversationRepositoryInterface(mockController)
	mockParticipantRepository := repositories_mocks.NewMockParticipantRepositoryInterface(mockController)
	mockConversationMessageRepository := repositories_mocks.NewMockConversationMessageRepositoryInterface(
		mockController,
	)

	mockParticipantRoleResolver := interfaces_mocks.NewMockParticipantRoleResolverInterface(mockController)

	mockUnitOfWorkFactory := runtime_common_mocks.NewMockUnitOfWorkFactoryInterface(mockController)
	mockUnitOfWork := runtime_common_mocks.NewMockUnitOfWorkInterface(mockController)
	unitOfWorkCtx := context.WithValue(context.Background(), unitOfWorkCtxKey{}, true)
	mockUnitOfWork.EXPECT().Context().Return(unitOfWorkCtx).AnyTimes()

	sut := use_cases.NewIngestMessage(
		mockBrokerMetrics,
		mockConversationRepository,
		mockParticipantRepository,
		mockConversationMessageRepository,
		mockParticipantRoleResolver,
		mockUnitOfWorkFactory,
	)

	return &WhenIngestingMessageTestingSuite{
		mockBrokerMetrics: mockBrokerMetrics,
		sut:               sut,

		mockParticipantRoleResolver:       mockParticipantRoleResolver,
		mockConversationRepository:        mockConversationRepository,
		mockParticipantRepository:         mockParticipantRepository,
		mockConversationMessageRepository: mockConversationMessageRepository,
		mockUnitOfWorkFactory:             mockUnitOfWorkFactory,
		mockUnitOfWork:                    mockUnitOfWork,
		unitOfWorkCtx:                     unitOfWorkCtx,
	}

}

func generateValidIngestMessageRequest() *requests.IngestMessageRequest {
	return &requests.IngestMessageRequest{
		ConversationID: uuid.New(),
		ParticipantID:  uuid.New(),
		Content:        "hello",
	}
}

func TestWhenIngestingMessage(t *testing.T) {
	t.Parallel()

	t.Run("Given request is invalid", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			request := generateValidIngestMessageRequest()
			request.Content = ""

			_, err := suite.sut.Ingest(context.Background(), request)

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "content", validationError.Field)
		})
	})

	t.Run("Given participant does not exist", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenIngestingMessageTestingSuite, request *requests.IngestMessageRequest) {
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), request.ParticipantID).
				Return(nil, nil).
				Times(1)
		}

		t.Run("Should return a not found error", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			request := generateValidIngestMessageRequest()
			initSuite(suite, request)

			_, err := suite.sut.Ingest(context.Background(), request)

			var notFoundErr *cb_errors.NotFoundError
			require.ErrorAs(t, err, &notFoundErr)
			assert.Equal(t, "participant_not_found", notFoundErr.Code)
		})
	})

	t.Run("Given the unit of work fails to start", func(t *testing.T) {
		t.Parallel()

		participant := model_builders.NewUserParticipantBuilder().Build()

		initSuite := func(suite *WhenIngestingMessageTestingSuite) {
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), participant.ID).
				Return(participant, nil).
				Times(1)
			suite.mockParticipantRoleResolver.EXPECT().Resolve(gomock.Any(), participant).Return(nil, nil).Times(1)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(nil, assert.AnError).Times(1)
		}

		t.Run("Should return the error without saving the message", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Ingest(
				context.Background(),
				&requests.IngestMessageRequest{
					ConversationID: uuid.New(),
					ParticipantID:  participant.ID,
					Content:        "hi",
				},
			)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to start the unit of work")
		})
	})

	t.Run("Given getting the conversation fails", func(t *testing.T) {
		t.Parallel()

		participant := model_builders.NewUserParticipantBuilder().Build()

		initSuite := func(suite *WhenIngestingMessageTestingSuite, request *requests.IngestMessageRequest) {
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), participant.ID).
				Return(participant, nil).
				Times(1)
			suite.mockParticipantRoleResolver.EXPECT().Resolve(gomock.Any(), participant).Return(nil, nil).Times(1)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, request.ConversationID, runtime_common_repositories.ToLock).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			request := generateValidIngestMessageRequest()
			request.ParticipantID = participant.ID
			initSuite(suite, request)

			_, err := suite.sut.Ingest(context.Background(), request)

			assert.ErrorIs(t, err, assert.AnError)
		})
	})

	t.Run("Given conversation does not exist", func(t *testing.T) {
		t.Parallel()

		participant := model_builders.NewUserParticipantBuilder().Build()

		initSuite := func(suite *WhenIngestingMessageTestingSuite, request *requests.IngestMessageRequest) {
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), participant.ID).
				Return(participant, nil).
				Times(1)
			suite.mockParticipantRoleResolver.EXPECT().Resolve(gomock.Any(), participant).Return(nil, nil).Times(1)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, request.ConversationID, runtime_common_repositories.ToLock).
				Return(nil, nil).
				Times(1)
		}

		t.Run("Should return a not found error", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			request := generateValidIngestMessageRequest()
			request.ParticipantID = participant.ID
			initSuite(suite, request)

			_, err := suite.sut.Ingest(context.Background(), request)

			var notFoundErr *cb_errors.NotFoundError
			require.ErrorAs(t, err, &notFoundErr)
			assert.Equal(t, "conversation_not_found", notFoundErr.Code)
		})
	})

	t.Run("Given reopening the conversation fails", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().WithStatus(enums.ConversationStatusConcluded).Build()
		participant := model_builders.NewUserParticipantBuilder().Build()

		initSuite := func(suite *WhenIngestingMessageTestingSuite) {
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), participant.ID).
				Return(participant, nil).
				Times(1)
			suite.mockParticipantRoleResolver.EXPECT().Resolve(gomock.Any(), participant).Return(nil, nil).Times(1)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, conversation.ID, runtime_common_repositories.ToLock).
				Return(conversation, nil).
				Times(1)
			suite.mockConversationRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Ingest(
				context.Background(),
				&requests.IngestMessageRequest{
					ConversationID: conversation.ID,
					ParticipantID:  participant.ID,
					Content:        "hi",
				},
			)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to reopen concluded conversation")
		})
	})

	t.Run("Given saving the message fails", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().Build()
		participant := model_builders.NewUserParticipantBuilder().Build()

		initSuite := func(suite *WhenIngestingMessageTestingSuite) {
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), participant.ID).
				Return(participant, nil).
				Times(1)
			suite.mockParticipantRoleResolver.EXPECT().Resolve(gomock.Any(), participant).Return(nil, nil).Times(1)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, conversation.ID, runtime_common_repositories.ToLock).
				Return(conversation, nil).
				Times(1)
			suite.mockConversationMessageRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Ingest(
				context.Background(),
				&requests.IngestMessageRequest{
					ConversationID: conversation.ID,
					ParticipantID:  participant.ID,
					Content:        "hi",
				},
			)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to save message")
		})
	})

	t.Run("Given the unit of work fails to commit", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().Build()
		participant := model_builders.NewUserParticipantBuilder().Build()

		initSuite := func(suite *WhenIngestingMessageTestingSuite) {
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), participant.ID).
				Return(participant, nil).
				Times(1)
			suite.mockParticipantRoleResolver.EXPECT().Resolve(gomock.Any(), participant).Return(nil, nil).Times(1)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, conversation.ID, runtime_common_repositories.ToLock).
				Return(conversation, nil).
				Times(1)
			suite.mockConversationMessageRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				Return(&models.ConversationMessage{}, nil).
				Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(assert.AnError).Times(1)
		}

		t.Run("Should return the error without recording an ingested message", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Ingest(
				context.Background(),
				&requests.IngestMessageRequest{
					ConversationID: conversation.ID,
					ParticipantID:  participant.ID,
					Content:        "hi",
				},
			)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to commit the unit of work")
		})
	})

	t.Run("Given conversation is concluded and message is from an unpaired user", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().Build()
		conversation.Status = enums.ConversationStatusConcluded
		userParticipant := model_builders.NewUserParticipantBuilder().Build()

		initSuite := func(suite *WhenIngestingMessageTestingSuite, request *requests.IngestMessageRequest) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.mockParticipantRoleResolver.EXPECT().Resolve(gomock.Any(), gomock.Any()).Return(nil, nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, conversation.ID, runtime_common_repositories.ToLock).
				Return(conversation, nil).
				Times(1)
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), userParticipant.ID).
				Return(userParticipant, nil).
				Times(1)
			suite.mockConversationRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, c *models.Conversation) (*models.Conversation, error) {
					assert.Equal(t, enums.ConversationStatusActive, c.Status)
					assert.NotNil(t, c.UnconcludedAt)
					return c, nil
				}).
				Times(1)
			suite.mockConversationMessageRepository.EXPECT().Save(suite.unitOfWorkCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, m *models.ConversationMessage) (*models.ConversationMessage, error) {
					return m, nil
				}).
				Times(1)
		}

		t.Run("Should reopen the conversation and ingest the message", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			request := &requests.IngestMessageRequest{
				ConversationID: conversation.ID,
				ParticipantID:  userParticipant.ID,
				Content:        "back online",
			}
			initSuite(suite, request)

			suite.mockBrokerMetrics.EXPECT().RecordMessageIngested(gomock.Any(), "unknown")

			message, err := suite.sut.Ingest(context.Background(), request)

			assert.NoError(t, err)
			assert.Equal(t, request.Content, message.Content)
		})
	})

	t.Run("Given conversation is concluded and message is from a paired human-agent", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().Build()
		conversation.Status = enums.ConversationStatusConcluded
		humanAgent := model_builders.NewAgentParticipantBuilder().Build()

		initSuite := func(suite *WhenIngestingMessageTestingSuite, request *requests.IngestMessageRequest) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.mockParticipantRoleResolver.EXPECT().
				Resolve(gomock.Any(), gomock.Any()).
				Return(lo.ToPtr(enums.ParticipantRoleHuman), nil).
				Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, conversation.ID, runtime_common_repositories.ToLock).
				Return(conversation, nil).
				Times(1)
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), humanAgent.ID).
				Return(humanAgent, nil).
				Times(1)
			suite.mockConversationRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, c *models.Conversation) (*models.Conversation, error) {
					assert.Equal(t, enums.ConversationStatusActive, c.Status)
					assert.NotNil(t, c.UnconcludedAt)
					return c, nil
				}).
				Times(1)
			suite.mockConversationMessageRepository.EXPECT().Save(suite.unitOfWorkCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, m *models.ConversationMessage) (*models.ConversationMessage, error) {
					return m, nil
				}).
				Times(1)
		}

		t.Run("Should reopen the conversation and ingest the message", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			request := &requests.IngestMessageRequest{
				ConversationID: conversation.ID,
				ParticipantID:  humanAgent.ID,
				Content:        "back online",
			}
			initSuite(suite, request)

			suite.mockBrokerMetrics.EXPECT().RecordMessageIngested(gomock.Any(), string(enums.ParticipantRoleHuman))

			message, err := suite.sut.Ingest(context.Background(), request)

			assert.NoError(t, err)
			assert.Equal(t, request.Content, message.Content)
		})
	})

	t.Run("Given conversation is concluded and message is from an AI agent", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().Build()
		conversation.Status = enums.ConversationStatusConcluded
		aiAgent := model_builders.NewAgentParticipantBuilder().Build()

		initSuite := func(suite *WhenIngestingMessageTestingSuite, request *requests.IngestMessageRequest) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.mockParticipantRoleResolver.EXPECT().
				Resolve(gomock.Any(), gomock.Any()).
				Return(lo.ToPtr(enums.ParticipantRoleClone), nil).
				Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, conversation.ID, runtime_common_repositories.ToLock).
				Return(conversation, nil).
				Times(1)
			suite.mockParticipantRepository.EXPECT().GetById(gomock.Any(), aiAgent.ID).Return(aiAgent, nil).Times(1)
			// No Save on the conversation repository — AI agents must not reopen.
			suite.mockConversationMessageRepository.EXPECT().Save(suite.unitOfWorkCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, m *models.ConversationMessage) (*models.ConversationMessage, error) {
					return m, nil
				}).
				Times(1)
		}

		t.Run("Should ingest the message without reopening the conversation", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			request := &requests.IngestMessageRequest{
				ConversationID: conversation.ID,
				ParticipantID:  aiAgent.ID,
				Content:        "final word",
			}
			initSuite(suite, request)

			suite.mockBrokerMetrics.EXPECT().RecordMessageIngested(gomock.Any(), string(enums.ParticipantRoleClone))

			message, err := suite.sut.Ingest(context.Background(), request)

			assert.NoError(t, err)
			assert.Equal(t, request.Content, message.Content)
		})
	})

	t.Run("Given conversation and participant exist", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().Build()
		participant := model_builders.NewAgentParticipantBuilder().Build()

		initSuite := func(suite *WhenIngestingMessageTestingSuite, request *requests.IngestMessageRequest) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.mockParticipantRoleResolver.EXPECT().
				Resolve(gomock.Any(), gomock.Any()).
				Return(lo.ToPtr(enums.ParticipantRoleClone), nil).
				Times(1)
			suite.mockConversationRepository.EXPECT().
				GetById(suite.unitOfWorkCtx, conversation.ID, runtime_common_repositories.ToLock).
				Return(conversation, nil).
				Times(1)
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), participant.ID).
				Return(participant, nil).
				Times(1)
			suite.mockConversationMessageRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, m *models.ConversationMessage) (*models.ConversationMessage, error) {
					assert.Equal(t, conversation.ID, m.ConversationID)
					assert.Equal(t, participant.ID, m.ParticipantID)
					assert.Equal(t, request.Content, m.Content)
					return m, nil
				}).
				Times(1)
		}

		t.Run("Should persist and return the message", func(t *testing.T) {
			t.Parallel()

			suite := WhenIngestingMessageBeforeEach(t)
			request := &requests.IngestMessageRequest{
				ConversationID: conversation.ID,
				ParticipantID:  participant.ID,
				Content:        "hi",
			}
			initSuite(suite, request)

			suite.mockBrokerMetrics.EXPECT().RecordMessageIngested(gomock.Any(), string(enums.ParticipantRoleClone))

			message, err := suite.sut.Ingest(context.Background(), request)

			assert.NoError(t, err)
			assert.Equal(t, request.Content, message.Content)
		})
	})
}
