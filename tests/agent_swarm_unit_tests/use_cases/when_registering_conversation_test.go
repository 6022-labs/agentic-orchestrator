package use_cases_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	broker_metrics_mocks "github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/metrics_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	runtime_common_mocks "github.com/6022-labs/agentic-orchestrator/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type WhenRegisteringConversationTestingSuite struct {
	mockBrokerMetrics *broker_metrics_mocks.MockBrokerMetricsInterface
	sut               *use_cases.RegisterConversation

	mockBridgeRepository                  *repositories_mocks.MockBridgeRepositoryInterface
	mockConversationRepository            *repositories_mocks.MockConversationRepositoryInterface
	mockConversationParticipantRepository *repositories_mocks.MockConversationParticipantRepositoryInterface
	mockParticipantRepository             *repositories_mocks.MockParticipantRepositoryInterface

	mockUnitOfWorkFactory *runtime_common_mocks.MockUnitOfWorkFactoryInterface
	mockUnitOfWork        *runtime_common_mocks.MockUnitOfWorkInterface
	unitOfWorkCtx         context.Context
}

func WhenRegisteringConversationBeforeEach(t *testing.T) *WhenRegisteringConversationTestingSuite {
	mockController := gomock.NewController(t)

	mockBrokerMetrics := broker_metrics_mocks.NewMockBrokerMetricsInterface(mockController)

	mockBridgeRepository := repositories_mocks.NewMockBridgeRepositoryInterface(mockController)
	mockConversationRepository := repositories_mocks.NewMockConversationRepositoryInterface(mockController)
	mockConversationParticipantRepository := repositories_mocks.NewMockConversationParticipantRepositoryInterface(
		mockController,
	)
	mockParticipantRepository := repositories_mocks.NewMockParticipantRepositoryInterface(mockController)

	mockUnitOfWorkFactory := runtime_common_mocks.NewMockUnitOfWorkFactoryInterface(mockController)
	mockUnitOfWork := runtime_common_mocks.NewMockUnitOfWorkInterface(mockController)
	unitOfWorkCtx := context.WithValue(context.Background(), unitOfWorkCtxKey{}, true)
	mockUnitOfWork.EXPECT().Context().Return(unitOfWorkCtx).AnyTimes()

	sut := use_cases.NewRegisterConversation(
		mockBrokerMetrics,
		mockBridgeRepository,
		mockConversationRepository,
		mockConversationParticipantRepository,
		mockParticipantRepository,
		mockUnitOfWorkFactory,
	)

	return &WhenRegisteringConversationTestingSuite{
		mockBrokerMetrics: mockBrokerMetrics,
		sut:               sut,

		mockBridgeRepository:                  mockBridgeRepository,
		mockConversationRepository:            mockConversationRepository,
		mockConversationParticipantRepository: mockConversationParticipantRepository,
		mockParticipantRepository:             mockParticipantRepository,
		mockUnitOfWorkFactory:                 mockUnitOfWorkFactory,
		mockUnitOfWork:                        mockUnitOfWork,
		unitOfWorkCtx:                         unitOfWorkCtx,
	}
}

func generateValidRegisterConversationRequest() *requests.RegisterConversationRequest {
	return &requests.RegisterConversationRequest{
		BridgeID: uuid.New(),
	}
}

