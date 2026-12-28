package settings_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/settings"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestWhenLoadingRuntimeClientSettings(t *testing.T) {
	t.Parallel()

	t.Run("Given no configuration", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")

		t.Run("Should use the defaults", func(t *testing.T) {
			t.Parallel()

			runtimeClientSettings := settings.NewRuntimeClientSettings(zap.NewNop(), k)

			assert.Equal(t, "http://127.0.0.1:5001", runtimeClientSettings.BaseUrl)
			assert.Equal(t, uint64(30), runtimeClientSettings.RequestTimeoutSeconds)
		})
	})

	t.Run("Given a base url with spaces and a trailing slash", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"runtime_client.base_url": " http://runtime:5001/ ",
		}, "."), nil)

		t.Run("Should trim it", func(t *testing.T) {
			t.Parallel()

			runtimeClientSettings := settings.NewRuntimeClientSettings(zap.NewNop(), k)

			assert.Equal(t, "http://runtime:5001", runtimeClientSettings.BaseUrl)
		})
	})

	t.Run("Given a blank base url", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"runtime_client.base_url": "  ",
		}, "."), nil)

		t.Run("Should fall back to the default", func(t *testing.T) {
			t.Parallel()

			runtimeClientSettings := settings.NewRuntimeClientSettings(zap.NewNop(), k)

			assert.Equal(t, "http://127.0.0.1:5001", runtimeClientSettings.BaseUrl)
		})
	})

	t.Run("Given a zero request timeout", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"runtime_client.request_timeout_seconds": 0,
		}, "."), nil)

		t.Run("Should fall back to the default", func(t *testing.T) {
			t.Parallel()

			runtimeClientSettings := settings.NewRuntimeClientSettings(zap.NewNop(), k)

			assert.Equal(t, uint64(30), runtimeClientSettings.RequestTimeoutSeconds)
		})
	})

	t.Run("Given a configured request timeout", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"runtime_client.request_timeout_seconds": 5,
		}, "."), nil)

		t.Run("Should keep it", func(t *testing.T) {
			t.Parallel()

			runtimeClientSettings := settings.NewRuntimeClientSettings(zap.NewNop(), k)

			assert.Equal(t, uint64(5), runtimeClientSettings.RequestTimeoutSeconds)
		})
	})

	t.Run("Given a runtime client", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"runtime_client.base_url": "http://runtime:5001/",
		}, "."), nil)

		t.Run("Should build the internal url from the base url", func(t *testing.T) {
			t.Parallel()

			runtimeClientSettings := settings.NewRuntimeClientSettings(zap.NewNop(), k)

			assert.Equal(t, "http://runtime:5001/internal", runtimeClientSettings.InternalUrl())
		})
	})
}
