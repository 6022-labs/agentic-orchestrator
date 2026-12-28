package services_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/runtime_common/services"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_common/settings"
	"github.com/6022-labs/agentic-orchestrator/tests/runtime_common_mocks/repositories_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

const (
	whenRunningJobName  = "test-job"
	whenRunningDuration = 30 * time.Second
	// whenRunningRenewal is a third of the duration, so one renewal can fail before the job must stop.
	whenRunningRenewal = 10 * time.Second
)

type WhenRunningALeasedJobTestingSuite struct {
	leaseRepository *repositories_mocks.MockLeaseRepositoryInterface

	sut *services.LeasedJobRunner
}

func WhenRunningALeasedJobBeforeEach(t *testing.T) *WhenRunningALeasedJobTestingSuite {
	leaseRepository := repositories_mocks.NewMockLeaseRepositoryInterface(gomock.NewController(t))

	sut := services.NewLeasedJobRunner(
		zap.NewNop(),
		&settings.LeaseSettings{Duration: whenRunningDuration, MaxBackoff: 3 * time.Second},
		leaseRepository,
	)

	return &WhenRunningALeasedJobTestingSuite{
		leaseRepository: leaseRepository,
		sut:             sut,
	}
}

func (s *WhenRunningALeasedJobTestingSuite) expectClaim(claimed bool, err error) *gomock.Call {
	return s.leaseRepository.EXPECT().
		Claim(gomock.Any(), whenRunningJobName, gomock.Any(), whenRunningDuration).
		Return(claimed, err)
}

func (s *WhenRunningALeasedJobTestingSuite) expectRelease() *gomock.Call {
	return s.leaseRepository.EXPECT().Release(gomock.Any(), whenRunningJobName, gomock.Any()).Return(nil)
}

// runFor runs the job in the bubble's fake time and returns once Run did, after duration.
func (s *WhenRunningALeasedJobTestingSuite) runFor(duration time.Duration, job func(ctx context.Context) error) {
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	s.sut.Run(ctx, whenRunningJobName, job)
}

