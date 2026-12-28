package responses_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingAgentPromptTemplateResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given a nil source", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil", func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, responses.AgentPromptTemplateResponseFromBroker(nil))
		})
	})

	t.Run("Given a fully populated source", func(t *testing.T) {
		t.Parallel()

		source := &interfaces.BrokerPromptTemplate{
			CollectionAddress: "0xcollection",
			CollectionTokenId: 5,
			Key:               "clone-system",
			Content:           "tpl",
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &responses.AgentPromptTemplateResponse{
				CollectionAddress: "0xcollection",
				CollectionTokenId: 5,
				Key:               "clone-system",
				Content:           "tpl",
			}, responses.AgentPromptTemplateResponseFromBroker(source))
		})
	})
}
