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

type WhenUpdatingSlackConversationsChannelIdTestingSuite struct {
	dbName   string
	dbClient *runtime_db.DatabaseClient

	sut *repositories.SlackConversationRepository
}

func WhenUpdatingSlackConversationsChannelIdBeforeEach(
	t *testing.T,
) *WhenUpdatingSlackConversationsChannelIdTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	return &WhenUpdatingSlackConversationsChannelIdTestingSuite{
		sut: repositories.NewSlackConversationRepository(dbClient),

		dbName:   dbName,
		dbClient: dbClient,
	}
}

func WhenUpdatingSlackConversationsChannelIdAfterEach(suite *WhenUpdatingSlackConversationsChannelIdTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(suite.dbName)
}

func TestWhenUpdatingSlackConversationsChannelId(t *testing.T) {
	t.Parallel()

	t.Run("Given rows of the channel and of another one", func(t *testing.T) {
		t.Parallel()

		t.Run("Should move only the rows of the channel", func(t *testing.T) {
			t.Parallel()

			suite := WhenUpdatingSlackConversationsChannelIdBeforeEach(t)
			defer WhenUpdatingSlackConversationsChannelIdAfterEach(suite)

			moved := &models.SlackConversation{
				SlackChannelId:       "C-old",
				SlackThreadTs:        "1.0",
				BrokerConversationID: uuid.New(),
			}
			other := &models.SlackConversation{
				SlackChannelId:       "C-other",
				SlackThreadTs:        "1.0",
				BrokerConversationID: uuid.New(),
			}
			require.NoError(t, suite.dbClient.GetDB(context.Background()).Create(moved).Error)
			require.NoError(t, suite.dbClient.GetDB(context.Background()).Create(other).Error)

			err := suite.sut.UpdateChannelId(context.Background(), "C-old", "C-new")

			require.NoError(t, err)
			var stored []models.SlackConversation
			require.NoError(t, suite.dbClient.GetDB(context.Background()).Order("slack_channel_id").Find(&stored).Error)
			require.Len(t, stored, 2)
			assert.Equal(t, "C-new", stored[0].SlackChannelId)
			assert.Equal(t, moved.BrokerConversationID, stored[0].BrokerConversationID)
			assert.Equal(t, "C-other", stored[1].SlackChannelId)
		})
	})
}
