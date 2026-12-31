package requests_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingRegisterBridgeRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given an unknown bridge kind", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.RegisterBridgeRequest{Kind: enums.BridgeKind("unknown")}

			err := request.Validate()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "kind", validationError.Field)
			assert.Equal(t, "must be a valid bridge kind", validationError.Message)
		})
	})

	t.Run("Given the zero UUID as ID", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			zero := uuid.Nil
			request := &requests.RegisterBridgeRequest{ID: &zero, Kind: enums.GetAllBridgeKinds()[0]}

			err := request.Validate()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "id", validationError.Field)
			assert.Equal(t, "must not be the zero UUID", validationError.Message)
		})
	})

	t.Run("Given a bridge kind and no ID", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no error", func(t *testing.T) {
			t.Parallel()

			request := &requests.RegisterBridgeRequest{Kind: enums.GetAllBridgeKinds()[0]}

			err := request.Validate()

			assert.NoError(t, err)
		})
	})

	t.Run("Given a bridge kind and an ID", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no error", func(t *testing.T) {
			t.Parallel()

			id := uuid.New()
			request := &requests.RegisterBridgeRequest{ID: &id, Kind: enums.GetAllBridgeKinds()[0]}

			err := request.Validate()

			assert.NoError(t, err)
		})
	})
}
