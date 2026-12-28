package settings

import (
	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

const (
	CompletionDeliverySettingsKey = "completion_delivery"

	defaultCompletionDeliveryTimeoutSeconds = 30
)

// CompletionDeliverySettings bounds one delivery, so a silent chat platform can't hold a participant forever.
type CompletionDeliverySettings struct {
	TimeoutSeconds int `koanf:"timeout_seconds"`
}

func NewCompletionDeliverySettings(logger *zap.Logger, k *koanf.Koanf) *CompletionDeliverySettings {
	settings := CompletionDeliverySettings{TimeoutSeconds: defaultCompletionDeliveryTimeoutSeconds}
	if err := k.Unmarshal(CompletionDeliverySettingsKey, &settings); err != nil {
		logger.Fatal("failed to unmarshal completion delivery settings", zap.Error(err))
	}

	if settings.TimeoutSeconds <= 0 {
		logger.Warn("invalid completion_delivery.timeout_seconds, using 30")
		settings.TimeoutSeconds = defaultCompletionDeliveryTimeoutSeconds
	}

	return &settings
}
