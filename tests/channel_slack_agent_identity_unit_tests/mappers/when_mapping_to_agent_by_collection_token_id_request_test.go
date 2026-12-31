package mappers_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_identity/mappers"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingToAgentByCollectionTokenIdRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given an agent collection token", func(t *testing.T) {
		t.Parallel()

		collectionAddress := common_tests.RandomEthAddress().Hex()

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			result := mappers.AgentMapper{}.ToAgentByCollectionTokenIdRequest(collectionAddress, 7)

			assert.Equal(t, &requests.AgentByCollectionTokenIdRequest{
				AgentCollectionAddress: collectionAddress,
				AgentCollectionTokenId: 7,
			}, result)
		})
	})
}
