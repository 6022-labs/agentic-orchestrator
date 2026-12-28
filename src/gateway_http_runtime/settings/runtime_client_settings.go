package settings

import (
	"strings"

	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

const (
	RuntimeClientSettingsKey = "runtime_client"

	defaultRuntimeBaseUrl               = "http://127.0.0.1:5001"
	defaultRuntimeRequestTimeoutSeconds = 30
	runtimeInternalPrefix               = "/internal"
)

type RuntimeClientSettings struct {
	BaseUrl               string `koanf:"base_url"`
	RequestTimeoutSeconds uint64 `koanf:"request_timeout_seconds"`
}

func NewRuntimeClientSettings(logger *zap.Logger, k *koanf.Koanf) *RuntimeClientSettings {
	settings := RuntimeClientSettings{
		BaseUrl:               defaultRuntimeBaseUrl,
		RequestTimeoutSeconds: defaultRuntimeRequestTimeoutSeconds,
	}
	if err := k.Unmarshal(RuntimeClientSettingsKey, &settings); err != nil {
		logger.Fatal("failed to unmarshal runtime client settings", zap.Error(err))
	}

	settings.BaseUrl = strings.TrimRight(strings.TrimSpace(settings.BaseUrl), "/")
	if settings.BaseUrl == "" {
		settings.BaseUrl = defaultRuntimeBaseUrl
	}
	if settings.RequestTimeoutSeconds == 0 {
		settings.RequestTimeoutSeconds = defaultRuntimeRequestTimeoutSeconds
	}

	return &settings
}

// InternalUrl is the base of every runtime route the gateway calls.
func (s *RuntimeClientSettings) InternalUrl() string {
	return s.BaseUrl + runtimeInternalPrefix
}