func TestWhenRegisteringConversation(t *testing.T) {
	t.Parallel()

	t.Run("Given request is invalid", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringConversationBeforeEach(t)
			request := generateValidRegisterConversationRequest()
			request.BridgeID = uuid.Nil

			_, err := suite.sut.Register(context.Background(), request)

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "bridgeId", validationError.Field)
		})
	})

	t.Run("Given the bridge does not exist", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRegisteringConversationTestingSuite, request *requests.RegisterConversationRequest) {
			suite.mockBridgeRepository.EXPECT().
				GetById(gomock.Any(), request.BridgeID).
				Return(nil, nil).
				Times(1)
		}

		t.Run("Should return a not found error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringConversationBeforeEach(t)
			request := generateValidRegisterConversationRequest()
			initSuite(suite, request)

			_, err := suite.sut.Register(context.Background(), request)

			var notFoundErr *cb_errors.NotFoundError
			require.ErrorAs(t, err, &notFoundErr)
			assert.Equal(t, "bridge_not_found", notFoundErr.Code)
		})
	})

	t.Run("Given a participant does not exist", func(t *testing.T) {
		t.Parallel()

		bridge := model_builders.NewBridgeBuilder().Build()
		missingParticipantId := uuid.New()

		initSuite := func(suite *WhenRegisteringConversationTestingSuite) {
			suite.mockBridgeRepository.EXPECT().GetById(gomock.Any(), bridge.ID).Return(bridge, nil).Times(1)
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), missingParticipantId).
				Return(nil, nil).
				Times(1)
		}

		t.Run("Should return a not found error before saving the conversation", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringConversationBeforeEach(t)
			request := &requests.RegisterConversationRequest{
				BridgeID:       bridge.ID,
				ParticipantIDs: []uuid.UUID{missingParticipantId},
			}
			initSuite(suite)

			_, err := suite.sut.Register(context.Background(), request)

			var notFoundErr *cb_errors.NotFoundError
			require.ErrorAs(t, err, &notFoundErr)
			assert.Equal(t, "participant_not_found", notFoundErr.Code)
		})
	})

	t.Run("Given the unit of work fails to start", func(t *testing.T) {
		t.Parallel()

		bridge := model_builders.NewBridgeBuilder().Build()
		participant := model_builders.NewAgentParticipantBuilder().Build()

		initSuite := func(suite *WhenRegisteringConversationTestingSuite) {
			suite.mockBridgeRepository.EXPECT().GetById(gomock.Any(), bridge.ID).Return(bridge, nil).Times(1)
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), participant.ID).
				Return(participant, nil).
				Times(1)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(nil, assert.AnError).Times(1)
		}

		t.Run("Should return the error without saving the conversation", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringConversationBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Register(
				context.Background(),
				&requests.RegisterConversationRequest{BridgeID: bridge.ID, ParticipantIDs: []uuid.UUID{participant.ID}},
			)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to start the unit of work")
		})
	})

	t.Run("Given saving the conversation fails", func(t *testing.T) {
		t.Parallel()

		bridge := model_builders.NewBridgeBuilder().Build()
		participant := model_builders.NewAgentParticipantBuilder().Build()

		initSuite := func(suite *WhenRegisteringConversationTestingSuite) {
			suite.mockBridgeRepository.EXPECT().GetById(gomock.Any(), bridge.ID).Return(bridge, nil).Times(1)
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), participant.ID).
				Return(participant, nil).
				Times(1)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringConversationBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Register(
				context.Background(),
				&requests.RegisterConversationRequest{BridgeID: bridge.ID, ParticipantIDs: []uuid.UUID{participant.ID}},
			)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to save conversation")
		})
	})

	t.Run("Given attaching a participant fails", func(t *testing.T) {
		t.Parallel()

		bridge := model_builders.NewBridgeBuilder().Build()
		participant := model_builders.NewAgentParticipantBuilder().Build()
		conversation := model_builders.NewConversationBuilder().Build()

		initSuite := func(suite *WhenRegisteringConversationTestingSuite) {
			suite.mockBridgeRepository.EXPECT().GetById(gomock.Any(), bridge.ID).Return(bridge, nil).Times(1)
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), participant.ID).
				Return(participant, nil).
				Times(1)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				Return(conversation, nil).
				Times(1)
			suite.mockConversationParticipantRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should roll back and return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringConversationBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Register(
				context.Background(),
				&requests.RegisterConversationRequest{BridgeID: bridge.ID, ParticipantIDs: []uuid.UUID{participant.ID}},
			)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to attach participant")
		})
	})

	t.Run("Given the unit of work fails to commit", func(t *testing.T) {
		t.Parallel()

		bridge := model_builders.NewBridgeBuilder().Build()
		participant := model_builders.NewAgentParticipantBuilder().Build()
		conversation := model_builders.NewConversationBuilder().Build()

		initSuite := func(suite *WhenRegisteringConversationTestingSuite) {
			suite.mockBridgeRepository.EXPECT().GetById(gomock.Any(), bridge.ID).Return(bridge, nil).Times(1)
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), participant.ID).
				Return(participant, nil).
				Times(1)
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockConversationRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				Return(conversation, nil).
				Times(1)
			suite.mockConversationParticipantRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				Return(&models.ConversationParticipant{}, nil).
				Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(assert.AnError).Times(1)
		}

		t.Run("Should return the error without recording a started conversation", func(t *testing.T) {
			t.Parallel()

			suite := WhenRegisteringConversationBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Register(
				context.Background(),
				&requests.RegisterConversationRequest{BridgeID: bridge.ID, ParticipantIDs: []uuid.UUID{participant.ID}},
			)

			assert.ErrorIs(t, err, assert.AnError)
			assert.ErrorContains(t, err, "failed to commit the unit of work")
		})
	})

	t.Run("Given the bridge and participants exist", func(t *testing.T) {
		t.Parallel()

		bridge := model_builders.NewBridgeBuilder().Build()
		participant1 := model_builders.NewAgentParticipantBuilder().Build()
		participant2 := model_builders.NewUserParticipantBuilder().Build()

		initSuite := func(suite *WhenRegisteringConversationTestingSuite, request *requests.RegisterConversationRequest) {
			suite.mockUnitOfWorkFactory.EXPECT().Start(gomock.Any()).Return(suite.mockUnitOfWork, nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Rollback().Return(nil).Times(1)
			suite.mockUnitOfWork.EXPECT().Commit().Return(nil).Times(1)
			suite.mockBridgeRepository.EXPECT().GetById(gomock.Any(), bridge.ID).Return(bridge, nil).Times(1)
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), participant1.ID).
				Return(participant1, nil).
				Times(1)
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), participant2.ID).
				Return(participant2, nil).
				Times(1)

			suite.mockConversationRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, c *models.Conversation) (*models.Conversation, error) {
					assert.Equal(t, bridge.ID, c.BridgeID)
					assert.Equal(t, request.Description, c.Description)
					c.ID = uuid.New()
					return c, nil
				}).
				Times(1)

			suite.mockConversationParticipantRepository.EXPECT().
				Save(suite.unitOfWorkCtx, gomock.Any()).
				DoAndReturn(func(_ context.Context, link *models.ConversationParticipant) (*models.ConversationParticipant, error) {
					assert.Contains(t, []uuid.UUID{participant1.ID, participant2.ID}, link.ParticipantID)
					return link, nil
				}).
				Times(2)
		}

		t.Run("Should create the conversation and attach all participants", func(t *testing.T) {
			t.Parallel()

			description := "channel description"
			suite := WhenRegisteringConversationBeforeEach(t)
			request := &requests.RegisterConversationRequest{
				BridgeID:       bridge.ID,
				Description:    &description,
				ParticipantIDs: []uuid.UUID{participant1.ID, participant2.ID},
			}
			initSuite(suite, request)

			suite.mockBrokerMetrics.EXPECT().RecordConversationStarted(gomock.Any())

			conversation, err := suite.sut.Register(context.Background(), request)

			assert.NoError(t, err)
			assert.NotEqual(t, uuid.Nil, conversation.ID)
			assert.Equal(t, bridge.ID, conversation.BridgeID)
		})
	})
}
