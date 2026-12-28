package helpers_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/helpers"
	"github.com/stretchr/testify/assert"
)

func TestWhenBuildingUnexpectedStatusError(t *testing.T) {
	t.Parallel()

	t.Run("Given a status code and a response body", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report both in the error message", func(t *testing.T) {
			t.Parallel()

			err := helpers.UnexpectedStatusError(418, []byte("short and stout"))

			assert.EqualError(t, err, "unexpected status code: 418, response: short and stout")
		})
	})
}
