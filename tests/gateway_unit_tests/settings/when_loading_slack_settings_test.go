package settings_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/gateway/settings"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestWhenLoadingSlackSettings(t *testing.T) {
	t.Parallel()

	t.Run("Given no configuration", func(t *testing.T) {
		t.Parallel()

		t.Run("Should be disabled", func(t *testing.T) {
			t.Parallel()

			slackSettings := settings.NewSlackSettings(zap.NewNop(), koanf.New("."))

			assert.False(t, slackSettings.Enabled)
		})
	})

	t.Run("Given slack is enabled without a signing secret", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{"slack.enabled": true, "slack.signing_secret": "  "}, "."), nil)

		t.Run("Should fail fast", func(t *testing.T) {
			t.Parallel()

			logger := zap.NewNop().WithOptions(zap.WithFatalHook(zapcore.WriteThenPanic))

			assert.Panics(t, func() {
				settings.NewSlackSettings(logger, k)
			})
		})
	})

	t.Run("Given slack is disabled without a signing secret", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{"slack.enabled": false}, "."), nil)

		t.Run("Should load without failing", func(t *testing.T) {
			t.Parallel()

			logger := zap.NewNop().WithOptions(zap.WithFatalHook(zapcore.WriteThenPanic))

			assert.NotPanics(t, func() {
				settings.NewSlackSettings(logger, k)
			})
		})
	})

	t.Run("Given slack is enabled with a signing secret", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"slack.enabled":        true,
			"slack.signing_secret": " signing-secret ",
		}, "."), nil)

		t.Run("Should load the trimmed secret", func(t *testing.T) {
			t.Parallel()

			slackSettings := settings.NewSlackSettings(zap.NewNop(), k)

			assert.True(t, slackSettings.Enabled)
			assert.Equal(t, "signing-secret", slackSettings.SigningSecret)
		})
	})
}
