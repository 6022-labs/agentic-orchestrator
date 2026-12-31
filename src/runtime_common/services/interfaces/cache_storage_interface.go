package interfaces

import (
	"context"
	"time"
)

// CacheStorageInterface is the cache every runtime domain shares, so each caller prefixes its own keys.
type CacheStorageInterface interface {
	// Store keeps the value without a TTL when expiration is nil.
	Store(ctx context.Context, key string, value string, expiration *time.Duration) error
	// Read returns a nil value with a nil error on a miss.
	Read(ctx context.Context, key string) (*string, error)
}
