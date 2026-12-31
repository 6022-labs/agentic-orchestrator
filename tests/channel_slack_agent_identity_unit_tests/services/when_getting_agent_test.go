package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/responses"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_identity/services"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_mocks/use_cases_mocks"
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

	sut := services.NewAgentDirectory(mockGetAgent)

	return &WhenGettingAgentTestingSuite{
		sut: sut,

		mockGetAgent: mockGetAgent,
	}
}

func TestWhenGettingAgent(t *testing.T) {
	t.Parallel()

	request := &requests.AgentByCollectionTokenIdRequest{
		AgentCollectionAddress: "0xabc",
		AgentCollectionTokenId: 7,
	}

	t.Run("Given the use case fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentTestingSuite) {
			suite.mockGetAgent.EXPECT().
				Get(gomock.Any(), request).
				Return(nil, errors.New("boom")).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetAgent(context.Background(), "0xabc", 7)

			assert.EqualError(t, err, "agent identity failed: boom")
			assert.Nil(t, result)
		})
	})

	t.Run("Given the use case rejects the request with a validation error", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentTestingSuite) {
			suite.mockGetAgent.EXPECT().
				Get(gomock.Any(), request).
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
				Get(gomock.Any(), request).
				Return(nil, cb_errors.NewNotFoundError("agent_not_found", "Agent not found")).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetAgent(context.Background(), "0xabc", 7)

			assert.EqualError(t, err, "agent 0xabc/7 not found")
			assert.Nil(t, result)
		})
	})

	t.Run("Given the agent has no role attribute", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentTestingSuite) {
			suite.mockGetAgent.EXPECT().
				Get(gomock.Any(), request).
				Return(&responses.AgentResponse{Attributes: map[string]string{}}, nil).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetAgent(context.Background(), "0xabc", 7)

			assert.ErrorContains(t, err, "failed to set agent role: invalid AgentRole: ")
			assert.Nil(t, result)
		})
	})

	t.Run("Given the agent exists with a role attribute", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentTestingSuite) {
			suite.mockGetAgent.EXPECT().
				Get(gomock.Any(), request).
				Return(&responses.AgentResponse{
					Owner:             lo.ToPtr("0xowner"),
					EnsDomain:         "ada.eth",
					Images:            map[string]string{"icon": "cid123"},
					Attributes:        map[string]string{"role": "clone"},
					CollectionAddress: "0xabc",
					CollectionTokenId: lo.ToPtr(uint64(7)),
				}, nil).
				Times(1)
		}

		t.Run("Should return the mapped slack agent", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.GetAgent(context.Background(), "0xabc", 7)

			assert.NoError(t, err)
			if assert.NotNil(t, result) {
				assert.Equal(t, enums.AgentRoleClone, result.Role)
				assert.Equal(t, "0xowner", result.OwnerWallet)
				assert.Equal(t, "ada.eth", result.EnsDomain)
				assert.Equal(t, uint64(7), result.CollectionTokenId)
				assert.Equal(t, "0xabc", result.CollectionAddress)
				assert.Equal(t, "cid123", *result.IconImageCid)
			}
		})
	})
}
