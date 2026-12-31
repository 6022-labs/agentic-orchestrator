package mappings_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/mappings"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingExternalAgentUrlResponse(t *testing.T) {
	t.Parallel()

	t.Run("Given a fully populated response", func(t *testing.T) {
		t.Parallel()

		external := &mappings.ExternalAgentUrlResponse{
			Url: lo.ToPtr("https://ada.example"),
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			result := external.ToDomain()

			assert.Equal(t, "https://ada.example", result.Url)
		})
	})

	t.Run("Given a nil response", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil", func(t *testing.T) {
			t.Parallel()

			var external *mappings.ExternalAgentUrlResponse

			assert.Nil(t, external.ToDomain())
		})
	})

	t.Run("Given an empty response", func(t *testing.T) {
		t.Parallel()

		t.Run("Should map zero values", func(t *testing.T) {
			t.Parallel()

			result := (&mappings.ExternalAgentUrlResponse{}).ToDomain()

			assert.Empty(t, result.Url)
		})
	})
}
