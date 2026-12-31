package settings_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/common/settings"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestWhenLoadingHostSettings(t *testing.T) {
	t.Parallel()

	t.Run("Given configured values", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"host.api_port":         5001,
			"host.body_limit_bytes": 1024,
			"host.listen_address":   "  127.0.0.1  ",
		}, "."), nil)

		t.Run("Should load them", func(t *testing.T) {
			t.Parallel()

			hostSettings := settings.NewHostSettings(zap.NewNop(), k, "host", 3000)

			assert.Equal(t, 5001, hostSettings.ApiPort)
			assert.Equal(t, 1024, hostSettings.BodyLimitBytes)
		})

		t.Run("Should trim the listen address", func(t *testing.T) {
			t.Parallel()

			hostSettings := settings.NewHostSettings(zap.NewNop(), k, "host", 3000)

			assert.Equal(t, "127.0.0.1", hostSettings.ListenAddress)
		})
	})

	t.Run("Given no configuration", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")

		t.Run("Should fall back to the default port", func(t *testing.T) {
			t.Parallel()

			hostSettings := settings.NewHostSettings(zap.NewNop(), k, "host", 7001)

			assert.Equal(t, 7001, hostSettings.ApiPort)
		})

		t.Run("Should fall back to a 4MB body limit", func(t *testing.T) {
			t.Parallel()

			hostSettings := settings.NewHostSettings(zap.NewNop(), k, "host", 7001)

			assert.Equal(t, 4*1024*1024, hostSettings.BodyLimitBytes)
		})
	})

	t.Run("Given non-positive values", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"host.api_port":         0,
			"host.body_limit_bytes": 0,
		}, "."), nil)

		t.Run("Should fall back to the default port", func(t *testing.T) {
			t.Parallel()

			hostSettings := settings.NewHostSettings(zap.NewNop(), k, "host", 3000)

			assert.Equal(t, 3000, hostSettings.ApiPort)
		})

		t.Run("Should fall back to a 4MB body limit", func(t *testing.T) {
			t.Parallel()

			hostSettings := settings.NewHostSettings(zap.NewNop(), k, "host", 3000)

			assert.Equal(t, 4*1024*1024, hostSettings.BodyLimitBytes)
		})
	})

	t.Run("Given two host sections", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"gateway.api_port": 5001,
			"runtime.api_port": 6001,
		}, "."), nil)

		t.Run("Should load the section named by the key", func(t *testing.T) {
			t.Parallel()

			hostSettings := settings.NewHostSettings(zap.NewNop(), k, "runtime", 3000)

			assert.Equal(t, 6001, hostSettings.ApiPort)
		})
	})
}
