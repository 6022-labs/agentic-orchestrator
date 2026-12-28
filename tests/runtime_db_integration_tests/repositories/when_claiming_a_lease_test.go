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

type WhenClaimingALeaseTestingSuite struct {
	dbName   string
	dbClient *runtime_db.DatabaseClient

	sut *repositories.LeaseRepository
}

func WhenClaimingALeaseBeforeEach(t *testing.T) *WhenClaimingALeaseTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	return &WhenClaimingALeaseTestingSuite{
		dbName:   dbName,
		dbClient: dbClient,
		sut:      repositories.NewLeaseRepository(dbClient),
	}
}

func WhenClaimingALeaseAfterEach(suite *WhenClaimingALeaseTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(suite.dbName)
}

func (s *WhenClaimingALeaseTestingSuite) leaseOf(t *testing.T, name string) *models.Lease {
	lease := new(models.Lease)
	require.NoError(t, s.dbClient.GetDB(context.Background()).First(lease, "name = ?", name).Error)
	return lease
}

func TestWhenClaimingALease(t *testing.T) {
	t.Parallel()

	t.Run("Given the context is cancelled", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		t.Run("Should return the context error", func(t *testing.T) {
			t.Parallel()

			suite := WhenClaimingALeaseBeforeEach(t)
			defer WhenClaimingALeaseAfterEach(suite)

			_, err := suite.sut.Claim(ctx, uuid.NewString(), uuid.NewString(), time.Minute)

			assert.ErrorIs(t, err, context.Canceled)
		})
	})

	t.Run("Given the lease is free", func(t *testing.T) {
		t.Parallel()

		t.Run("Should claim it", func(t *testing.T) {
			t.Parallel()

			suite := WhenClaimingALeaseBeforeEach(t)
			defer WhenClaimingALeaseAfterEach(suite)
			name := uuid.NewString()
			holderId := uuid.NewString()

			claimed, err := suite.sut.Claim(context.Background(), name, holderId, time.Minute)

			assert.NoError(t, err)
			assert.True(t, claimed)
			assert.Equal(t, holderId, suite.leaseOf(t, name).HolderID)
		})
	})

	t.Run("Given another holder has the lease", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse the claim", func(t *testing.T) {
			t.Parallel()

			suite := WhenClaimingALeaseBeforeEach(t)
			defer WhenClaimingALeaseAfterEach(suite)
			name := uuid.NewString()
			holderId := uuid.NewString()
			_, err := suite.sut.Claim(context.Background(), name, holderId, time.Minute)
			require.NoError(t, err)

			claimed, err := suite.sut.Claim(context.Background(), name, uuid.NewString(), time.Minute)

			assert.NoError(t, err)
			assert.False(t, claimed)
			assert.Equal(t, holderId, suite.leaseOf(t, name).HolderID)
		})
	})

	t.Run("Given the holder claims its own lease again", func(t *testing.T) {
		t.Parallel()

		t.Run("Should extend the lease", func(t *testing.T) {
			t.Parallel()

			suite := WhenClaimingALeaseBeforeEach(t)
			defer WhenClaimingALeaseAfterEach(suite)
			name := uuid.NewString()
			holderId := uuid.NewString()
			_, err := suite.sut.Claim(context.Background(), name, holderId, time.Minute)
			require.NoError(t, err)
			firstExpiry := suite.leaseOf(t, name).ExpiresAt

			claimed, err := suite.sut.Claim(context.Background(), name, holderId, time.Hour)

			assert.NoError(t, err)
			assert.True(t, claimed)
			assert.True(t, suite.leaseOf(t, name).ExpiresAt.After(firstExpiry))
		})
	})

	t.Run("Given the lease of another holder expired", func(t *testing.T) {
		t.Parallel()

		t.Run("Should take it over", func(t *testing.T) {
			t.Parallel()

			suite := WhenClaimingALeaseBeforeEach(t)
			defer WhenClaimingALeaseAfterEach(suite)
			name := uuid.NewString()
			_, err := suite.sut.Claim(context.Background(), name, uuid.NewString(), time.Second)
			require.NoError(t, err)
			time.Sleep(1500 * time.Millisecond)
			newHolderId := uuid.NewString()

			claimed, err := suite.sut.Claim(context.Background(), name, newHolderId, time.Minute)

			assert.NoError(t, err)
			assert.True(t, claimed)
			assert.Equal(t, newHolderId, suite.leaseOf(t, name).HolderID)
		})
	})
}
