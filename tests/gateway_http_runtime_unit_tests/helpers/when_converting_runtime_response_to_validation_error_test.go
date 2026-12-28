package helpers_test

import (
	"testing"

	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/helpers"
	"github.com/stretchr/testify/assert"
)

func TestWhenConvertingRuntimeResponseToValidationError(t *testing.T) {
	t.Parallel()

	t.Run("Given the body is not JSON", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a request validation error carrying the raw body", func(t *testing.T) {
			t.Parallel()

			err := helpers.ToValidationError([]byte("bad gateway"))

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "request", validationError.Field)
			assert.Equal(t, "bad gateway", validationError.Message)
		})
	})

	t.Run("Given the body has no message", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a request validation error carrying the raw body", func(t *testing.T) {
			t.Parallel()

			err := helpers.ToValidationError([]byte(`{"field":"page"}`))

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "request", validationError.Field)
			assert.Equal(t, `{"field":"page"}`, validationError.Message)
		})
	})

	t.Run("Given a validation error body", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep its field and message", func(t *testing.T) {
			t.Parallel()

			err := helpers.ToValidationError([]byte(`{"field":"page","message":"must be positive"}`))

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "page", validationError.Field)
			assert.Equal(t, "must be positive", validationError.Message)
		})
	})

	t.Run("Given a bad request error body", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a request validation error carrying its message", func(t *testing.T) {
			t.Parallel()

			err := helpers.ToValidationError([]byte(`{"code":"bad_request","message":"malformed body"}`))

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "request", validationError.Field)
			assert.Equal(t, "malformed body", validationError.Message)
		})
	})

	t.Run("Given a body with a message and no field", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a request validation error carrying its message", func(t *testing.T) {
			t.Parallel()

			err := helpers.ToValidationError([]byte(`{"message":"nope"}`))

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "request", validationError.Field)
			assert.Equal(t, "nope", validationError.Message)
		})
	})
}
