package repositories_test

import (
	"context"
	"testing"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/runtime_common/models"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/container_builders"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type WhenReleasingALeaseTestingSuite struct {
	dbName   string
	dbClient *runtime_db.DatabaseClient

	sut *repositories.LeaseRepository
}

func WhenReleasingALeaseBeforeEach(t *testing.T) *WhenReleasingALeaseTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	return &WhenReleasingALeaseTestingSuite{
		dbName:   dbName,
		dbClient: dbClient,
		sut:      repositories.NewLeaseRepository(dbClient),
	}
}

func WhenReleasingALeaseAfterEach(suite *WhenReleasingALeaseTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(suite.dbName)
}

func (s *WhenReleasingALeaseTestingSuite) countLeases(t *testing.T, name string) int64 {
	var count int64
	require.NoError(
		t,
		s.dbClient.GetDB(context.Background()).Model(&models.Lease{}).Where("name = ?", name).Count(&count).Error,
	)
	return count
}

func TestWhenReleasingALease(t *testing.T) {
	t.Parallel()

	t.Run("Given the holder releases its lease", func(t *testing.T) {
		t.Parallel()

		t.Run("Should free the lease", func(t *testing.T) {
			t.Parallel()

			suite := WhenReleasingALeaseBeforeEach(t)
			defer WhenReleasingALeaseAfterEach(suite)
			name := uuid.NewString()
			holderId := uuid.NewString()
			_, err := suite.sut.Claim(context.Background(), name, holderId, time.Minute)
			require.NoError(t, err)

			err = suite.sut.Release(context.Background(), name, holderId)

			assert.NoError(t, err)
			assert.Zero(t, suite.countLeases(t, name))
		})
	})

	t.Run("Given the holder has another lease", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep the other lease", func(t *testing.T) {
			t.Parallel()

			suite := WhenReleasingALeaseBeforeEach(t)
			defer WhenReleasingALeaseAfterEach(suite)
			name, otherName, holderId := uuid.NewString(), uuid.NewString(), uuid.NewString()
			_, err := suite.sut.Claim(context.Background(), name, holderId, time.Minute)
			require.NoError(t, err)
			_, err = suite.sut.Claim(context.Background(), otherName, holderId, time.Minute)
			require.NoError(t, err)

			err = suite.sut.Release(context.Background(), name, holderId)

			assert.NoError(t, err)
			assert.Equal(t, int64(1), suite.countLeases(t, otherName))
		})
	})

	t.Run("Given another holder releases the lease", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep the lease", func(t *testing.T) {
			t.Parallel()

			suite := WhenReleasingALeaseBeforeEach(t)
			defer WhenReleasingALeaseAfterEach(suite)
			name := uuid.NewString()
			_, err := suite.sut.Claim(context.Background(), name, uuid.NewString(), time.Minute)
			require.NoError(t, err)

			err = suite.sut.Release(context.Background(), name, uuid.NewString())

			assert.NoError(t, err)
			assert.Equal(t, int64(1), suite.countLeases(t, name))
		})
	})
}
