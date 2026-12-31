package repositories

import (
	"context"
	"time"
)

type LeaseRepositoryInterface interface {
	// Claim takes a free or expired lease, or extends the holder's own, on the database clock; false when another holds it
	Claim(ctx context.Context, name string, holderId string, duration time.Duration) (bool, error)
	// Release frees the lease if holderId still holds it.
	Release(ctx context.Context, name string, holderId string) error
}
