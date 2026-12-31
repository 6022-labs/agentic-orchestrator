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

type WhenGettingMintedAgentByEnsDomainTestingSuite struct {
	sut *services.AgentDirectory

	mockGetMintedAgentByEnsDomain *use_cases_mocks.MockGetMintedAgentByEnsDomainInterface
}

func WhenGettingMintedAgentByEnsDomainBeforeEach(t *testing.T) *WhenGettingMintedAgentByEnsDomainTestingSuite {
	mockController := gomock.NewController(t)

	mockGetAgent := use_cases_mocks.NewMockGetAgentInterface(mockController)
	mockGetMintedAgentByEnsDomain := use_cases_mocks.NewMockGetMintedAgentByEnsDomainInterface(mockController)

	sut := services.NewAgentDirectory(mockGetAgent, mockGetMintedAgentByEnsDomain)

	return &WhenGettingMintedAgentByEnsDomainTestingSuite{
		sut: sut,

		mockGetMintedAgentByEnsDomain: mockGetMintedAgentByEnsDomain,
	}
}

func TestWhenGettingMintedAgentByEnsDomain(t *testing.T) {
	t.Parallel()

	t.Run("Given the use case fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingMintedAgentByEnsDomainTestingSuite) {
			suite.mockGetMintedAgentByEnsDomain.EXPECT().
				Get(gomock.Any(), &requests.GetAgentByEnsDomainRequest{EnsDomain: "ada.eth"}).
				Return(nil, errors.New("boom")).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingMintedAgentByEnsDomainBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetMintedAgentByEnsDomain(context.Background(), "ada.eth")

			assert.ErrorContains(t, err, "agent identity failed")
			assert.Nil(t, result)
		})
	})

	t.Run("Given the use case rejects the request with a validation error", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingMintedAgentByEnsDomainTestingSuite) {
			suite.mockGetMintedAgentByEnsDomain.EXPECT().
				Get(gomock.Any(), &requests.GetAgentByEnsDomainRequest{EnsDomain: "ada.eth"}).
				Return(nil, cb_errors.NewValidationError("field", "invalid")).
				Times(1)
		}

		t.Run("Should not expose the validation error type", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingMintedAgentByEnsDomainBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.GetMintedAgentByEnsDomain(context.Background(), "ada.eth")

			var validationError *cb_errors.ValidationError
			assert.ErrorContains(t, err, "agent identity failed")
			assert.False(t, errors.As(err, &validationError))
		})
	})

	t.Run("Given the agent does not exist", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingMintedAgentByEnsDomainTestingSuite) {
			suite.mockGetMintedAgentByEnsDomain.EXPECT().
				Get(gomock.Any(), &requests.GetAgentByEnsDomainRequest{EnsDomain: "ada.eth"}).
				Return(nil, cb_errors.NewNotFoundError("agent_not_found", "Agent not found")).
				Times(1)
		}

		t.Run("Should return nil without error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingMintedAgentByEnsDomainBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetMintedAgentByEnsDomain(context.Background(), "ada.eth")

			assert.NoError(t, err)
			assert.Nil(t, result)
		})
	})

	t.Run("Given the agent exists", func(t *testing.T) {
		t.Parallel()

		agentId := uuid.New()

		initSuite := func(suite *WhenGettingMintedAgentByEnsDomainTestingSuite) {
			suite.mockGetMintedAgentByEnsDomain.EXPECT().
				Get(gomock.Any(), &requests.GetAgentByEnsDomainRequest{EnsDomain: "ada.eth"}).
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

			suite := WhenGettingMintedAgentByEnsDomainBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetMintedAgentByEnsDomain(context.Background(), "ada.eth")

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
