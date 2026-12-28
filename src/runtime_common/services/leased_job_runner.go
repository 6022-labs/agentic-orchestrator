package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_common/settings"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	leaseRenewalsPerDuration = 3
	initialBackoff           = time.Second
)

var errLeaseLost = errors.New("lease lost")

type LeasedJobRunner struct {
	logger          *zap.Logger
	leaseSettings   *settings.LeaseSettings
	leaseRepository repositories.LeaseRepositoryInterface
	holderId        string
}

func NewLeasedJobRunner(
	logger *zap.Logger,
	leaseSettings *settings.LeaseSettings,
	leaseRepository repositories.LeaseRepositoryInterface,
) *LeasedJobRunner {
	return &LeasedJobRunner{
		logger:          logger,
		leaseSettings:   leaseSettings,
		leaseRepository: leaseRepository,
		holderId:        uuid.NewString(),
	}
}

func (r *LeasedJobRunner) Run(ctx context.Context, name string, job func(ctx context.Context) error) {
	logger := r.logger.With(zap.String("job", name))
	backoff := initialBackoff

	for ctx.Err() == nil {
		claimedAt := time.Now()
		claimed, err := r.leaseRepository.Claim(ctx, name, r.holderId, r.leaseSettings.Duration)
		if err != nil {
			logger.Error("Failed to claim the job lease", zap.Error(err))
		}
		if !claimed {
			r.sleep(ctx, r.renewInterval())
			continue
		}

		start := time.Now()
		err = r.runLeased(ctx, name, claimedAt.Add(r.leaseSettings.Duration), job)
		r.release(ctx, name)
		if ctx.Err() != nil {
			return
		}

		// A run that outlived the longest backoff was healthy, so its failure starts from scratch.
		if time.Since(start) > r.leaseSettings.MaxBackoff {
			backoff = initialBackoff
		}
		logger.Error("Job stopped, restarting", zap.Duration("backoff", backoff), zap.Error(err))
		r.sleep(ctx, backoff)
		backoff = min(backoff*2, r.leaseSettings.MaxBackoff)
	}
}

// runLeased returns only once job has stopped, so two replicas never overlap.
func (r *LeasedJobRunner) runLeased(
	ctx context.Context,
	name string,
	expiresAt time.Time,
	job func(ctx context.Context) error,
) error {
	jobCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	done := make(chan error, 1)
	go func() { done <- job(jobCtx) }()

	ticker := time.NewTicker(r.renewInterval())
	defer ticker.Stop()

	for {
		select {
		case err := <-done:
			if cause := context.Cause(jobCtx); errors.Is(cause, errLeaseLost) {
				return cause
			}
			return err
		case <-ticker.C:
			renewedAt := time.Now()
			renewCtx, cancelRenew := context.WithTimeout(ctx, r.renewInterval())
			held, err := r.leaseRepository.Claim(renewCtx, name, r.holderId, r.leaseSettings.Duration)
			cancelRenew()

			switch {
			case held:
				expiresAt = renewedAt.Add(r.leaseSettings.Duration)
			case err == nil:
				cancel(errLeaseLost)
			// The next renewal would come too late, so stop while the lease still keeps other replicas out.
			case !time.Now().Add(r.renewInterval()).Before(expiresAt):
				cancel(fmt.Errorf("%w: %w", errLeaseLost, err))
			}
		}
	}
}

func (r *LeasedJobRunner) release(ctx context.Context, name string) {
	releaseCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), r.renewInterval())
	defer cancel()

	if err := r.leaseRepository.Release(releaseCtx, name, r.holderId); err != nil {
		r.logger.Warn("Failed to release the job lease", zap.String("job", name), zap.Error(err))
	}
}

func (r *LeasedJobRunner) renewInterval() time.Duration {
	return r.leaseSettings.Duration / leaseRenewalsPerDuration
}

func (r *LeasedJobRunner) sleep(ctx context.Context, duration time.Duration) {
	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}
