package mappers_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_swarm/mappers"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingToRegisterAgentRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given an agent collection token", func(t *testing.T) {
		t.Parallel()

		collectionAddress := common_tests.RandomEthAddress().Hex()
		collectionTokenId := uint64(7)

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			result := mappers.ConversationMapper{}.ToRegisterAgentRequest(collectionAddress, collectionTokenId)

			assert.Equal(t, &requests.RegisterAgentRequest{
				CollectionAddress: collectionAddress,
				CollectionTokenId: collectionTokenId,
			}, result)
		})
	})
}
