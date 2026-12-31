package settings_test

import (
	"testing"

	slack_settings "github.com/6022-labs/agentic-orchestrator/src/channel_slack/settings"
	"github.com/google/uuid"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func generateEnabledSlackSettingsValues() map[string]any {
	return map[string]any{
		"slack.enabled":                 true,
		"slack.bridge_id":               "6b0f6a4e-0d3b-4f0e-9d0a-3f6a4a0d1c11",
		"slack.app_id":                  " app-id ",
		"slack.api_base_url":            " https://slack.example.com ",
		"slack.bot_token":               " bot-token ",
		"slack.accepted_channel_prefix": " bot ",
	}
}

func loadSlackSettingsFailingFast(values map[string]any) func() {
	k := koanf.New(".")
	_ = k.Load(confmap.Provider(values, "."), nil)
	logger := zap.NewNop().WithOptions(zap.WithFatalHook(zapcore.WriteThenPanic))

	return func() { slack_settings.NewSlackSettings(logger, k) }
}

func TestWhenLoadingSlackSettings(t *testing.T) {
	t.Parallel()

	t.Run("Given slack is disabled and nothing else is set", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep the defaults", func(t *testing.T) {
			t.Parallel()

			settings := slack_settings.NewSlackSettings(zap.NewNop(), koanf.New("."))

			assert.False(t, settings.Enabled)
			assert.Equal(t, "https://slack.com", settings.ApiBaseURL)
			assert.Equal(t, "ai", settings.AcceptedChannelPrefix)
		})
	})

	t.Run("Given slack is enabled with every required value", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(generateEnabledSlackSettingsValues(), "."), nil)

		t.Run("Should load them trimmed", func(t *testing.T) {
			t.Parallel()

			settings := slack_settings.NewSlackSettings(zap.NewNop(), k)

			assert.True(t, settings.Enabled)
			assert.Equal(t, uuid.MustParse("6b0f6a4e-0d3b-4f0e-9d0a-3f6a4a0d1c11"), settings.BridgeID)
			assert.Equal(t, "app-id", settings.AppId)
			assert.Equal(t, "https://slack.example.com", settings.ApiBaseURL)
			assert.Equal(t, "bot-token", settings.BotToken)
			assert.Equal(t, "bot", settings.AcceptedChannelPrefix)
		})
	})

	t.Run("Given slack is enabled without a bridge id", func(t *testing.T) {
		t.Parallel()

		values := generateEnabledSlackSettingsValues()
		delete(values, "slack.bridge_id")

		t.Run("Should fail fast", func(t *testing.T) {
			t.Parallel()

			assert.Panics(t, loadSlackSettingsFailingFast(values))
		})
	})

	t.Run("Given slack is enabled without an app id", func(t *testing.T) {
		t.Parallel()

		values := generateEnabledSlackSettingsValues()
		values["slack.app_id"] = " "

		t.Run("Should fail fast", func(t *testing.T) {
			t.Parallel()

			assert.Panics(t, loadSlackSettingsFailingFast(values))
		})
	})

	t.Run("Given slack is enabled without a bot token", func(t *testing.T) {
		t.Parallel()

		values := generateEnabledSlackSettingsValues()
		delete(values, "slack.bot_token")

		t.Run("Should fail fast", func(t *testing.T) {
			t.Parallel()

			assert.Panics(t, loadSlackSettingsFailingFast(values))
		})
	})

	t.Run("Given blank values where a default exists", func(t *testing.T) {
		t.Parallel()

		k := koanf.New(".")
		_ = k.Load(confmap.Provider(map[string]any{
			"slack.api_base_url":            " ",
			"slack.accepted_channel_prefix": " ",
		}, "."), nil)

		t.Run("Should keep the defaults", func(t *testing.T) {
			t.Parallel()

			settings := slack_settings.NewSlackSettings(zap.NewNop(), k)

			assert.Equal(t, "https://slack.com", settings.ApiBaseURL)
			assert.Equal(t, "ai", settings.AcceptedChannelPrefix)
		})
	})
}
