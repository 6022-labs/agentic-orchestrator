package mappers_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/responses"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_identity/mappers"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingAgentResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given a response without a role attribute", func(t *testing.T) {
		t.Parallel()

		response := &responses.AgentResponse{Attributes: map[string]string{}}

		t.Run("Should return an error", func(t *testing.T) {
			t.Parallel()

			result, err := mappers.AgentMapper{}.ToSlackAgent(response)

			assert.ErrorContains(t, err, "failed to set agent role")
			assert.Nil(t, result)
		})
	})

	t.Run("Given a response without an icon image", func(t *testing.T) {
		t.Parallel()

		response := &responses.AgentResponse{Attributes: map[string]string{"role": "clone"}}

		t.Run("Should leave the icon cid nil", func(t *testing.T) {
			t.Parallel()

			result, err := mappers.AgentMapper{}.ToSlackAgent(response)

			assert.NoError(t, err)
			assert.Nil(t, result.IconImageCid)
		})
	})

	t.Run("Given a response with a role attribute and an icon image", func(t *testing.T) {
		t.Parallel()

		response := &responses.AgentResponse{
			Owner:             lo.ToPtr("0xowner"),
			EnsDomain:         "ada.eth",
			Images:            map[string]string{"icon": "cid123"},
			Attributes:        map[string]string{"role": "expert"},
			CollectionAddress: "0xabc",
			CollectionTokenId: lo.ToPtr(uint64(7)),
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			result, err := mappers.AgentMapper{}.ToSlackAgent(response)

			assert.NoError(t, err)
			assert.Equal(t, enums.AgentRoleExpert, result.Role)
			assert.Equal(t, "0xowner", result.OwnerWallet)
			assert.Equal(t, "ada.eth", result.EnsDomain)
			assert.Equal(t, uint64(7), result.CollectionTokenId)
			assert.Equal(t, "0xabc", result.CollectionAddress)
			assert.Equal(t, "cid123", *result.IconImageCid)
		})
	})
}
