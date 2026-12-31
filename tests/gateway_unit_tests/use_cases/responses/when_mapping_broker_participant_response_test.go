package responses_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/responses"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingBrokerParticipantResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given a nil source", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil", func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, responses.BrokerParticipantResponseFromBroker(nil))
		})
	})

	t.Run("Given a fully populated source", func(t *testing.T) {
		t.Parallel()

		source := &interfaces.BrokerParticipant{
			ID:                uuid.MustParse("11111111-1111-1111-1111-111111111111"),
			CollectionAddress: lo.ToPtr("0xcollection"),
			CollectionTokenId: lo.ToPtr(uint64(5)),
			EnsDomain:         lo.ToPtr("ada.6022.eth"),
			DisplayName:       lo.ToPtr("Ada"),
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &responses.BrokerParticipantResponse{
				ID:                uuid.MustParse("11111111-1111-1111-1111-111111111111"),
				CollectionAddress: lo.ToPtr("0xcollection"),
				CollectionTokenId: lo.ToPtr(uint64(5)),
				EnsDomain:         lo.ToPtr("ada.6022.eth"),
				DisplayName:       lo.ToPtr("Ada"),
			}, responses.BrokerParticipantResponseFromBroker(source))
		})
	})
}
