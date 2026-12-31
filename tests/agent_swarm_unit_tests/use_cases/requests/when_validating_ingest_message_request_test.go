package requests_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingIngestMessageRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given an empty conversation ID", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.IngestMessageRequest{
				ConversationID: uuid.Nil,
				ParticipantID:  uuid.New(),
				Content:        "hello",
			}

			err := request.Validate()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "conversationId", validationError.Field)
			assert.Equal(t, "must not be empty", validationError.Message)
		})
	})

	t.Run("Given an empty participant ID", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.IngestMessageRequest{
				ConversationID: uuid.New(),
				ParticipantID:  uuid.Nil,
				Content:        "hello",
			}

			err := request.Validate()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "participantId", validationError.Field)
			assert.Equal(t, "must not be empty", validationError.Message)
		})
	})

	t.Run("Given an empty content", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.IngestMessageRequest{
				ConversationID: uuid.New(),
				ParticipantID:  uuid.New(),
				Content:        "",
			}

			err := request.Validate()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "content", validationError.Field)
			assert.Equal(t, "must not be empty", validationError.Message)
		})
	})

	t.Run("Given a blank content", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error", func(t *testing.T) {
			t.Parallel()

			request := &requests.IngestMessageRequest{
				ConversationID: uuid.New(),
				ParticipantID:  uuid.New(),
				Content:        "  \n ",
			}

			err := request.Validate()

			var validationError *cb_errors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "content", validationError.Field)
			assert.Equal(t, "must not be empty", validationError.Message)
		})
	})

	t.Run("Given a conversation ID, a participant ID and a content", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no error", func(t *testing.T) {
			t.Parallel()

			request := &requests.IngestMessageRequest{
				ConversationID: uuid.New(),
				ParticipantID:  uuid.New(),
				Content:        "hello",
			}

			err := request.Validate()

			assert.NoError(t, err)
		})
	})
}
