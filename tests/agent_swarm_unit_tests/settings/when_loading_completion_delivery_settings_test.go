package settings_test

import (
	"testing"

	broker_settings "github.com/6022-labs/agentic-orchestrator/src/agent_swarm/settings"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestWhenLoadingCompletionDeliverySettings(t *testing.T) {
	t.Parallel()

	t.Run("Given configured values", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{"completion_delivery.timeout_seconds": 5}, "."), nil)

		t.Run("Should load them", func(t *testing.T) {
			t.Parallel()

			settings := broker_settings.NewCompletionDeliverySettings(zap.NewNop(), k)

			assert.Equal(t, 5, settings.TimeoutSeconds)
		})
	})

	t.Run("Given non-positive values", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{"completion_delivery.timeout_seconds": 0}, "."), nil)

		t.Run("Should fall back to defaults", func(t *testing.T) {
			t.Parallel()

			settings := broker_settings.NewCompletionDeliverySettings(zap.NewNop(), k)

			assert.Equal(t, 30, settings.TimeoutSeconds)
		})
	})

	t.Run("Given no configuration", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")

		t.Run("Should fall back to defaults", func(t *testing.T) {
			t.Parallel()

			settings := broker_settings.NewCompletionDeliverySettings(zap.NewNop(), k)

			assert.Equal(t, 30, settings.TimeoutSeconds)
		})
	})
}
