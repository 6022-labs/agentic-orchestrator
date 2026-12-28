package services_test

import (
	"testing"
	"testing/synctest"
	"time"
)

type WhenStoppingBlockFinalizerTestingSuite struct {
	*WhenSchedulingBlockFinalizationTestingSuite
}

func WhenStoppingBlockFinalizerBeforeEach(t *testing.T) *WhenStoppingBlockFinalizerTestingSuite {
	return &WhenStoppingBlockFinalizerTestingSuite{WhenSchedulingBlockFinalizationBeforeEach(t)}
}

func TestWhenStoppingBlockFinalizer(t *testing.T) {
	t.Parallel()

	t.Run("Given the delay of a scheduled block has not passed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not raise the ceiling to the block after a new start", func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				suite := WhenStoppingBlockFinalizerBeforeEach(t)
				suite.start()
				suite.sut.ScheduleFinalization(10)

				suite.sut.Stop()

				suite.start()
				time.Sleep(finalizationDelay)
				synctest.Wait()
			})
		})

		t.Run("Should give the block its full delay when it is scheduled again", func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				suite := WhenStoppingBlockFinalizerBeforeEach(t)
				suite.start()
				suite.sut.ScheduleFinalization(10)
				time.Sleep(finalizationDelay / 2)

				suite.sut.Stop()

				suite.start()
				suite.expectCeilingAfter(t, finalizationDelay, 10)
				suite.sut.ScheduleFinalization(10)
				time.Sleep(finalizationDelay)
				synctest.Wait()
			})
		})
	})

	t.Run("Given the delay of a scheduled block has passed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should start again without raising the ceiling to the block", func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				suite := WhenStoppingBlockFinalizerBeforeEach(t)
				suite.sut.ScheduleFinalization(10)
				time.Sleep(finalizationDelay)
				synctest.Wait()

				suite.sut.Stop()

				suite.start()
			})
		})
	})
}
