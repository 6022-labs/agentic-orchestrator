package services_test

import (
	"context"

	"testing"

	http_node_models "github.com/6022-labs/agentic-orchestrator/src/agent_swarm_http_remote_agent/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_http_remote_agent/services"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_http_remote_agent_mocks/clients_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenGettingRemoteAgentCardTestingSuite struct {
	sut *services.RemoteAgentCardRequester

	mockRemoteAgentClient *clients_mocks.MockRemoteAgentClientInterface
}

func WhenGettingRemoteAgentCardBeforeEach(t *testing.T) *WhenGettingRemoteAgentCardTestingSuite {
	mockController := gomock.NewController(t)

	mockRemoteAgentClient := clients_mocks.NewMockRemoteAgentClientInterface(mockController)

	return &WhenGettingRemoteAgentCardTestingSuite{
		sut: services.NewRemoteAgentCardRequester(mockRemoteAgentClient),

		mockRemoteAgentClient: mockRemoteAgentClient,
	}
}

func TestWhenGettingRemoteAgentCard(t *testing.T) {
	t.Parallel()

	t.Run("Given fetching the card fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingRemoteAgentCardTestingSuite) {
			suite.mockRemoteAgentClient.EXPECT().
				GetWellKnownCard(gomock.Any(), "https://agent.example.com").
				Return(nil, nil, assert.AnError).
				Times(1)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingRemoteAgentCardBeforeEach(t)
			initSuite(suite)

			card, raw, err := suite.sut.GetCard(context.Background(), "https://agent.example.com")

			assert.ErrorIs(t, err, assert.AnError)
			assert.Nil(t, card)
			assert.Nil(t, raw)
		})
	})

	t.Run("Given the served card is not a JSON object", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingRemoteAgentCardTestingSuite) {
			suite.mockRemoteAgentClient.EXPECT().
				GetWellKnownCard(gomock.Any(), "https://agent.example.com").
				Return(&http_node_models.ExternalWellKnownAgent6022{}, []byte(`[]`), nil).
				Times(1)
		}

		t.Run("Should return a mapping error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingRemoteAgentCardBeforeEach(t)
			initSuite(suite)

			card, raw, err := suite.sut.GetCard(context.Background(), "https://agent.example.com")

			assert.ErrorContains(t, err, "6022 card is not a JSON object")
			assert.Nil(t, card)
			assert.Nil(t, raw)
		})
	})

	t.Run("Given the card is served", func(t *testing.T) {
		t.Parallel()

		served := []byte(`{"protocol":"6022","name":"hermes"}`)

		initSuite := func(suite *WhenGettingRemoteAgentCardTestingSuite) {
			suite.mockRemoteAgentClient.EXPECT().
				GetWellKnownCard(gomock.Any(), "https://agent.example.com").
				Return(&http_node_models.ExternalWellKnownAgent6022{Protocol: "6022", Name: "hermes"}, served, nil).
				Times(1)
		}

		t.Run("Should return the mapped card with the served bytes", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingRemoteAgentCardBeforeEach(t)
			initSuite(suite)

			card, raw, err := suite.sut.GetCard(context.Background(), "https://agent.example.com")

			assert.NoError(t, err)
			assert.Equal(t, "hermes", card.Name)
			assert.Equal(t, served, raw)
		})
	})
}
