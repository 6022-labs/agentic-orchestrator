package settings_test

import (
	"testing"
	"time"

	runtime_common_settings "github.com/6022-labs/agentic-orchestrator/src/runtime_common/settings"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestWhenLoadingLeaseSettings(t *testing.T) {
	t.Parallel()

	t.Run("Given configured values", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"lease.duration":    "10s",
			"lease.max_backoff": "20s",
		}, "."), nil)

		t.Run("Should load them", func(t *testing.T) {
			t.Parallel()

			settings := runtime_common_settings.NewLeaseSettings(zap.NewNop(), k)

			assert.Equal(t, 10*time.Second, settings.Duration)
			assert.Equal(t, 20*time.Second, settings.MaxBackoff)
		})
	})

	t.Run("Given no configuration", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")

		t.Run("Should fall back to a 30s duration", func(t *testing.T) {
			t.Parallel()

			settings := runtime_common_settings.NewLeaseSettings(zap.NewNop(), k)

			assert.Equal(t, 30*time.Second, settings.Duration)
		})

		t.Run("Should fall back to a 1m max backoff", func(t *testing.T) {
			t.Parallel()

			settings := runtime_common_settings.NewLeaseSettings(zap.NewNop(), k)

			assert.Equal(t, time.Minute, settings.MaxBackoff)
		})
	})

	t.Run("Given a duration shorter than 3s", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"lease.duration": "2s",
		}, "."), nil)

		t.Run("Should fall back to the default duration", func(t *testing.T) {
			t.Parallel()

			settings := runtime_common_settings.NewLeaseSettings(zap.NewNop(), k)

			assert.Equal(t, 30*time.Second, settings.Duration)
		})
	})

	t.Run("Given a non-positive max backoff", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"lease.max_backoff": "0s",
		}, "."), nil)

		t.Run("Should fall back to the default max backoff", func(t *testing.T) {
			t.Parallel()

			settings := runtime_common_settings.NewLeaseSettings(zap.NewNop(), k)

			assert.Equal(t, time.Minute, settings.MaxBackoff)
		})
	})
}
