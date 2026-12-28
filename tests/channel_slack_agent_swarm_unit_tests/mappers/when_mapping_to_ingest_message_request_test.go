package mappers_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_swarm/mappers"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingToIngestMessageRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given a message of a participant", func(t *testing.T) {
		t.Parallel()

		conversationId := uuid.New()
		participantId := uuid.New()
		content := "hello"

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			result := mappers.ConversationMapper{}.ToIngestMessageRequest(conversationId, participantId, content)

			assert.Equal(t, &requests.IngestMessageRequest{
				ConversationID: conversationId,
				ParticipantID:  participantId,
				Content:        content,
			}, result)
		})
	})
}
