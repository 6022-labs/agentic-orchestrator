package services_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services"
	service_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/settings"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_swarm_mocks/services_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenDeliveringConversationCompletionTestingSuite struct {
	sut *services.ConversationCompletionDeliverer

	mockSlackStrategy *interfaces_mocks.MockConversationCompletionDeliveryStrategyInterface

	bridge       *models.Bridge
	conversation *models.Conversation
	agent        *models.Participant
}

func WhenDeliveringConversationCompletionBeforeEach(t *testing.T) *WhenDeliveringConversationCompletionTestingSuite {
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

	return &WhenDeliveringConversationCompletionTestingSuite{
		sut: sut,

		mockSlackStrategy: mockSlackStrategy,

		bridge:       &models.Bridge{ID: uuid.New(), Kind: enums.BridgeKindSlack},
		conversation: &models.Conversation{ID: uuid.New()},
		agent:        &models.Participant{ID: uuid.New()},
	}
}

func TestWhenDeliveringConversationCompletion(t *testing.T) {
	t.Parallel()

	t.Run("Given two strategies handle the same bridge kind", func(t *testing.T) {
		t.Parallel()

		t.Run("Should fail to build the deliverer", func(t *testing.T) {
			t.Parallel()

			mockController := gomock.NewController(t)
			firstStrategy := interfaces_mocks.NewMockConversationCompletionDeliveryStrategyInterface(mockController)
			secondStrategy := interfaces_mocks.NewMockConversationCompletionDeliveryStrategyInterface(mockController)
			firstStrategy.EXPECT().Kind().Return(enums.BridgeKindSlack).AnyTimes()
			secondStrategy.EXPECT().Kind().Return(enums.BridgeKindSlack).AnyTimes()

			sut, err := services.NewConversationCompletionDeliverer(services.ConversationCompletionDelivererParams{
				CompletionDeliverySettings: &settings.CompletionDeliverySettings{TimeoutSeconds: 1},
				Strategies: []service_interfaces.ConversationCompletionDeliveryStrategyInterface{
					firstStrategy,
					secondStrategy,
				},
			})

			assert.Nil(t, sut)
			assert.ErrorContains(t, err, "duplicate completion delivery strategy for bridge kind slack")
		})
	})

	t.Run("Given no strategy handles the bridge kind", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeliveringConversationCompletionBeforeEach(t)
			suite.bridge.Kind = enums.BridgeKind("unknown")

			err := suite.sut.Deliver(context.Background(), suite.bridge, suite.conversation, suite.agent, "hello")

			assert.ErrorContains(t, err, "no completion delivery strategy for bridge kind unknown")
		})
	})

	t.Run("Given the strategy of the bridge kind fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeliveringConversationCompletionTestingSuite) {
			suite.mockSlackStrategy.EXPECT().
				Deliver(gomock.Any(), suite.conversation, suite.agent, "hello").
				Return(errors.New("boom")).
				Times(1)
		}

		t.Run("Should return the strategy error", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeliveringConversationCompletionBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Deliver(context.Background(), suite.bridge, suite.conversation, suite.agent, "hello")

			assert.EqualError(t, err, "boom")
		})
	})

	t.Run("Given the strategy of the bridge kind never answers", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeliveringConversationCompletionTestingSuite) {
			suite.mockSlackStrategy.EXPECT().
				Deliver(gomock.Any(), suite.conversation, suite.agent, "hello").
				DoAndReturn(func(ctx context.Context, _ *models.Conversation, _ *models.Participant, _ string) error {
					<-ctx.Done()
					return ctx.Err()
				}).
				Times(1)
		}

		t.Run("Should give up after the timeout", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenDeliveringConversationCompletionBeforeEach(t)
				initSuite(suite)
				start := time.Now()

				err := suite.sut.Deliver(context.Background(), suite.bridge, suite.conversation, suite.agent, "hello")

				assert.ErrorIs(t, err, context.DeadlineExceeded)
				assert.Equal(t, time.Second, time.Since(start))
			})
		})
	})

	t.Run("Given the strategy of the bridge kind succeeds", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeliveringConversationCompletionTestingSuite) {
			suite.mockSlackStrategy.EXPECT().
				Deliver(gomock.Any(), suite.conversation, suite.agent, "hello").
				Return(nil).
				Times(1)
		}

		t.Run("Should deliver the completion through it", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeliveringConversationCompletionBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Deliver(context.Background(), suite.bridge, suite.conversation, suite.agent, "hello")

			assert.NoError(t, err)
		})
	})
}
