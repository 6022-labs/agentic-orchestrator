package services_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type WhenStartingAUnitOfWorkTestingSuite struct {
	*unitOfWorkTestingSuite
}

func WhenStartingAUnitOfWorkBeforeEach(t *testing.T) *WhenStartingAUnitOfWorkTestingSuite {
	return &WhenStartingAUnitOfWorkTestingSuite{unitOfWorkTestingSuite: newUnitOfWorkTestingSuite(t)}
}

func WhenStartingAUnitOfWorkAfterEach(suite *WhenStartingAUnitOfWorkTestingSuite) {
	suite.close()
}

func TestWhenStartingAUnitOfWork(t *testing.T) {
	t.Parallel()

	t.Run("Given a scope is already in flight", func(t *testing.T) {
		t.Parallel()

		t.Run("Should join the outer scope", func(t *testing.T) {
			t.Parallel()

			suite := WhenStartingAUnitOfWorkBeforeEach(t)
			defer WhenStartingAUnitOfWorkAfterEach(suite)

			outer, err := suite.sut.Start(context.Background())
			require.NoError(t, err)
			inner, err := suite.sut.Start(outer.Context())
			require.NoError(t, err)
			id := suite.saveConversation(inner.Context(), t)
			require.NoError(t, inner.Commit())
			require.NoError(t, inner.Rollback())

			require.NoError(t, outer.Commit())

			assert.True(t, suite.isStored(t, id))
		})
	})

	t.Run("Given the context carries a scope that already ended", func(t *testing.T) {
		t.Parallel()

		t.Run("Should open a new scope", func(t *testing.T) {
			t.Parallel()

			suite := WhenStartingAUnitOfWorkBeforeEach(t)
			defer WhenStartingAUnitOfWorkAfterEach(suite)

			ended, err := suite.sut.Start(context.Background())
			require.NoError(t, err)
			require.NoError(t, ended.Commit())

			fresh, err := suite.sut.Start(ended.Context())
			require.NoError(t, err)
			id := suite.saveConversation(fresh.Context(), t)
			require.NoError(t, fresh.Commit())

			assert.True(t, suite.isStored(t, id))
		})
	})

	t.Run("Given no scope is in flight", func(t *testing.T) {
		t.Parallel()

		t.Run("Should open a scope repositories write through", func(t *testing.T) {
			t.Parallel()

			suite := WhenStartingAUnitOfWorkBeforeEach(t)
			defer WhenStartingAUnitOfWorkAfterEach(suite)

			unitOfWork, err := suite.sut.Start(context.Background())
			require.NoError(t, err)
			defer func() { _ = unitOfWork.Rollback() }()
			id := suite.saveConversation(unitOfWork.Context(), t)

			assert.False(t, suite.isStored(t, id))
		})
	})
}
