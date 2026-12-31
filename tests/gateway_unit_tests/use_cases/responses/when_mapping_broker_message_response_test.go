package responses_test

import (
	"testing"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingBrokerMessageResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given a nil source", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil", func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, responses.BrokerMessageResponseFromBroker(nil))
		})
	})

	t.Run("Given a fully populated source", func(t *testing.T) {
		t.Parallel()

		source := &interfaces.BrokerMessage{
			ID:             uuid.MustParse("11111111-1111-1111-1111-111111111111"),
			ConversationId: uuid.MustParse("22222222-2222-2222-2222-222222222222"),
			ParticipantId:  uuid.MustParse("33333333-3333-3333-3333-333333333333"),
			Content:        "hi",
			CreatedAt:      time.Unix(10, 0),
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &responses.BrokerMessageResponse{
				ID:             uuid.MustParse("11111111-1111-1111-1111-111111111111"),
				ConversationId: uuid.MustParse("22222222-2222-2222-2222-222222222222"),
				ParticipantId:  uuid.MustParse("33333333-3333-3333-3333-333333333333"),
				Content:        "hi",
				CreatedAt:      time.Unix(10, 0),
			}, responses.BrokerMessageResponseFromBroker(source))
		})
	})
}
