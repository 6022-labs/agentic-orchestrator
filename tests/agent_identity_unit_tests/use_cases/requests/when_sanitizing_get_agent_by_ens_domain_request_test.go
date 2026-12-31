package requests_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/requests"
	"github.com/stretchr/testify/assert"
)

func TestWhenSanitizingGetAgentByEnsDomainRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given a mixed-case domain with surrounding spaces", func(t *testing.T) {
		t.Parallel()

		t.Run("Should trim and lowercase it", func(t *testing.T) {
			t.Parallel()

			request := &requests.GetAgentByEnsDomainRequest{EnsDomain: " Alice.6022.ETH "}

			request.Sanitize()

			assert.Equal(t, "alice.6022.eth", request.EnsDomain)
		})
	})
}
