package repositories_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/container_builders"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type WhenUpdatingSlackMessagesChannelIdTestingSuite struct {
	dbName   string
	dbClient *runtime_db.DatabaseClient

	sut *repositories.SlackMessageRepository
}

func WhenUpdatingSlackMessagesChannelIdBeforeEach(t *testing.T) *WhenUpdatingSlackMessagesChannelIdTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	return &WhenUpdatingSlackMessagesChannelIdTestingSuite{
		sut: repositories.NewSlackMessageRepository(dbClient),

		dbName:   dbName,
		dbClient: dbClient,
	}
}

func WhenUpdatingSlackMessagesChannelIdAfterEach(suite *WhenUpdatingSlackMessagesChannelIdTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(suite.dbName)
}

func TestWhenUpdatingSlackMessagesChannelId(t *testing.T) {
	t.Parallel()

	t.Run("Given rows of the channel and of another one", func(t *testing.T) {
		t.Parallel()

		t.Run("Should move only the rows of the channel", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingSlackMessagesChannelIdBeforeEach(t)
			defer WhenUpdatingSlackMessagesChannelIdAfterEach(suite)

			moved := &models.SlackMessage{SlackChannelId: "C-old", SlackMessageTs: "1.0", BrokerMessageID: uuid.New()}
			other := &models.SlackMessage{SlackChannelId: "C-other", SlackMessageTs: "1.0", BrokerMessageID: uuid.New()}
			require.NoError(t, suite.dbClient.GetDB(context.Background()).Create(moved).Error)
			require.NoError(t, suite.dbClient.GetDB(context.Background()).Create(other).Error)

			err := suite.sut.UpdateChannelId(context.Background(), "C-old", "C-new")

			require.NoError(t, err)
			var stored []models.SlackMessage
			require.NoError(t, suite.dbClient.GetDB(context.Background()).Order("slack_channel_id").Find(&stored).Error)
			require.Len(t, stored, 2)
			assert.Equal(t, "C-new", stored[0].SlackChannelId)
			assert.Equal(t, moved.BrokerMessageID, stored[0].BrokerMessageID)
			assert.Equal(t, "C-other", stored[1].SlackChannelId)
		})
	})
}
