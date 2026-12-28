package mappers_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_agent_identity/mappers"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingToGetAgentByEnsDomainRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given an ENS domain", func(t *testing.T) {
		t.Parallel()

		ensDomain := "ada.eth"

		t.Run("Should map the ENS domain", func(t *testing.T) {
			t.Parallel()

			result := mappers.AgentMapper{}.ToGetAgentByEnsDomainRequest(ensDomain)

			assert.Equal(t, &requests.GetAgentByEnsDomainRequest{EnsDomain: ensDomain}, result)
		})
	})
}