func TestWhenRunningALeasedJob(t *testing.T) {
	t.Parallel()

	runUntilCancelled := func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}

	t.Run("Given another replica holds the lease", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningALeasedJobTestingSuite) {
			suite.expectClaim(false, nil).Times(3)
		}

		t.Run("Should only claim again at each renewal interval", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				initSuite(suite)
				runs := 0

				suite.runFor(2*whenRunningRenewal+time.Second, func(context.Context) error {
					runs++
					return nil
				})

				assert.Zero(t, runs)
			})
		})
	})

	t.Run("Given the lease cannot be claimed", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningALeasedJobTestingSuite) {
			gomock.InOrder(
				suite.expectClaim(false, assert.AnError).Times(1),
				suite.expectClaim(true, nil).Times(1),
			)
			suite.expectRelease().Times(1)
		}

		t.Run("Should run the job once a later claim succeeds", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				initSuite(suite)
				start := time.Now()
				var startedAfter time.Duration

				suite.runFor(whenRunningRenewal+time.Second, func(ctx context.Context) error {
					startedAfter = time.Since(start)
					return runUntilCancelled(ctx)
				})

				assert.Equal(t, whenRunningRenewal, startedAfter)
			})
		})
	})

	t.Run("Given the job keeps failing", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningALeasedJobTestingSuite) {
			suite.expectClaim(true, nil).Times(5)
			suite.expectRelease().Times(5)
		}

		t.Run("Should double the wait before each run up to the maximum", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				initSuite(suite)
				start := time.Now()
				var startedAfter []time.Duration

				suite.runFor(10*time.Second, func(context.Context) error {
					startedAfter = append(startedAfter, time.Since(start))
					return assert.AnError
				})

				assert.Equal(
					t,
					[]time.Duration{0, time.Second, 3 * time.Second, 6 * time.Second, 9 * time.Second},
					startedAfter,
				)
			})
		})
	})

	t.Run("Given the job fails after a run longer than the maximum backoff", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningALeasedJobTestingSuite) {
			suite.expectClaim(true, nil).Times(4)
			suite.expectRelease().Times(4)
		}

		t.Run("Should wait from the initial backoff again", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				initSuite(suite)
				start := time.Now()
				var startedAfter []time.Duration

				suite.runFor(9*time.Second, func(context.Context) error {
					startedAfter = append(startedAfter, time.Since(start))
					if len(startedAfter) == 3 {
						time.Sleep(4 * time.Second)
					}
					return assert.AnError
				})

				assert.Equal(t, []time.Duration{0, time.Second, 3 * time.Second, 8 * time.Second}, startedAfter)
			})
		})
	})

	t.Run("Given the lease is lost", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningALeasedJobTestingSuite) {
			gomock.InOrder(
				suite.expectClaim(true, nil).Times(1),
				suite.expectClaim(false, nil).Times(2),
			)
		}

		t.Run("Should cancel the job", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				initSuite(suite)
				suite.expectRelease().Times(1)
				var cause error

				suite.runFor(whenRunningRenewal+2*time.Second, func(ctx context.Context) error {
					<-ctx.Done()
					cause = context.Cause(ctx)
					return ctx.Err()
				})

				assert.EqualError(t, cause, "lease lost")
			})
		})

		t.Run("Should release the lease only once the job stopped", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				initSuite(suite)
				start := time.Now()
				var releasedAfter time.Duration
				suite.expectRelease().
					Do(func(context.Context, string, string) { releasedAfter = time.Since(start) }).
					Times(1)

				suite.runFor(whenRunningRenewal+7*time.Second, func(ctx context.Context) error {
					<-ctx.Done()
					time.Sleep(5 * time.Second)
					return ctx.Err()
				})

				assert.Equal(t, whenRunningRenewal+5*time.Second, releasedAfter)
			})
		})
	})

	t.Run("Given one renewal fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningALeasedJobTestingSuite) {
			gomock.InOrder(
				suite.expectClaim(true, nil).Times(1),
				suite.expectClaim(false, assert.AnError).Times(1),
				suite.expectClaim(true, nil).Times(4),
			)
			suite.expectRelease().Times(1)
		}

		t.Run("Should keep the job running", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				initSuite(suite)
				start := time.Now()
				var stoppedAfter time.Duration

				suite.runFor(5*whenRunningRenewal+time.Second, func(ctx context.Context) error {
					<-ctx.Done()
					stoppedAfter = time.Since(start)
					return ctx.Err()
				})

				assert.Equal(t, 5*whenRunningRenewal+time.Second, stoppedAfter)
			})
		})
	})

	t.Run("Given every renewal fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningALeasedJobTestingSuite) {
			gomock.InOrder(
				suite.expectClaim(true, nil).Times(1),
				suite.expectClaim(false, assert.AnError).MinTimes(1),
			)
		}

		t.Run("Should cancel the job before the lease expires", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				initSuite(suite)
				suite.expectRelease().Times(1)
				start := time.Now()
				var cause error
				var stoppedAfter time.Duration

				suite.runFor(2*whenRunningDuration, func(ctx context.Context) error {
					<-ctx.Done()
					cause = context.Cause(ctx)
					stoppedAfter = time.Since(start)
					return ctx.Err()
				})

				assert.ErrorIs(t, cause, assert.AnError)
				assert.Less(t, stoppedAfter, whenRunningDuration)
			})
		})

		t.Run("Should release the lease only once the job stopped", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				initSuite(suite)
				start := time.Now()
				var releasedAfter time.Duration
				suite.expectRelease().
					Do(func(context.Context, string, string) { releasedAfter = time.Since(start) }).
					Times(1)

				suite.runFor(2*whenRunningDuration, func(ctx context.Context) error {
					<-ctx.Done()
					time.Sleep(5 * time.Second)
					return ctx.Err()
				})

				assert.Equal(t, 2*whenRunningRenewal+5*time.Second, releasedAfter)
			})
		})
	})

	t.Run("Given a renewal never answers", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningALeasedJobTestingSuite) {
			gomock.InOrder(
				suite.expectClaim(true, nil).Times(1),
				suite.leaseRepository.EXPECT().
					Claim(gomock.Any(), whenRunningJobName, gomock.Any(), whenRunningDuration).
					DoAndReturn(func(ctx context.Context, _, _ string, _ time.Duration) (bool, error) {
						<-ctx.Done()
						return false, ctx.Err()
					}).
					MinTimes(1),
			)
			suite.expectRelease().Times(1)
		}

		t.Run("Should cancel the job before the lease expires", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				initSuite(suite)
				start := time.Now()
				var stoppedAfter time.Duration

				suite.runFor(2*whenRunningDuration, func(ctx context.Context) error {
					<-ctx.Done()
					stoppedAfter = time.Since(start)
					return ctx.Err()
				})

				assert.Less(t, stoppedAfter, whenRunningDuration)
			})
		})
	})

	t.Run("Given one renewal fails after the first lease would have expired", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningALeasedJobTestingSuite) {
			gomock.InOrder(
				suite.expectClaim(true, nil).Times(4),
				suite.expectClaim(false, assert.AnError).Times(1),
				suite.expectClaim(true, nil).Times(1),
			)
			suite.expectRelease().Times(1)
		}

		t.Run("Should keep the job running", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				initSuite(suite)
				start := time.Now()
				var stoppedAfter time.Duration

				suite.runFor(5*whenRunningRenewal+time.Second, func(ctx context.Context) error {
					<-ctx.Done()
					stoppedAfter = time.Since(start)
					return ctx.Err()
				})

				assert.Equal(t, 5*whenRunningRenewal+time.Second, stoppedAfter)
			})
		})
	})

	t.Run("Given the claim answers late and every renewal fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningALeasedJobTestingSuite) {
			gomock.InOrder(
				suite.expectClaim(true, nil).
					Do(func(context.Context, string, string, time.Duration) { time.Sleep(12 * time.Second) }).
					Times(1),
				suite.expectClaim(false, assert.AnError).MinTimes(1),
			)
			suite.expectRelease().Times(1)
		}

		t.Run("Should cancel the job before the lease expires", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				initSuite(suite)
				start := time.Now()
				var stoppedAfter time.Duration

				suite.runFor(2*whenRunningDuration, func(ctx context.Context) error {
					<-ctx.Done()
					stoppedAfter = time.Since(start)
					return ctx.Err()
				})

				assert.Less(t, stoppedAfter, whenRunningDuration)
			})
		})
	})

	t.Run("Given a renewal answers late and the next ones fail", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningALeasedJobTestingSuite) {
			gomock.InOrder(
				suite.expectClaim(true, nil).Times(1),
				suite.expectClaim(true, nil).
					Do(func(context.Context, string, string, time.Duration) { time.Sleep(9 * time.Second) }).
					Times(1),
				suite.expectClaim(false, assert.AnError).MinTimes(1),
			)
			suite.expectRelease().Times(1)
		}

		t.Run("Should cancel the job before the lease expires", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				initSuite(suite)
				start := time.Now()
				var stoppedAfter time.Duration

				suite.runFor(2*whenRunningDuration, func(ctx context.Context) error {
					<-ctx.Done()
					stoppedAfter = time.Since(start)
					return ctx.Err()
				})

				assert.Less(t, stoppedAfter, whenRunningRenewal+whenRunningDuration)
			})
		})
	})

	t.Run("Given releasing the lease never answers", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenRunningALeasedJobTestingSuite) {
			suite.expectClaim(true, nil).Times(1)
			suite.leaseRepository.EXPECT().
				Release(gomock.Any(), whenRunningJobName, gomock.Any()).
				DoAndReturn(func(ctx context.Context, _, _ string) error {
					<-ctx.Done()
					return ctx.Err()
				}).
				Times(1)
		}

		t.Run("Should return after one renewal interval", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				initSuite(suite)
				start := time.Now()

				suite.runFor(time.Second, runUntilCancelled)

				assert.Equal(t, time.Second+whenRunningRenewal, time.Since(start))
			})
		})
	})

	t.Run("Given the context ends", func(t *testing.T) {
		t.Parallel()

		t.Run("Should release the lease with a context that is still alive", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				suite.expectClaim(true, nil).Times(1)
				suite.leaseRepository.EXPECT().
					Release(
						gomock.Cond(func(ctx context.Context) bool { return ctx.Err() == nil }),
						whenRunningJobName,
						gomock.Any(),
					).
					Return(nil).
					Times(1)

				suite.runFor(time.Second, runUntilCancelled)
			})
		})

		t.Run("Should claim, renew then release under one holder id", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRunningALeasedJobBeforeEach(t)
				var holderIds []string
				suite.expectClaim(true, nil).
					Do(func(_ context.Context, _, holderId string, _ time.Duration) {
						holderIds = append(holderIds, holderId)
					}).
					Times(2)
				suite.expectRelease().
					Do(func(_ context.Context, _, holderId string) { holderIds = append(holderIds, holderId) }).
					Times(1)

				suite.runFor(whenRunningRenewal+time.Second, runUntilCancelled)

				if assert.Len(t, holderIds, 3) {
					assert.NotEmpty(t, holderIds[0])
					assert.Equal(t, holderIds[0], holderIds[1])
					assert.Equal(t, holderIds[0], holderIds[2])
				}
			})
		})
	})
}
