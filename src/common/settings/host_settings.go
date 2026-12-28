package settings

import (
	"net"
	"strconv"
	"strings"

	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

const defaultHostBodyLimitBytes = 4 * 1024 * 1024

type HostSettings struct {
	ApiPort        int    `koanf:"api_port"`
	BodyLimitBytes int    `koanf:"body_limit_bytes"`
	ListenAddress  string `koanf:"listen_address"` // empty = all interfaces
}

// NewHostSettings loads the section named key, so each host keeps its own port when both share an environment.
func NewHostSettings(logger *zap.Logger, k *koanf.Koanf, key string, defaultApiPort int) *HostSettings {
	settings := HostSettings{
		ApiPort:        defaultApiPort,
		BodyLimitBytes: defaultHostBodyLimitBytes,
	}
	if err := k.Unmarshal(key, &settings); err != nil {
		logger.Fatal("failed to unmarshal host settings", zap.String("key", key), zap.Error(err))
	}

	settings.ListenAddress = strings.TrimSpace(settings.ListenAddress)
	if settings.ApiPort <= 0 {
		logger.Warn("invalid api_port, using default", zap.String("key", key), zap.Int("default", defaultApiPort))
		settings.ApiPort = defaultApiPort
	}
	if settings.BodyLimitBytes <= 0 {
		logger.Warn("invalid body_limit_bytes, using 4MB", zap.String("key", key))
		settings.BodyLimitBytes = defaultHostBodyLimitBytes
	}

	return &settings
}

// Address is what the host listens on; an IPv6 listen address works with or without brackets.
func (s *HostSettings) Address() string {
	return net.JoinHostPort(strings.Trim(s.ListenAddress, "[]"), strconv.Itoa(s.ApiPort))
}
