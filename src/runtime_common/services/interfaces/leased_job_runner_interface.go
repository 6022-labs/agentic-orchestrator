package interfaces

import "context"

// LeasedJobRunnerInterface keeps a job running on exactly one runtime replica.
type LeasedJobRunnerInterface interface {
	// Run blocks until ctx ends: it claims the named lease, runs job under a context cancelled when the lease is lost,
	// and starts over with a backoff whenever job returns or the lease is lost.
	Run(ctx context.Context, name string, job func(ctx context.Context) error)
}
