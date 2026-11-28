package use_cases_test

import (
	"context"

	"fmt"
	"testing"

	cb_errors "github.com/6022-labs/agentic-orchestrator/gateway/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/gateway/src/gateway/use_cases"
	"github.com/6022-labs/agentic-orchestrator/gateway/src/gateway/use_cases/responses"
	"github.com/6022-labs/agentic-orchestrator/gateway/tests/gateway_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenListingAgentCollectionsTestingSuite struct {
	agentRegistryRequesterMock *interfaces_mocks.MockAgentRegistryRequesterInterface

	sut *use_cases.ListAgentCollections
}

func WhenListingAgentCollectionsBeforeEach(t *testing.T) *WhenListingAgentCollectionsTestingSuite {
	// Create mocks
	mockController := gomock.NewController(t, gomock.WithOverridableExpectations())

	agentRegistryRequesterMock := interfaces_mocks.NewMockAgentRegistryRequesterInterface(mockController)

	sut := use_cases.NewListAgentCollections(
		agentRegistryRequesterMock,
	)

	return &WhenListingAgentCollectionsTestingSuite{
		sut: sut,

		agentRegistryRequesterMock: agentRegistryRequesterMock,
	}
}

func TestWhenListingAgentCollections(t *testing.T) {
	t.Parallel()

	t.Run("Given error happens while fetching collections from the registry", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingAgentCollectionsTestingSuite) {
			suite.agentRegistryRequesterMock.EXPECT().ListAgentCollections(gomock.Any()).Return(nil, assert.AnError)
		}

		t.Run("Should return an agent_registry_unavailable error", func(t *testing.T) {
			t.Parallel()

			basics := WhenListingAgentCollectionsBeforeEach(t)
			initSuite(basics)

			_, err := basics.sut.List(context.Background())

			var unavailableErr *cb_errors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Equal(t, "agent_registry_unavailable", unavailableErr.Code)
			assert.Equal(t, assert.AnError, unavailableErr.Cause)
		})
	})

	t.Run("Given collections are fetched successfully", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingAgentCollectionsTestingSuite) []*responses.AgentCollectionResponse {
			collections := []*responses.AgentCollectionResponse{}

			for i := 0; i < 2; i++ {
				collection := &responses.AgentCollectionResponse{
					Address: fmt.Sprintf("0x%040x", i+1),
					Name:    fmt.Sprintf("Collection%d", i+1),
					Symbol:  fmt.Sprintf("COL%d", i+1),
				}
				collections = append(collections, collection)
			}

			suite.agentRegistryRequesterMock.EXPECT().ListAgentCollections(gomock.Any()).Return(collections, nil)

			return collections
		}

		t.Run("Should return existing collections", func(t *testing.T) {
			t.Parallel()

			basics := WhenListingAgentCollectionsBeforeEach(t)
			existingCollections := initSuite(basics)

			fetchedCollections, err := basics.sut.List(context.Background())

			assert.Nil(t, err)
			assert.Len(t, fetchedCollections, len(existingCollections))

			for i, existingCollection := range existingCollections {
				fetchedCollection := fetchedCollections[i]
				assert.Equal(t, existingCollection.Name, fetchedCollection.Name)
				assert.Equal(t, existingCollection.Symbol, fetchedCollection.Symbol)
				assert.Equal(t, existingCollection.Address, fetchedCollection.Address)
			}
		})
	})
}
