package services_test

import (
	"testing"
	"testing/synctest"
	"time"

	"go.uber.org/mock/gomock"
)

type WhenStartingBlockFinalizerTestingSuite struct {
	*WhenSchedulingBlockFinalizationTestingSuite
}

func WhenStartingBlockFinalizerBeforeEach(t *testing.T) *WhenStartingBlockFinalizerTestingSuite {
	return &WhenStartingBlockFinalizerTestingSuite{WhenSchedulingBlockFinalizationBeforeEach(t)}
}

func TestWhenStartingBlockFinalizer(t *testing.T) {
	t.Parallel()

	t.Run("Given the delay of a scheduled block has passed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should raise the ceiling to the block", func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				suite := WhenStartingBlockFinalizerBeforeEach(t)
				suite.sut.ScheduleFinalization(10)
				time.Sleep(finalizationDelay)
				synctest.Wait()
				suite.mockBlockEventsQueue.EXPECT().RaiseDequeueCeiling(gomock.Any(), uint64(10)).Times(1)

				suite.sut.Start()
			})
		})
	})

	t.Run("Given the delay of a scheduled block has not passed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should raise the ceiling to the block at the end of its delay", func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				suite := WhenStartingBlockFinalizerBeforeEach(t)
				suite.expectCeilingAfter(t, finalizationDelay, 10)
				suite.sut.ScheduleFinalization(10)

				suite.start()

				time.Sleep(finalizationDelay)
				synctest.Wait()
			})
		})
	})
}
