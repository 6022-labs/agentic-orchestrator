package responses_test

import (
	"testing"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingBrokerConversationResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given a nil source", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil", func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, responses.BrokerConversationResponseFromBroker(nil))
		})
	})

	t.Run("Given a fully populated source", func(t *testing.T) {
		t.Parallel()

		source := &interfaces.BrokerConversation{
			ID:          uuid.MustParse("11111111-1111-1111-1111-111111111111"),
			BridgeId:    uuid.MustParse("22222222-2222-2222-2222-222222222222"),
			Description: lo.ToPtr("thread"),
			Status:      "active",
			ConcludedAt: lo.ToPtr(time.Unix(30, 0)),
			CreatedAt:   time.Unix(10, 0),
			UpdatedAt:   time.Unix(20, 0),
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &responses.BrokerConversationResponse{
				ID:          uuid.MustParse("11111111-1111-1111-1111-111111111111"),
				BridgeId:    uuid.MustParse("22222222-2222-2222-2222-222222222222"),
				Description: lo.ToPtr("thread"),
				Status:      "active",
				ConcludedAt: lo.ToPtr(time.Unix(30, 0)),
				CreatedAt:   time.Unix(10, 0),
				UpdatedAt:   time.Unix(20, 0),
			}, responses.BrokerConversationResponseFromBroker(source))
		})
	})
}
