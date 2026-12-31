package repositories_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type WhenCreatingMissingSlackUserTestingSuite struct {
	dbName   string
	dbClient *runtime_db.DatabaseClient

	sut *repositories.SlackUserRepository
}

func WhenCreatingMissingSlackUserBeforeEach(t *testing.T) *WhenCreatingMissingSlackUserTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	return &WhenCreatingMissingSlackUserTestingSuite{
		sut: repositories.NewSlackUserRepository(dbClient),

		dbName:   dbName,
		dbClient: dbClient,
	}
}

func WhenCreatingMissingSlackUserAfterEach(suite *WhenCreatingMissingSlackUserTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(suite.dbName)
}

func TestWhenCreatingMissingSlackUser(t *testing.T) {
	t.Parallel()

	t.Run("Given slack user does not exist", func(t *testing.T) {
		t.Parallel()

		t.Run("Should create it", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingMissingSlackUserBeforeEach(t)
			defer WhenCreatingMissingSlackUserAfterEach(suite)

			slackUser := model_builders.NewSlackUserBuilder().Build()

			err := suite.sut.CreateIfMissing(context.Background(), slackUser)

			require.NoError(t, err)
			stored, err := suite.sut.GetById(context.Background(), slackUser.Id)
			require.NoError(t, err)
			assert.Equal(t, slackUser, stored)
		})
	})

	t.Run("Given slack user exists for this id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should leave it untouched", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingMissingSlackUserBeforeEach(t)
			defer WhenCreatingMissingSlackUserAfterEach(suite)

			slackUser := model_builders.NewSlackUserBuilder().WithName("stored").Build()
			_, err := suite.sut.Save(context.Background(), slackUser)
			require.NoError(t, err)

			err = suite.sut.CreateIfMissing(
				context.Background(),
				model_builders.NewSlackUserBuilder().WithId(slackUser.Id).WithName("other").Build(),
			)

			require.NoError(t, err)
			stored, err := suite.sut.GetById(context.Background(), slackUser.Id)
			require.NoError(t, err)
			assert.Equal(t, slackUser, stored)
		})
	})
}
