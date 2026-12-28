package use_cases_test

import (
	"context"
	"errors"
	"testing"

	gw_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/tests/gateway_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingAgentUrlTestingSuite struct {
	sut *use_cases.GetAgentUrl

	mockAgentDirectory     *interfaces_mocks.MockAgentDirectoryInterface
	mockConversationBroker *interfaces_mocks.MockConversationBrokerInterface
}

func WhenGettingAgentUrlBeforeEach(t *testing.T) *WhenGettingAgentUrlTestingSuite {
	mockController := gomock.NewController(t)

	mockAgentDirectory := interfaces_mocks.NewMockAgentDirectoryInterface(mockController)
	mockConversationBroker := interfaces_mocks.NewMockConversationBrokerInterface(mockController)

	sut := use_cases.NewGetAgentUrl(mockAgentDirectory, mockConversationBroker)

	return &WhenGettingAgentUrlTestingSuite{
		sut: sut,

		mockAgentDirectory:     mockAgentDirectory,
		mockConversationBroker: mockConversationBroker,
	}
}

func generateValidGetAgentUrlRequest() *requests.AgentByCollectionTokenIdRequest {
	return &requests.AgentByCollectionTokenIdRequest{
		AgentCollectionAddress: "0x39DD75a025145770a8b8278Cc8BA705116443Ea7",
		AgentCollectionTokenId: 1,
	}
}

func TestWhenGettingAgentUrl(t *testing.T) {
	t.Parallel()

	t.Run("Given a collection address without the 0x prefix", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without calling the registry", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentUrlBeforeEach(t)
			request := generateValidGetAgentUrlRequest()
			request.AgentCollectionAddress = "39DD75a025145770a8b8278Cc8BA705116443Ea7"

			response, err := suite.sut.Get(context.Background(), request)

			assert.Nil(t, response)
			assert.IsType(t, &gw_errors.ValidationError{}, err)
		})
	})

	t.Run("Given a checksummed collection address", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentUrlTestingSuite) {
			suite.mockAgentDirectory.EXPECT().
				GetAgent(gomock.Any(), "0x39dd75a025145770a8b8278cc8ba705116443ea7", uint64(1)).
				Return(nil, nil).
				Times(1)
		}

		t.Run("Should look up the lowercased address", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentUrlBeforeEach(t)
			initSuite(suite)
			request := generateValidGetAgentUrlRequest()

			_, _ = suite.sut.Get(context.Background(), request)

			assert.Equal(t, "0x39dd75a025145770a8b8278cc8ba705116443ea7", request.AgentCollectionAddress)
		})
	})

	t.Run("Given the registry fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentUrlTestingSuite) {
			suite.mockAgentDirectory.EXPECT().
				GetAgent(gomock.Any(), "0x39dd75a025145770a8b8278cc8ba705116443ea7", uint64(1)).
				Return(nil, errors.New("boom")).
				Times(1)
		}

		t.Run("Should return an unavailable error carrying the cause", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentUrlBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Get(context.Background(), generateValidGetAgentUrlRequest())

			assert.Nil(t, response)
			var unavailableErr *gw_errors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Equal(t, "agent_registry_unavailable", unavailableErr.Code)
			assert.Equal(t, "agent registry is unavailable", unavailableErr.Message)
			assert.EqualError(t, unavailableErr.Cause, "boom")
		})
	})

	t.Run("Given the conversation broker fails", func(t *testing.T) {
		t.Parallel()

		brokerErr := errors.New("broker down")

		initSuite := func(suite *WhenGettingAgentUrlTestingSuite) {
			suite.mockAgentDirectory.EXPECT().
				GetAgent(gomock.Any(), "0x39dd75a025145770a8b8278cc8ba705116443ea7", uint64(1)).
				Return(&interfaces.DirectoryAgent{EnsDomain: "ada.experts.80002.6022.eth"}, nil).
				Times(1)
			suite.mockConversationBroker.EXPECT().
				GetAgentUrl(gomock.Any(), "ada.experts.80002.6022.eth").
				Return(nil, brokerErr).
				Times(1)
		}

		t.Run("Should return an unavailable error carrying the cause", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentUrlBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Get(context.Background(), generateValidGetAgentUrlRequest())

			assert.Nil(t, response)
			var unavailableErr *gw_errors.UnavailableError
			assert.ErrorAs(t, err, &unavailableErr)
			assert.Equal(t, "agent_url_unresolved", unavailableErr.Code)
			assert.Equal(t, "agent url could not be resolved", unavailableErr.Message)
			assert.Equal(t, brokerErr, unavailableErr.Cause)
		})
	})

	t.Run("Given the agent does not exist", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentUrlTestingSuite) {
			suite.mockAgentDirectory.EXPECT().
				GetAgent(gomock.Any(), "0x39dd75a025145770a8b8278cc8ba705116443ea7", uint64(1)).
				Return(nil, nil).
				Times(1)
		}

		t.Run("Should return a not found error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentUrlBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Get(context.Background(), generateValidGetAgentUrlRequest())

			assert.IsType(t, &gw_errors.NotFoundError{}, err)
		})
	})

	t.Run("Given the agent has no ens domain", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentUrlTestingSuite) {
			suite.mockAgentDirectory.EXPECT().
				GetAgent(gomock.Any(), "0x39dd75a025145770a8b8278cc8ba705116443ea7", uint64(1)).
				Return(&interfaces.DirectoryAgent{}, nil).
				Times(1)
		}

		t.Run("Should return a not found error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentUrlBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Get(context.Background(), generateValidGetAgentUrlRequest())

			assert.IsType(t, &gw_errors.NotFoundError{}, err)
		})
	})

	t.Run("Given the agent has an ens domain", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingAgentUrlTestingSuite) {
			suite.mockAgentDirectory.EXPECT().
				GetAgent(gomock.Any(), "0x39dd75a025145770a8b8278cc8ba705116443ea7", uint64(1)).
				Return(&interfaces.DirectoryAgent{EnsDomain: "ada.experts.80002.6022.eth"}, nil).
				Times(1)
			suite.mockConversationBroker.EXPECT().
				GetAgentUrl(gomock.Any(), "ada.experts.80002.6022.eth").
				Return(&interfaces.BrokerAgentUrl{Url: "https://ada.example"}, nil).
				Times(1)
		}

		t.Run("Should return the resolved url", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentUrlBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Get(context.Background(), generateValidGetAgentUrlRequest())

			assert.NoError(t, err)
			assert.Equal(t, "https://ada.example", response.Url)
		})
	})
}
