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

type WhenUpdatingSlackChannelIdTestingSuite struct {
	dbName   string
	dbClient *runtime_db.DatabaseClient

	sut *repositories.SlackChannelRepository
}

func WhenUpdatingSlackChannelIdBeforeEach(t *testing.T) *WhenUpdatingSlackChannelIdTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	return &WhenUpdatingSlackChannelIdTestingSuite{
		sut: repositories.NewSlackChannelRepository(dbClient),

		dbName:   dbName,
		dbClient: dbClient,
	}
}

func WhenUpdatingSlackChannelIdAfterEach(suite *WhenUpdatingSlackChannelIdTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(suite.dbName)
}

func TestWhenUpdatingSlackChannelId(t *testing.T) {
	t.Parallel()

	t.Run("Given the channel has an agent", func(t *testing.T) {
		t.Parallel()

		t.Run("Should move the channel and keep its agent", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingSlackChannelIdBeforeEach(t)
			defer WhenUpdatingSlackChannelIdAfterEach(suite)

			slackAgent := model_builders.NewSlackAgentBuilder().Build()
			_, err := repositories.NewSlackAgentRepository(suite.dbClient).Save(context.Background(), slackAgent)
			require.NoError(t, err)
			slackChannel := model_builders.NewSlackChannelBuilder().WithId("C-old").Build()
			_, err = suite.sut.Save(context.Background(), slackChannel)
			require.NoError(t, err)
			_, err = suite.sut.AddAgent(context.Background(), slackChannel, slackAgent)
			require.NoError(t, err)

			err = suite.sut.UpdateId(context.Background(), "C-old", "C-new")

			require.NoError(t, err)
			old, err := suite.sut.GetById(context.Background(), "C-old")
			require.NoError(t, err)
			assert.Nil(t, old)
			moved, err := suite.sut.GetById(context.Background(), "C-new")
			require.NoError(t, err)
			require.NotNil(t, moved)
			assert.Len(t, moved.Agents, 1)
		})
	})
}
