package services_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common/abi"
	"github.com/stretchr/testify/assert"
)

type WhenCheckingForQueuedBlocksTestingSuite struct {
	*WhenQueuingBlockEventsTestingSuite
}

func WhenCheckingForQueuedBlocksBeforeEach(t *testing.T) *WhenCheckingForQueuedBlocksTestingSuite {
	return &WhenCheckingForQueuedBlocksTestingSuite{WhenQueuingBlockEventsBeforeEach(t)}
}

func (suite *WhenCheckingForQueuedBlocksTestingSuite) addBlock(t *testing.T, blockNumber uint64) {
	assert.NoError(t, suite.sut.AddAgentCollectionV1MintedEvents(
		context.Background(),
		blockNumber,
		[]*abi.AgentCollectionV1Minted{{}},
	))
}

func TestWhenCheckingForQueuedBlocks(t *testing.T) {
	t.Parallel()

	t.Run("Given the queue is empty", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report everything up to the block as dequeued", func(t *testing.T) {
			t.Parallel()
			suite := WhenCheckingForQueuedBlocksBeforeEach(t)

			assert.True(t, suite.sut.IsDequeuedUpTo(10))
		})
	})

	t.Run("Given only a later block is queued", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report everything up to the block as dequeued", func(t *testing.T) {
			t.Parallel()
			suite := WhenCheckingForQueuedBlocksBeforeEach(t)
			suite.addBlock(t, 11)

			assert.True(t, suite.sut.IsDequeuedUpTo(10))
		})
	})

	t.Run("Given the block is queued but not finalized yet", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report the block as not dequeued", func(t *testing.T) {
			t.Parallel()
			suite := WhenCheckingForQueuedBlocksBeforeEach(t)
			suite.addBlock(t, 10)

			assert.False(t, suite.sut.IsDequeuedUpTo(10))
		})
	})

	t.Run("Given an earlier block is queued but not finalized yet", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report the block as not dequeued", func(t *testing.T) {
			t.Parallel()
			suite := WhenCheckingForQueuedBlocksBeforeEach(t)
			suite.addBlock(t, 5)

			assert.False(t, suite.sut.IsDequeuedUpTo(10))
		})
	})

	t.Run("Given the block was dequeued", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report everything up to the block as dequeued", func(t *testing.T) {
			t.Parallel()
			suite := WhenCheckingForQueuedBlocksBeforeEach(t)
			suite.addBlock(t, 10)
			waitForFinalization()
			_, item := suite.sut.Dequeue(context.Background())
			assert.NotNil(t, item)

			assert.True(t, suite.sut.IsDequeuedUpTo(10))
		})
	})
}
