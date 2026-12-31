package settings

import (
	"time"

	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

const (
	LeaseSettingsKey = "lease"

	defaultLeaseDuration   = 30 * time.Second
	defaultLeaseMaxBackoff = time.Minute
	minimumLeaseDuration   = 3 * time.Second
)

// LeaseSettings tunes the jobs only one runtime replica may run; a dead holder is replaced after Duration.
type LeaseSettings struct {
	Duration   time.Duration `koanf:"duration"`
	MaxBackoff time.Duration `koanf:"max_backoff"`
}

func NewLeaseSettings(logger *zap.Logger, k *koanf.Koanf) *LeaseSettings {
	settings := LeaseSettings{Duration: defaultLeaseDuration, MaxBackoff: defaultLeaseMaxBackoff}
	if err := k.Unmarshal(LeaseSettingsKey, &settings); err != nil {
		logger.Fatal("failed to unmarshal lease settings", zap.Error(err))
	}

	if settings.Duration < minimumLeaseDuration {
		logger.Warn("lease.duration is too short, using the default", zap.Duration("default", defaultLeaseDuration))
		settings.Duration = defaultLeaseDuration
	}
	if settings.MaxBackoff <= 0 {
		logger.Warn("invalid lease.max_backoff, using the default", zap.Duration("default", defaultLeaseMaxBackoff))
		settings.MaxBackoff = defaultLeaseMaxBackoff
	}

	return &settings
}
