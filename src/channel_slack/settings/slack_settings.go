package settings

import (
	"strings"

	"github.com/google/uuid"
	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

const SlackSettingsKey = "slack"

type SlackSettings struct {
	Enabled               bool      `koanf:"enabled"`
	BridgeID              uuid.UUID `koanf:"bridge_id"` // any stable UUID, it identifies this bridge's conversations
	AppId                 string    `koanf:"app_id"`
	ApiBaseURL            string    `koanf:"api_base_url"`
	BotToken              string    `koanf:"bot_token"`
	AcceptedChannelPrefix string    `koanf:"accepted_channel_prefix"`
}

func NewSlackSettings(logger *zap.Logger, k *koanf.Koanf) *SlackSettings {
	settings := SlackSettings{
		ApiBaseURL:            "https://slack.com",
		AcceptedChannelPrefix: "ai",
	}

	if err := k.Unmarshal(SlackSettingsKey, &settings); err != nil {
		logger.Fatal("failed to unmarshal slack settings", zap.Error(err))
	}

	settings.AppId = strings.TrimSpace(settings.AppId)
	settings.ApiBaseURL = strings.TrimSpace(settings.ApiBaseURL)
	settings.BotToken = strings.TrimSpace(settings.BotToken)
	settings.AcceptedChannelPrefix = strings.TrimSpace(settings.AcceptedChannelPrefix)

	if len(settings.ApiBaseURL) == 0 {
		settings.ApiBaseURL = "https://slack.com"
	}

	if len(settings.AcceptedChannelPrefix) == 0 {
		settings.AcceptedChannelPrefix = "ai"
	}

	if !settings.Enabled {
		return &settings
	}

	if settings.BridgeID == uuid.Nil {
		logger.Fatal("please set your slack.bridge_id value in your configuration (any stable UUID)")
	}

	if len(strings.TrimSpace(settings.AppId)) == 0 {
		logger.Fatal("please set your slack.app_id value in your configuration")
	}

	if len(strings.TrimSpace(settings.BotToken)) == 0 {
		logger.Fatal("please set your slack.bot_token value in your configuration")
	}

	return &settings
}
