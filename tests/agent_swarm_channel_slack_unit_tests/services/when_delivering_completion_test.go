package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_channel_slack/services"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/tests/channel_slack_mocks/use_cases_mocks"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenDeliveringCompletionTestingSuite struct {
	sut *services.SlackCompletionDeliveryStrategy

	mockPostBrokerCompletionToSlack *use_cases_mocks.MockPostBrokerCompletionToSlackInterface

	conversation *models.Conversation
	agent        *models.Participant
}

func WhenDeliveringCompletionBeforeEach(t *testing.T) *WhenDeliveringCompletionTestingSuite {
	mockController := gomock.NewController(t)

	mockPostBrokerCompletionToSlack := use_cases_mocks.NewMockPostBrokerCompletionToSlackInterface(mockController)

	sut := services.NewSlackCompletionDeliveryStrategy(mockPostBrokerCompletionToSlack)

	return &WhenDeliveringCompletionTestingSuite{
		sut: sut,

		mockPostBrokerCompletionToSlack: mockPostBrokerCompletionToSlack,

		conversation: &models.Conversation{ID: uuid.New()},
		agent: &models.Participant{
			ID:                uuid.New(),
			CollectionAddress: lo.ToPtr("0xabc"),
			CollectionTokenId: lo.ToPtr(uint64(7)),
		},
	}
}

func TestWhenDeliveringCompletion(t *testing.T) {
	t.Parallel()

	t.Run("Given the participant has no on-chain identity", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an error without posting", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeliveringCompletionBeforeEach(t)
			suite.agent.CollectionAddress = nil

			err := suite.sut.Deliver(context.Background(), suite.conversation, suite.agent, "hello")

			assert.ErrorContains(t, err, "is not an agent (missing on-chain identity)")
		})
	})

	t.Run("Given the use case fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeliveringCompletionTestingSuite) {
			suite.mockPostBrokerCompletionToSlack.EXPECT().
				Post(gomock.Any(), gomock.Any()).
				Return(errors.New("boom")).
				Times(1)
		}

		t.Run("Should return the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeliveringCompletionBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Deliver(context.Background(), suite.conversation, suite.agent, "hello")

			assert.EqualError(t, err, "boom")
		})
	})

	t.Run("Given the use case succeeds", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDeliveringCompletionTestingSuite) {
			suite.mockPostBrokerCompletionToSlack.EXPECT().
				Post(gomock.Any(), &requests.PostBrokerCompletionToSlackRequest{
					ConversationId:    suite.conversation.ID,
					CollectionAddress: "0xabc",
					CollectionTokenId: 7,
					Content:           "hello",
				}).
				Return(nil).
				Times(1)
		}

		t.Run("Should post the completion for the agent's collection token", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeliveringCompletionBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Deliver(context.Background(), suite.conversation, suite.agent, "hello")

			assert.NoError(t, err)
		})
	})

	t.Run("Given the strategy is asked for its kind", func(t *testing.T) {
		t.Parallel()

		t.Run("Should be the slack bridge kind", func(t *testing.T) {
			t.Parallel()

			suite := WhenDeliveringCompletionBeforeEach(t)

			assert.Equal(t, enums.BridgeKindSlack, suite.sut.Kind())
		})
	})
}
