package use_cases_test

import (
	"context"

	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type WhenAttachingParticipantTestingSuite struct {
	sut *use_cases.AttachParticipant

	mockConversationRepository            *repositories_mocks.MockConversationRepositoryInterface
	mockParticipantRepository             *repositories_mocks.MockParticipantRepositoryInterface
	mockConversationParticipantRepository *repositories_mocks.MockConversationParticipantRepositoryInterface
}

func WhenAttachingParticipantBeforeEach(t *testing.T) *WhenAttachingParticipantTestingSuite {
	mockController := gomock.NewController(t)

	mockConversationRepository := repositories_mocks.NewMockConversationRepositoryInterface(mockController)
	mockParticipantRepository := repositories_mocks.NewMockParticipantRepositoryInterface(mockController)
	mockConversationParticipantRepository := repositories_mocks.NewMockConversationParticipantRepositoryInterface(
		mockController,
	)

	sut := use_cases.NewAttachParticipant(
		mockConversationRepository,
		mockParticipantRepository,
		mockConversationParticipantRepository,
	)

	return &WhenAttachingParticipantTestingSuite{
		sut: sut,

		mockConversationRepository:            mockConversationRepository,
		mockParticipantRepository:             mockParticipantRepository,
		mockConversationParticipantRepository: mockConversationParticipantRepository,
	}
}

func generateValidConversationParticipantRequest() *requests.ConversationParticipantRequest {
	return &requests.ConversationParticipantRequest{
		ConversationID: uuid.New(),
		ParticipantID:  uuid.New(),
	}
}

func TestWhenAttachingParticipant(t *testing.T) {
	t.Parallel()

	t.Run("Given request is invalid", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			suite := WhenAttachingParticipantBeforeEach(t)
			request := generateValidConversationParticipantRequest()
			request.ConversationID = uuid.Nil

			err := suite.sut.Attach(context.Background(), request)

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "conversationId", validationError.Field)
		})
	})

	t.Run("Given conversation does not exist", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAttachingParticipantTestingSuite, request *requests.ConversationParticipantRequest) {
			suite.mockConversationRepository.EXPECT().
				GetById(gomock.Any(), request.ConversationID).
				Return(nil, nil).
				Times(1)
		}

		t.Run("Should return a not found error", func(t *testing.T) {
			t.Parallel()

			suite := WhenAttachingParticipantBeforeEach(t)
			request := generateValidConversationParticipantRequest()
			initSuite(suite, request)

			err := suite.sut.Attach(context.Background(), request)

			var notFoundErr *cb_errors.NotFoundError
			require.ErrorAs(t, err, &notFoundErr)
			assert.Equal(t, "conversation_not_found", notFoundErr.Code)
		})
	})

	t.Run("Given participant does not exist", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().Build()

		initSuite := func(suite *WhenAttachingParticipantTestingSuite, request *requests.ConversationParticipantRequest) {
			suite.mockConversationRepository.EXPECT().
				GetById(gomock.Any(), conversation.ID).
				Return(conversation, nil).
				Times(1)
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), request.ParticipantID).
				Return(nil, nil).
				Times(1)
		}

		t.Run("Should return a not found error", func(t *testing.T) {
			t.Parallel()

			suite := WhenAttachingParticipantBeforeEach(t)
			request := &requests.ConversationParticipantRequest{
				ConversationID: conversation.ID,
				ParticipantID:  uuid.New(),
			}
			initSuite(suite, request)

			err := suite.sut.Attach(context.Background(), request)

			var notFoundErr *cb_errors.NotFoundError
			require.ErrorAs(t, err, &notFoundErr)
			assert.Equal(t, "participant_not_found", notFoundErr.Code)
		})
	})

	t.Run("Given conversation and participant exist", func(t *testing.T) {
		t.Parallel()

		conversation := model_builders.NewConversationBuilder().Build()
		participant := model_builders.NewAgentParticipantBuilder().Build()

		initSuite := func(suite *WhenAttachingParticipantTestingSuite) {
			suite.mockConversationRepository.EXPECT().
				GetById(gomock.Any(), conversation.ID).
				Return(conversation, nil).
				Times(1)
			suite.mockParticipantRepository.EXPECT().
				GetById(gomock.Any(), participant.ID).
				Return(participant, nil).
				Times(1)
			suite.mockConversationParticipantRepository.EXPECT().
				Save(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, link *models.ConversationParticipant) (*models.ConversationParticipant, error) {
					assert.Equal(t, conversation.ID, link.ConversationID)
					assert.Equal(t, participant.ID, link.ParticipantID)
					return link, nil
				}).
				Times(1)
		}

		t.Run("Should save the link", func(t *testing.T) {
			t.Parallel()

			suite := WhenAttachingParticipantBeforeEach(t)
			request := &requests.ConversationParticipantRequest{
				ConversationID: conversation.ID,
				ParticipantID:  participant.ID,
			}
			initSuite(suite)

			err := suite.sut.Attach(context.Background(), request)

			assert.NoError(t, err)
		})
	})
}
