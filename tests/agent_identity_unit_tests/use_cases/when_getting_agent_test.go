package use_cases_test

import (
	"context"

	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/requests"
	common_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingAgentTestingSuite struct {
	sut *use_cases.GetAgent

	mockAgentRepository        *repositories_mocks.MockAgentRepositoryInterface
	mockAgentAddressRepository *repositories_mocks.MockAgentAddressRepositoryInterface
}

func WhenGettingAgentBeforeEach(t *testing.T) *WhenGettingAgentTestingSuite {
	mockController := gomock.NewController(t)

	mockAgentRepository := repositories_mocks.NewMockAgentRepositoryInterface(mockController)
	mockAgentAddressRepository := repositories_mocks.NewMockAgentAddressRepositoryInterface(mockController)

	sut := use_cases.NewGetAgent(mockAgentRepository, mockAgentAddressRepository)

	return &WhenGettingAgentTestingSuite{
		sut:                        sut,
		mockAgentRepository:        mockAgentRepository,
		mockAgentAddressRepository: mockAgentAddressRepository,
	}
}

func TestWhenGettingAgent(t *testing.T) {
	t.Parallel()

	t.Run("Given a collection address without the 0x prefix", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without querying the repository", func(t *testing.T) {
			t.Parallel()
			basics := WhenGettingAgentBeforeEach(t)

			req := &requests.AgentByCollectionTokenIdRequest{
				AgentCollectionAddress: "1234567890abcdef1234567890abcdef12345678",
				AgentCollectionTokenId: 1,
			}
			resp, err := basics.sut.Get(context.Background(), req)

			assert.Nil(t, resp)
			var validationError *common_errors.ValidationError
			if assert.ErrorAs(t, err, &validationError) {
				assert.Equal(t, "agentCollectionAddress", validationError.Field)
			}
		})
	})

	t.Run("Given a checksummed collection address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should look the agent up by its lowercased collection address", func(t *testing.T) {
			t.Parallel()
			basics := WhenGettingAgentBeforeEach(t)

			agent := model_builders.NewAgentBuilder().
				WithCollectionAddress("0xabcdef0000000000000000000000000000000001").
				Build()

			basics.mockAgentRepository.EXPECT().
				GetByCollectionAddressAndCollectionTokenId(gomock.Any(), agent.CollectionAddress, *agent.CollectionTokenId).
				Return(agent, nil).
				Times(1)

			basics.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), agent.ID).
				Return([]*models.AgentAddress{}, nil).
				Times(1)

			req := &requests.AgentByCollectionTokenIdRequest{
				AgentCollectionAddress: "0xAbCdEf0000000000000000000000000000000001",
				AgentCollectionTokenId: *agent.CollectionTokenId,
			}
			resp, err := basics.sut.Get(context.Background(), req)

			assert.Nil(t, err)
			assert.NotNil(t, resp)
			assert.Equal(t, agent.ID, resp.ID)
		})
	})

	t.Run("Given error happens while fetching agent from the database", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentTestingSuite) {
			suite.mockAgentRepository.EXPECT().
				GetByCollectionAddressAndCollectionTokenId(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, assert.AnError).
				Times(1)
		}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()
			basics := WhenGettingAgentBeforeEach(t)
			initSuite(basics)

			req := &requests.AgentByCollectionTokenIdRequest{
				AgentCollectionAddress: "0x1234567890abcdef1234567890abcdef12345678",
				AgentCollectionTokenId: 1,
			}
			resp, err := basics.sut.Get(context.Background(), req)

			assert.Nil(t, resp)
			assert.Equal(t, assert.AnError, err)
		})
	})

	t.Run("Given agent is not found", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentTestingSuite) {
			suite.mockAgentRepository.EXPECT().
				GetByCollectionAddressAndCollectionTokenId(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, nil).
				Times(1)
		}

		t.Run("Should return a not found error", func(t *testing.T) {
			t.Parallel()
			basics := WhenGettingAgentBeforeEach(t)
			initSuite(basics)

			req := &requests.AgentByCollectionTokenIdRequest{
				AgentCollectionAddress: "0x1234567890abcdef1234567890abcdef12345678",
				AgentCollectionTokenId: 1,
			}
			resp, err := basics.sut.Get(context.Background(), req)

			assert.Nil(t, resp)
			var notFoundErr *common_errors.NotFoundError
			assert.ErrorAs(t, err, &notFoundErr)
			assert.Equal(t, "agent_not_found", notFoundErr.Code)
		})
	})

	t.Run("Given agent is fetched successfully", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the agent response", func(t *testing.T) {
			t.Parallel()
			basics := WhenGettingAgentBeforeEach(t)

			agent := model_builders.NewAgentBuilder().Build()

			basics.mockAgentRepository.EXPECT().
				GetByCollectionAddressAndCollectionTokenId(gomock.Any(), agent.CollectionAddress, *agent.CollectionTokenId).
				Return(agent, nil).
				Times(1)

			basics.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), agent.ID).
				Return([]*models.AgentAddress{
					model_builders.NewAgentAddressBuilder().
						WithAgentId(agent.ID).
						WithAddress("0x2f0ddd93040c19863527b0553feceb696862ea7d").
						Build(),
				}, nil).
				Times(1)

			req := &requests.AgentByCollectionTokenIdRequest{
				AgentCollectionAddress: agent.CollectionAddress,
				AgentCollectionTokenId: *agent.CollectionTokenId,
			}
			resp, err := basics.sut.Get(context.Background(), req)

			assert.Nil(t, err)
			assert.NotNil(t, resp)
			assert.Equal(t, agent.ID, resp.ID)
			assert.Equal(t, agent.Name, resp.Name)
			assert.Equal(t, agent.Owner, resp.Owner)
			assert.Equal(t, agent.Attributes, resp.Attributes)
			assert.Equal(t, map[enums.AddressType]string{
				enums.AddressTypeEvm: "0x2f0ddd93040c19863527b0553feceb696862ea7d",
			}, resp.Addresses)
			assert.Equal(t, agent.CollectionAddress, resp.CollectionAddress)
			assert.Equal(t, agent.CollectionTokenId, resp.CollectionTokenId)
		})
	})
}
