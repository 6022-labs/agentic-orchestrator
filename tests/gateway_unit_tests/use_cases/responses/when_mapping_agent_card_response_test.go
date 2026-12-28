package responses_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingAgentCardResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given a nil source", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil", func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, responses.AgentCardResponseFromBroker(nil))
		})
	})

	t.Run("Given a fully populated source", func(t *testing.T) {
		t.Parallel()

		source := &interfaces.BrokerAgentCard{
			Protocol:        "6022",
			ProtocolVersion: "1",
			Name:            "Ada",
			EnsDomain:       "ada.6022.eth",
			Endpoints:       interfaces.BrokerAgentCardEndpoints{Responses: "https://r", ChatCompletions: "https://c"},
			PaymentMethods:  []string{"x402"},
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &responses.AgentCardResponse{
				Protocol:        "6022",
				ProtocolVersion: "1",
				Name:            "Ada",
				EnsDomain:       "ada.6022.eth",
				Endpoints: responses.AgentCardEndpointsResponse{
					Responses:       "https://r",
					ChatCompletions: "https://c",
				},
				PaymentMethods: []string{"x402"},
			}, responses.AgentCardResponseFromBroker(source))
		})
	})
}
