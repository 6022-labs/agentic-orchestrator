package requests_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingRegisterConversationRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given an empty bridge ID", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.RegisterConversationRequest{BridgeID: uuid.Nil}

			err := request.Validate()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "bridgeId", validationError.Field)
			assert.Equal(t, "must not be empty", validationError.Message)
		})
	})

	t.Run("Given an empty participant ID entry", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error naming its index", func(t *testing.T) {
			t.Parallel()

			request := &requests.RegisterConversationRequest{
				BridgeID:       uuid.New(),
				ParticipantIDs: []uuid.UUID{uuid.New(), uuid.Nil},
			}

			err := request.Validate()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "participantIds", validationError.Field)
			assert.Equal(t, "entry at index 1 must not be empty", validationError.Message)
		})
	})

	t.Run("Given a bridge ID and no participants", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no error", func(t *testing.T) {
			t.Parallel()

			request := &requests.RegisterConversationRequest{BridgeID: uuid.New()}

			err := request.Validate()

			assert.NoError(t, err)
		})
	})

	t.Run("Given a bridge ID and participant IDs", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no error", func(t *testing.T) {
			t.Parallel()

			request := &requests.RegisterConversationRequest{
				BridgeID:       uuid.New(),
				ParticipantIDs: []uuid.UUID{uuid.New(), uuid.New()},
			}

			err := request.Validate()

			assert.NoError(t, err)
		})
	})
}
