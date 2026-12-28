package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/responses"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_agent_identity/services"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_mocks/use_cases_mocks"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingAgentTestingSuite struct {
	sut *services.AgentDirectory

	mockGetAgent *use_cases_mocks.MockGetAgentInterface
}

func WhenGettingAgentBeforeEach(t *testing.T) *WhenGettingAgentTestingSuite {
	mockController := gomock.NewController(t)

	mockGetAgent := use_cases_mocks.NewMockGetAgentInterface(mockController)
	mockGetMintedAgentByEnsDomain := use_cases_mocks.NewMockGetMintedAgentByEnsDomainInterface(mockController)

	sut := services.NewAgentDirectory(mockGetAgent, mockGetMintedAgentByEnsDomain)

	return &WhenGettingAgentTestingSuite{
		sut: sut,

		mockGetAgent: mockGetAgent,
	}
}

func TestWhenGettingAgent(t *testing.T) {
	t.Parallel()

	t.Run("Given the use case fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentTestingSuite) {
			suite.mockGetAgent.EXPECT().
				Get(gomock.Any(), &requests.AgentByCollectionTokenIdRequest{
					AgentCollectionAddress: "0xabc",
					AgentCollectionTokenId: 7,
				}).
				Return(nil, errors.New("boom")).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetAgent(context.Background(), "0xabc", 7)

			assert.ErrorContains(t, err, "agent identity failed")
			assert.Nil(t, result)
		})
	})

	t.Run("Given the use case rejects the request with a validation error", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentTestingSuite) {
			suite.mockGetAgent.EXPECT().
				Get(gomock.Any(), &requests.AgentByCollectionTokenIdRequest{
					AgentCollectionAddress: "0xabc",
					AgentCollectionTokenId: 7,
				}).
				Return(nil, cb_errors.NewValidationError("field", "invalid")).
				Times(1)
		}

		t.Run("Should not expose the validation error type", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.GetAgent(context.Background(), "0xabc", 7)

			var validationError *cb_errors.ValidationError
			assert.ErrorContains(t, err, "agent identity failed")
			assert.False(t, errors.As(err, &validationError))
		})
	})

	t.Run("Given the agent does not exist", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentTestingSuite) {
			suite.mockGetAgent.EXPECT().
				Get(gomock.Any(), &requests.AgentByCollectionTokenIdRequest{
					AgentCollectionAddress: "0xabc",
					AgentCollectionTokenId: 7,
				}).
				Return(nil, cb_errors.NewNotFoundError("agent_not_found", "Agent not found")).
				Times(1)
		}

		t.Run("Should return nil without error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetAgent(context.Background(), "0xabc", 7)

			assert.NoError(t, err)
			assert.Nil(t, result)
		})
	})

	t.Run("Given the agent exists", func(t *testing.T) {
		t.Parallel()

		agentId := uuid.New()

		initSuite := func(suite *WhenGettingAgentTestingSuite) {
			suite.mockGetAgent.EXPECT().
				Get(gomock.Any(), &requests.AgentByCollectionTokenIdRequest{
					AgentCollectionAddress: "0xabc",
					AgentCollectionTokenId: 7,
				}).
				Return(&responses.AgentResponse{
					ID:                agentId,
					Name:              "Ada",
					EnsDomain:         "ada.eth",
					Attributes:        map[string]string{"role": "clone"},
					CollectionAddress: "0xabc",
					CollectionTokenId: lo.ToPtr(uint64(7)),
				}, nil).
				Times(1)
		}

		t.Run("Should return the mapped agent", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetAgent(context.Background(), "0xabc", 7)

			assert.NoError(t, err)
			if assert.NotNil(t, result) {
				assert.Equal(t, agentId, result.ID)
				assert.Equal(t, "Ada", result.Name)
				assert.Equal(t, "ada.eth", result.EnsDomain)
				assert.Equal(t, map[string]string{"role": "clone"}, result.Attributes)
				assert.Equal(t, "0xabc", result.CollectionAddress)
				assert.Equal(t, uint64(7), *result.CollectionTokenId)
			}
		})
	})
}
