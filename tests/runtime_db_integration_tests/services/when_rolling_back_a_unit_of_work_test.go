package services_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type WhenRollingBackAUnitOfWorkTestingSuite struct {
	*unitOfWorkTestingSuite
}

func WhenRollingBackAUnitOfWorkBeforeEach(t *testing.T) *WhenRollingBackAUnitOfWorkTestingSuite {
	return &WhenRollingBackAUnitOfWorkTestingSuite{unitOfWorkTestingSuite: newUnitOfWorkTestingSuite(t)}
}

func WhenRollingBackAUnitOfWorkAfterEach(suite *WhenRollingBackAUnitOfWorkTestingSuite) {
	suite.close()
}

func TestWhenRollingBackAUnitOfWork(t *testing.T) {
	t.Parallel()

	t.Run("Given the scope is already closed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should be a no-op", func(t *testing.T) {
			t.Parallel()

			suite := WhenRollingBackAUnitOfWorkBeforeEach(t)
			defer WhenRollingBackAUnitOfWorkAfterEach(suite)

			unitOfWork, err := suite.sut.Start(context.Background())
			require.NoError(t, err)
			id := suite.saveConversation(unitOfWork.Context(), t)
			require.NoError(t, unitOfWork.Commit())

			assert.NoError(t, unitOfWork.Rollback())
			assert.True(t, suite.isStored(t, id))
		})
	})

	t.Run("Given the scope is open", func(t *testing.T) {
		t.Parallel()

		t.Run("Should discard every write made through the scope", func(t *testing.T) {
			t.Parallel()

			suite := WhenRollingBackAUnitOfWorkBeforeEach(t)
			defer WhenRollingBackAUnitOfWorkAfterEach(suite)

			unitOfWork, err := suite.sut.Start(context.Background())
			require.NoError(t, err)
			id := suite.saveConversation(unitOfWork.Context(), t)

			require.NoError(t, unitOfWork.Rollback())

			assert.False(t, suite.isStored(t, id))
		})
	})
}
