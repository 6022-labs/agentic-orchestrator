package services_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/services"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/settings"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/registry_synchronizer_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

const finalizationDelay = 2 * time.Second

type WhenSchedulingBlockFinalizationTestingSuite struct {
	mockBlockEventsQueue *interfaces_mocks.MockBlockEventsQueueInterface

	sut *services.BlockFinalizer
}

func WhenSchedulingBlockFinalizationBeforeEach(t *testing.T) *WhenSchedulingBlockFinalizationTestingSuite {
	mockBlockEventsQueue := interfaces_mocks.NewMockBlockEventsQueueInterface(gomock.NewController(t))

	return &WhenSchedulingBlockFinalizationTestingSuite{
		mockBlockEventsQueue: mockBlockEventsQueue,

		sut: services.NewBlockFinalizer(
			&settings.SyncSettings{BlockFinalizationDelay: finalizationDelay},
			mockBlockEventsQueue,
		),
	}
}

func (suite *WhenSchedulingBlockFinalizationTestingSuite) start() {
	suite.mockBlockEventsQueue.EXPECT().RaiseDequeueCeiling(gomock.Any(), uint64(0)).Times(1)
	suite.sut.Start()
}

func (suite *WhenSchedulingBlockFinalizationTestingSuite) expectCeilingAfter(
	t *testing.T,
	delay time.Duration,
	blockNumber uint64,
) {
	start := time.Now()
	suite.mockBlockEventsQueue.EXPECT().
		RaiseDequeueCeiling(gomock.Any(), blockNumber).
		Do(func(context.Context, uint64) { assert.Equal(t, delay, time.Since(start)) }).
		Times(1)
}

func TestWhenSchedulingBlockFinalization(t *testing.T) {
	t.Parallel()

	t.Run("Given the finalizer is not started", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not raise the ceiling", func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				suite := WhenSchedulingBlockFinalizationBeforeEach(t)
				suite.mockBlockEventsQueue.EXPECT().RaiseDequeueCeiling(gomock.Any(), gomock.Any()).Times(0)

				suite.sut.ScheduleFinalization(10)

				time.Sleep(finalizationDelay)
				synctest.Wait()
			})
		})
	})

	t.Run("Given the delay has not passed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not raise the ceiling yet", func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				suite := WhenSchedulingBlockFinalizationBeforeEach(t)
				suite.start()
				suite.mockBlockEventsQueue.EXPECT().RaiseDequeueCeiling(gomock.Any(), gomock.Any()).Times(0)

				suite.sut.ScheduleFinalization(10)

				time.Sleep(finalizationDelay - time.Nanosecond)
				synctest.Wait()
			})
		})
	})

	t.Run("Given the delay has passed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should raise the ceiling to the block", func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				suite := WhenSchedulingBlockFinalizationBeforeEach(t)
				suite.start()
				suite.expectCeilingAfter(t, finalizationDelay, 10)

				suite.sut.ScheduleFinalization(10)

				time.Sleep(finalizationDelay)
				synctest.Wait()
			})
		})
	})

	t.Run("Given the block is already scheduled", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep its first delay", func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				suite := WhenSchedulingBlockFinalizationBeforeEach(t)
				suite.start()
				suite.expectCeilingAfter(t, finalizationDelay, 10)
				suite.sut.ScheduleFinalization(10)
				time.Sleep(finalizationDelay / 2)

				suite.sut.ScheduleFinalization(10)

				time.Sleep(finalizationDelay / 2)
				synctest.Wait()
			})
		})
	})

	t.Run("Given a later block is scheduled before the delay has passed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should give the later block its own full delay", func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				suite := WhenSchedulingBlockFinalizationBeforeEach(t)
				suite.start()
				suite.expectCeilingAfter(t, finalizationDelay, 10)
				suite.expectCeilingAfter(t, finalizationDelay/2+finalizationDelay, 11)
				suite.sut.ScheduleFinalization(10)
				time.Sleep(finalizationDelay / 2)

				suite.sut.ScheduleFinalization(11)

				time.Sleep(finalizationDelay)
				synctest.Wait()
			})
		})
	})

	t.Run("Given an earlier block is scheduled after a later one", func(t *testing.T) {
		t.Parallel()

		t.Run("Should raise the ceiling once, to the later block", func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				suite := WhenSchedulingBlockFinalizationBeforeEach(t)
				suite.start()
				suite.expectCeilingAfter(t, finalizationDelay, 11)
				suite.sut.ScheduleFinalization(11)
				time.Sleep(finalizationDelay / 2)

				suite.sut.ScheduleFinalization(10)

				time.Sleep(finalizationDelay)
				synctest.Wait()
			})
		})
	})
}
