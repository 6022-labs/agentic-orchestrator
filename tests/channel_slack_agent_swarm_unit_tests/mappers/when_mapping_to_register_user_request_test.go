package mappers_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_swarm/mappers"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingToRegisterUserRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given a display name", func(t *testing.T) {
		t.Parallel()

		displayName := "Ada"

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			result := mappers.ConversationMapper{}.ToRegisterUserRequest(displayName)

			assert.Equal(t, &requests.RegisterUserRequest{
				DisplayName: displayName,
			}, result)
		})
	})
}
