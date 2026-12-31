package mappers_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/settings"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_swarm/mappers"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingToRegisterBridgeRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given Slack settings with a bridge id", func(t *testing.T) {
		t.Parallel()

		bridgeId := uuid.New()

		t.Run("Should map a slack bridge with the configured id", func(t *testing.T) {
			t.Parallel()

			result := mappers.BridgeMapper{}.ToRegisterBridgeRequest(&settings.SlackSettings{BridgeID: bridgeId})

			assert.Equal(t, &requests.RegisterBridgeRequest{ID: &bridgeId, Kind: enums.BridgeKindSlack}, result)
		})
	})
}
