package mappers_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_channel_slack/mappers"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingToPostBrokerCompletionToSlackRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given the participant has no collection address", func(t *testing.T) {
		t.Parallel()

		conversation := &models.Conversation{ID: uuid.New()}
		agent := &models.Participant{ID: uuid.New(), CollectionTokenId: lo.ToPtr(uint64(7))}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			result, err := mappers.CompletionMapper{}.
				ToPostBrokerCompletionToSlackRequest(conversation, agent, "hello")

			assert.ErrorContains(t, err, "is not an agent (missing on-chain identity)")
			assert.Nil(t, result)
		})
	})

	t.Run("Given the participant has no collection token id", func(t *testing.T) {
		t.Parallel()

		conversation := &models.Conversation{ID: uuid.New()}
		agent := &models.Participant{ID: uuid.New(), CollectionAddress: lo.ToPtr(common_tests.RandomEthAddress().Hex())}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			result, err := mappers.CompletionMapper{}.
				ToPostBrokerCompletionToSlackRequest(conversation, agent, "hello")

			assert.ErrorContains(t, err, "is not an agent (missing on-chain identity)")
			assert.Nil(t, result)
		})
	})

	t.Run("Given the participant is an agent", func(t *testing.T) {
		t.Parallel()

		conversation := &models.Conversation{ID: uuid.New()}
		collectionAddress := common_tests.RandomEthAddress().Hex()
		agent := &models.Participant{
			ID:                uuid.New(),
			CollectionAddress: &collectionAddress,
			CollectionTokenId: lo.ToPtr(uint64(7)),
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			result, err := mappers.CompletionMapper{}.
				ToPostBrokerCompletionToSlackRequest(conversation, agent, "hello")

			assert.NoError(t, err)
			assert.Equal(t, &requests.PostBrokerCompletionToSlackRequest{
				ConversationId:    conversation.ID,
				CollectionAddress: collectionAddress,
				CollectionTokenId: 7,
				Content:           "hello",
			}, result)
		})
	})
}
