package mappers_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/responses"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_agent_identity/mappers"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingAgentResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given a nil response", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil", func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, mappers.AgentMapper{}.ToRegistryAgent(nil))
		})
	})

	t.Run("Given an empty response", func(t *testing.T) {
		t.Parallel()

		t.Run("Should map zero values", func(t *testing.T) {
			t.Parallel()

			result := mappers.AgentMapper{}.ToRegistryAgent(&responses.AgentResponse{})

			assert.Equal(t, uuid.Nil, result.ID)
			assert.Empty(t, result.Name)
			assert.Nil(t, result.Owner)
			assert.Empty(t, result.Addresses)
			assert.Nil(t, result.CollectionTokenId)
		})
	})

	t.Run("Given a fully populated response", func(t *testing.T) {
		t.Parallel()

		agentId := uuid.New()
		response := &responses.AgentResponse{
			ID:                agentId,
			Name:              "Ada",
			Owner:             lo.ToPtr("0xowner"),
			EnsDomain:         "ada.eth",
			Addresses:         map[enums.AddressType]string{enums.AddressTypeEvm: "0x1"},
			Attributes:        map[string]string{"role": "clone"},
			CollectionAddress: "0xabc",
			CollectionTokenId: lo.ToPtr(uint64(7)),
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			result := mappers.AgentMapper{}.ToRegistryAgent(response)

			assert.Equal(t, agentId, result.ID)
			assert.Equal(t, "Ada", result.Name)
			assert.Equal(t, "0xowner", *result.Owner)
			assert.Equal(t, "ada.eth", result.EnsDomain)
			assert.Equal(t, map[string]string{"evm": "0x1"}, result.Addresses)
			assert.Equal(t, map[string]string{"role": "clone"}, result.Attributes)
			assert.Equal(t, "0xabc", result.CollectionAddress)
			assert.Equal(t, uint64(7), *result.CollectionTokenId)
		})
	})
}
