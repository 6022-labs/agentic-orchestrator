package interfaces

import "context"

const (
	AuthMethodJwt       = "jwt"
	AuthMethodSignature = "signature"
	AuthMethodSlack     = "slack"
	AuthMethodNone      = "none"
)

// GatewayMetricsInterface records the gateway.* and cache.* metrics of the edge.
type GatewayMetricsInterface interface {
	// RecordAuth records one authenticated-route decision; method is none when nothing was injected.
	RecordAuth(ctx context.Context, method string, authenticated bool)
	// RecordWebhookVerification records one channel webhook authenticity check; platform is a known channel.
	RecordWebhookVerification(ctx context.Context, platform string, err error)
	RecordWalletVerification(ctx context.Context, err error)
	RecordCacheResult(ctx context.Context, cacheName string, hit bool)
}
