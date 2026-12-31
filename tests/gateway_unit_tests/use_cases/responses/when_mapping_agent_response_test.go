package responses_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingAgentResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given a nil source", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil", func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, responses.AgentResponseFromDirectory(nil))
		})
	})

	t.Run("Given a fully populated source", func(t *testing.T) {
		t.Parallel()

		source := &interfaces.DirectoryAgent{
			ID:                uuid.MustParse("11111111-1111-1111-1111-111111111111"),
			Name:              "Ada",
			Owner:             lo.ToPtr("0xowner"),
			Creator:           "0xcreator",
			Images:            map[string]string{"default": "Qm1"},
			CloneOf:           lo.ToPtr(uint64(3)),
			Attributes:        map[string]string{"role": "clone"},
			EnsDomain:         "ada.6022.eth",
			Addresses:         map[string]string{"evm": "0xevm"},
			ProposalId:        lo.ToPtr(uint64(4)),
			CollectionTokenId: lo.ToPtr(uint64(5)),
			CollectionAddress: "0xcollection",
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &responses.AgentResponse{
				ID:                uuid.MustParse("11111111-1111-1111-1111-111111111111"),
				Name:              "Ada",
				Owner:             lo.ToPtr("0xowner"),
				Creator:           "0xcreator",
				Images:            map[string]string{"default": "Qm1"},
				CloneOf:           lo.ToPtr(uint64(3)),
				Attributes:        map[string]string{"role": "clone"},
				EnsDomain:         "ada.6022.eth",
				Addresses:         map[string]string{"evm": "0xevm"},
				ProposalId:        lo.ToPtr(uint64(4)),
				CollectionTokenId: lo.ToPtr(uint64(5)),
				CollectionAddress: "0xcollection",
			}, responses.AgentResponseFromDirectory(source))
		})
	})
}
