package mappers_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_swarm/mappers"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingToConversationIdRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given a conversation id", func(t *testing.T) {
		t.Parallel()

		conversationId := uuid.New()

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			result := mappers.ConversationMapper{}.ToConversationIdRequest(conversationId)

			assert.Equal(t, &requests.ConversationIdRequest{
				ConversationID: conversationId,
			}, result)
		})
	})
}
