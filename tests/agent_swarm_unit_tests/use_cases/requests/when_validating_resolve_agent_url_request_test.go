package requests_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingResolveAgentUrlRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given an empty ENS domain", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.ResolveAgentUrlRequest{EnsDomain: ""}

			err := request.Validate()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "ensDomain", validationError.Field)
			assert.Equal(t, "must not be empty", validationError.Message)
		})
	})

	t.Run("Given a blank ENS domain", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.ResolveAgentUrlRequest{EnsDomain: "   "}

			err := request.Validate()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "ensDomain", validationError.Field)
			assert.Equal(t, "must not be empty", validationError.Message)
		})
	})

	t.Run("Given an ENS domain", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no error", func(t *testing.T) {
			t.Parallel()

			request := &requests.ResolveAgentUrlRequest{EnsDomain: "hermes.agents6022.eth"}

			err := request.Validate()

			assert.NoError(t, err)
		})
	})
}
