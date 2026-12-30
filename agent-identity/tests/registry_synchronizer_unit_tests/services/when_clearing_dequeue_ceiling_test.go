package services_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

type WhenClearingDequeueCeilingTestingSuite struct {
	*WhenRaisingDequeueCeilingTestingSuite
}

func WhenClearingDequeueCeilingBeforeEach(t *testing.T) *WhenClearingDequeueCeilingTestingSuite {
	return &WhenClearingDequeueCeilingTestingSuite{WhenRaisingDequeueCeilingBeforeEach(t)}
}

func TestWhenClearingDequeueCeiling(t *testing.T) {
	t.Parallel()

	t.Run("Given a block above the ceiling", func(t *testing.T) {
		t.Parallel()

		t.Run("Should dequeue it", func(t *testing.T) {
			t.Parallel()
			suite := WhenClearingDequeueCeilingBeforeEach(t)
			suite.addFinalizedBlock(t, 11)
			suite.sut.RaiseDequeueCeiling(10)

			suite.sut.ClearDequeueCeiling()

			blockNumber, item := suite.sut.Dequeue(context.Background())
			assert.Equal(t, uint64(11), blockNumber)
			assert.NotNil(t, item)
		})
	})
}
