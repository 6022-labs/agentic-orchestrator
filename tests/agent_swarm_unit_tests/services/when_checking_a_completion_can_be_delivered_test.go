package services_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services"
	service_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/settings"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenCheckingACompletionCanBeDeliveredTestingSuite struct {
	sut *services.ConversationCompletionDeliverer
}

func WhenCheckingACompletionCanBeDeliveredBeforeEach(t *testing.T) *WhenCheckingACompletionCanBeDeliveredTestingSuite {
	mockController := gomock.NewController(t)

	mockSlackStrategy := interfaces_mocks.NewMockConversationCompletionDeliveryStrategyInterface(mockController)
	mockSlackStrategy.EXPECT().Kind().Return(enums.BridgeKindSlack).AnyTimes()

	sut, err := services.NewConversationCompletionDeliverer(services.ConversationCompletionDelivererParams{
		CompletionDeliverySettings: &settings.CompletionDeliverySettings{TimeoutSeconds: 1},
		Strategies: []service_interfaces.ConversationCompletionDeliveryStrategyInterface{
			mockSlackStrategy,
		},
	})
	assert.NoError(t, err)

	return &WhenCheckingACompletionCanBeDeliveredTestingSuite{sut: sut}
}

func TestWhenCheckingACompletionCanBeDelivered(t *testing.T) {
	t.Parallel()

	t.Run("Given no strategy handles the bridge kind", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return false", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingACompletionCanBeDeliveredBeforeEach(t)

			assert.False(t, suite.sut.CanDeliver(&models.Bridge{Kind: enums.BridgeKind("unknown")}))
		})
	})

	t.Run("Given a strategy handles the bridge kind", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return true", func(t *testing.T) {
			t.Parallel()

			suite := WhenCheckingACompletionCanBeDeliveredBeforeEach(t)

			assert.True(t, suite.sut.CanDeliver(&models.Bridge{Kind: enums.BridgeKindSlack}))
		})
	})
}
