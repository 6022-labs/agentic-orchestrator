package requests_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingRegisterUserRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given an empty display name", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.RegisterUserRequest{DisplayName: ""}

			err := request.Validate()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "displayName", validationError.Field)
			assert.Equal(t, "must not be empty", validationError.Message)
		})
	})

	t.Run("Given a blank display name", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.RegisterUserRequest{DisplayName: "   "}

			err := request.Validate()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "displayName", validationError.Field)
			assert.Equal(t, "must not be empty", validationError.Message)
		})
	})

	t.Run("Given a display name", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no error", func(t *testing.T) {
			t.Parallel()

			request := &requests.RegisterUserRequest{DisplayName: "Alice"}

			err := request.Validate()

			assert.NoError(t, err)
		})
	})
}
