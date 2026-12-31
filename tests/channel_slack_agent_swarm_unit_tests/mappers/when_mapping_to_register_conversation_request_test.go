package mappers_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_swarm/mappers"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingToRegisterConversationRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given a bridge, a description and participants", func(t *testing.T) {
		t.Parallel()

		bridgeId := uuid.New()
		description := lo.ToPtr("a thread")
		participantIds := []uuid.UUID{uuid.New(), uuid.New()}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			result := mappers.ConversationMapper{}.
				ToRegisterConversationRequest(bridgeId, description, participantIds)

			assert.Equal(t, &requests.RegisterConversationRequest{
				BridgeID:       bridgeId,
				Description:    description,
				ParticipantIDs: participantIds,
			}, result)
		})
	})
}
