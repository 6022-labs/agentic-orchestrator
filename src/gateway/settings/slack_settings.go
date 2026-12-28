package settings

import (
	"strings"

	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

const SlackSettingsKey = "slack"

// SlackSettings is the gateway's part of the slack section: the runtime reads the rest and never sees the secret.
type SlackSettings struct {
	Enabled       bool   `koanf:"enabled"`
	SigningSecret string `koanf:"signing_secret"`
}

func NewSlackSettings(logger *zap.Logger, k *koanf.Koanf) *SlackSettings {
	settings := SlackSettings{}
	if err := k.Unmarshal(SlackSettingsKey, &settings); err != nil {
		logger.Fatal("failed to unmarshal slack settings", zap.Error(err))
	}

	settings.SigningSecret = strings.TrimSpace(settings.SigningSecret)
	if settings.Enabled && settings.SigningSecret == "" {
		logger.Fatal("please set your slack.signing_secret value in your configuration")
	}

	return &settings
}
