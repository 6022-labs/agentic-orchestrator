package services_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type WhenCommittingAUnitOfWorkTestingSuite struct {
	*unitOfWorkTestingSuite
}

func WhenCommittingAUnitOfWorkBeforeEach(t *testing.T) *WhenCommittingAUnitOfWorkTestingSuite {
	return &WhenCommittingAUnitOfWorkTestingSuite{unitOfWorkTestingSuite: newUnitOfWorkTestingSuite(t)}
}

func WhenCommittingAUnitOfWorkAfterEach(suite *WhenCommittingAUnitOfWorkTestingSuite) {
	suite.close()
}

func TestWhenCommittingAUnitOfWork(t *testing.T) {
	t.Parallel()

	t.Run("Given the scope is already closed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should be a no-op", func(t *testing.T) {
			t.Parallel()

			suite := WhenCommittingAUnitOfWorkBeforeEach(t)
			defer WhenCommittingAUnitOfWorkAfterEach(suite)

			unitOfWork, err := suite.sut.Start(context.Background())
			require.NoError(t, err)
			id := suite.saveConversation(unitOfWork.Context(), t)
			require.NoError(t, unitOfWork.Rollback())

			assert.NoError(t, unitOfWork.Commit())
			assert.False(t, suite.isStored(t, id))
		})
	})

	t.Run("Given a joined scope rolled back", func(t *testing.T) {
		t.Parallel()

		t.Run("Should fail and discard every write", func(t *testing.T) {
			t.Parallel()

			suite := WhenCommittingAUnitOfWorkBeforeEach(t)
			defer WhenCommittingAUnitOfWorkAfterEach(suite)

			outer, err := suite.sut.Start(context.Background())
			require.NoError(t, err)
			id := suite.saveConversation(outer.Context(), t)
			inner, err := suite.sut.Start(outer.Context())
			require.NoError(t, err)
			require.NoError(t, inner.Rollback())

			assert.ErrorIs(t, outer.Commit(), interfaces.ErrUnitOfWorkRolledBack)
			assert.False(t, suite.isStored(t, id))
		})
	})

	t.Run("Given only a joined scope committed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep nothing until the outer scope commits", func(t *testing.T) {
			t.Parallel()

			suite := WhenCommittingAUnitOfWorkBeforeEach(t)
			defer WhenCommittingAUnitOfWorkAfterEach(suite)

			outer, err := suite.sut.Start(context.Background())
			require.NoError(t, err)
			inner, err := suite.sut.Start(outer.Context())
			require.NoError(t, err)
			id := suite.saveConversation(inner.Context(), t)
			require.NoError(t, inner.Commit())

			require.NoError(t, outer.Rollback())

			assert.False(t, suite.isStored(t, id))
		})
	})

	t.Run("Given the scope is open", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep every write made through the scope", func(t *testing.T) {
			t.Parallel()

			suite := WhenCommittingAUnitOfWorkBeforeEach(t)
			defer WhenCommittingAUnitOfWorkAfterEach(suite)

			unitOfWork, err := suite.sut.Start(context.Background())
			require.NoError(t, err)
			first := suite.saveConversation(unitOfWork.Context(), t)
			second := suite.saveConversation(unitOfWork.Context(), t)

			require.NoError(t, unitOfWork.Commit())

			assert.True(t, suite.isStored(t, first))
			assert.True(t, suite.isStored(t, second))
		})
	})
}
