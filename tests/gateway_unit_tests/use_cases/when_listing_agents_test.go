package use_cases_test

import (
	"context"
	"testing"

	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	"github.com/6022-labs/agentic-orchestrator/tests/gateway_mocks/services_mocks/interfaces_mocks"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenListingAgentsTestingSuite struct {
	sut *use_cases.ListAgents

	agentDirectoryMock *interfaces_mocks.MockAgentDirectoryInterface
}

func WhenListingAgentsBeforeEach(t *testing.T) *WhenListingAgentsTestingSuite {
	mockController := gomock.NewController(t)

	agentDirectoryMock := interfaces_mocks.NewMockAgentDirectoryInterface(mockController)

	sut := use_cases.NewListAgents(agentDirectoryMock)

	return &WhenListingAgentsTestingSuite{
		sut: sut,

		agentDirectoryMock: agentDirectoryMock,
	}
}

func TestWhenListingAgents(t *testing.T) {
	t.Parallel()

	t.Run("Given error happens while fetching agents from the registry", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingAgentsTestingSuite) *requests.ListAgentsRequest {
			suite.agentDirectoryMock.
				EXPECT().
				ListAgents(gomock.Any(), gomock.Any()).
				Return(nil, assert.AnError)

			return &requests.ListAgentsRequest{}
		}

		t.Run("Should return an agent_registry_unavailable error", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAgentsBeforeEach(t)
			req := initSuite(suite)

			_, err := suite.sut.List(context.Background(), req)

			var unavailableErr *cb_errors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Equal(t, "agent_registry_unavailable", unavailableErr.Code)
			assert.Equal(t, assert.AnError, unavailableErr.Cause)
		})
	})

	t.Run("Given agents are fetched successfully", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingAgentsTestingSuite) []*interfaces.DirectoryAgent {
			// Collection addresses in descending order, which any re-sort by address would flip.
			agents := []*interfaces.DirectoryAgent{
				model_builders.NewDirectoryAgentBuilder().WithCollectionAddress("0xbbbb").Build(),
				model_builders.NewDirectoryAgentBuilder().WithCollectionAddress("0xaaaa").Build(),
			}

			suite.agentDirectoryMock.
				EXPECT().
				ListAgents(gomock.Any(), gomock.Any()).
				Return(&interfaces.DirectoryAgentPage{
					Page:            1,
					ElementsPerPage: 10,
					TotalElements:   uint(len(agents)),
					Agents:          agents,
				}, nil)

			return agents
		}

		t.Run("Should return the paginated agents", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAgentsBeforeEach(t)
			agents := initSuite(suite)

			resp, err := suite.sut.List(context.Background(), &requests.ListAgentsRequest{})

			assert.Nil(t, err)
			assert.Len(t, resp.Agents, len(agents))
			assert.Equal(t, uint(len(agents)), resp.TotalElements)
		})

		// The registry already sorted the page as asked; reordering it would undo sortBy.
		t.Run("Should keep the registry's order", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAgentsBeforeEach(t)
			agents := initSuite(suite)

			resp, err := suite.sut.List(context.Background(), &requests.ListAgentsRequest{})

			assert.Nil(t, err)
			assert.Equal(t, agents[0].ID, resp.Agents[0].ID)
			assert.Equal(t, agents[1].ID, resp.Agents[1].ID)
		})
	})

	t.Run("Given a minted filter is provided", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingAgentsTestingSuite) {
			suite.agentDirectoryMock.
				EXPECT().
				ListAgents(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, request *interfaces.ListRegistryAgentsRequest) (*interfaces.DirectoryAgentPage, error) {
					assert.Equal(t, lo.ToPtr(true), request.IsMinted)
					return &interfaces.DirectoryAgentPage{}, nil
				})
		}

		t.Run("Should forward it to the registry", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAgentsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.List(context.Background(), &requests.ListAgentsRequest{IsMinted: lo.ToPtr(true)})

			assert.Nil(t, err)
		})
	})

	t.Run("Given sort parameters are provided", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingAgentsTestingSuite) {
			suite.agentDirectoryMock.
				EXPECT().
				ListAgents(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, request *interfaces.ListRegistryAgentsRequest) (*interfaces.DirectoryAgentPage, error) {
					assert.Equal(t, lo.ToPtr("collectionAddress"), request.SortBy)
					assert.Equal(t, lo.ToPtr("desc"), request.SortDirection)
					return &interfaces.DirectoryAgentPage{}, nil
				})
		}

		t.Run("Should forward them to the registry", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingAgentsBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.List(context.Background(), &requests.ListAgentsRequest{
				PaginateRequest: requests.PaginateRequest{
					SortDirection: lo.ToPtr(requests.SortDirectionDesc),
				},
				SortBy: lo.ToPtr(requests.ListAgentSortByCollectionAddress),
			})

			assert.Nil(t, err)
		})
	})
}
