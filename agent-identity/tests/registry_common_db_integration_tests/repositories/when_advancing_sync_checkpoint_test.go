package repositories_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common_db/repositories"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
)

type WhenAdvancingSyncCheckpointTestingSuite struct {
	dbName string

	sut *repositories.SyncCheckpointRepository
}

func WhenAdvancingSyncCheckpointBeforeEach(t *testing.T) *WhenAdvancingSyncCheckpointTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	return &WhenAdvancingSyncCheckpointTestingSuite{
		sut:    repositories.NewSyncCheckpointRepository(dbClient),
		dbName: dbName,
	}
}

func WhenAdvancingSyncCheckpointAfterEach(suite *WhenAdvancingSyncCheckpointTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(suite.dbName)
}

func (suite *WhenAdvancingSyncCheckpointTestingSuite) saveCheckpoint(t *testing.T, block uint64) {
	_, err := suite.sut.Save(
		context.Background(),
		model_builders.NewSyncCheckpointBuilder().WithBlock(block).Build(),
	)
	assert.NoError(t, err)
}

func (suite *WhenAdvancingSyncCheckpointTestingSuite) assertCheckpointAt(t *testing.T, block uint64) {
	checkpoint, err := suite.sut.Get(context.Background())
	assert.NoError(t, err)
	if assert.NotNil(t, checkpoint) {
		assert.Equal(t, block, checkpoint.Block)
	}
}

func TestWhenAdvancingSyncCheckpoint(t *testing.T) {
	t.Parallel()

	t.Run("Given sync checkpoint does not exist", func(t *testing.T) {
		t.Parallel()

		t.Run("Should create it at the block", func(t *testing.T) {
			t.Parallel()
			suite := WhenAdvancingSyncCheckpointBeforeEach(t)
			defer WhenAdvancingSyncCheckpointAfterEach(suite)

			advanced, err := suite.sut.Advance(context.Background(), 42)

			assert.NoError(t, err)
			assert.True(t, advanced)
			suite.assertCheckpointAt(t, 42)
		})
	})

	t.Run("Given a sync checkpoint before the block", func(t *testing.T) {
		t.Parallel()

		t.Run("Should move it to the block", func(t *testing.T) {
			t.Parallel()
			suite := WhenAdvancingSyncCheckpointBeforeEach(t)
			defer WhenAdvancingSyncCheckpointAfterEach(suite)
			suite.saveCheckpoint(t, 41)

			advanced, err := suite.sut.Advance(context.Background(), 42)

			assert.NoError(t, err)
			assert.True(t, advanced)
			suite.assertCheckpointAt(t, 42)
		})
	})

	t.Run("Given a sync checkpoint at the block", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report it as not moved", func(t *testing.T) {
			t.Parallel()
			suite := WhenAdvancingSyncCheckpointBeforeEach(t)
			defer WhenAdvancingSyncCheckpointAfterEach(suite)
			suite.saveCheckpoint(t, 42)

			advanced, err := suite.sut.Advance(context.Background(), 42)

			assert.NoError(t, err)
			assert.False(t, advanced)
		})
	})

	t.Run("Given a sync checkpoint past the block", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not move it back", func(t *testing.T) {
			t.Parallel()
			suite := WhenAdvancingSyncCheckpointBeforeEach(t)
			defer WhenAdvancingSyncCheckpointAfterEach(suite)
			suite.saveCheckpoint(t, 43)

			advanced, err := suite.sut.Advance(context.Background(), 42)

			assert.NoError(t, err)
			assert.False(t, advanced)
			suite.assertCheckpointAt(t, 43)
		})
	})
}
