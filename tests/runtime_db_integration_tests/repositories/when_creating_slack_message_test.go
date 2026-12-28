package repositories_test

import (
	"context"

	"testing"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/container_builders"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type WhenCreatingSlackMessageTestingSuite struct {
	sut *repositories.SlackMessageRepository

	dbName   string
	dbClient *runtime_db.DatabaseClient
}

func WhenCreatingSlackMessageBeforeEach(t *testing.T) *WhenCreatingSlackMessageTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	return &WhenCreatingSlackMessageTestingSuite{
		sut:      repositories.NewSlackMessageRepository(dbClient),
		dbName:   dbName,
		dbClient: dbClient,
	}
}

func WhenCreatingSlackMessageAfterEach(s *WhenCreatingSlackMessageTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(s.dbName)
}

func TestWhenCreatingSlackMessage(t *testing.T) {
	t.Parallel()

	t.Run("Given the slack message link already exists", func(t *testing.T) {
		t.Parallel()

		t.Run("Should fail and keep the first link", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingSlackMessageBeforeEach(t)
			defer WhenCreatingSlackMessageAfterEach(suite)
			first := &models.SlackMessage{
				SlackChannelId:  "C123",
				SlackMessageTs:  "1728391823.001200",
				BrokerMessageID: uuid.New(),
			}
			_, err := suite.sut.Create(context.Background(), first)
			require.NoError(t, err)

			_, err = suite.sut.Create(
				context.Background(),
				&models.SlackMessage{
					SlackChannelId:  "C123",
					SlackMessageTs:  "1728391823.001200",
					BrokerMessageID: uuid.New(),
				},
			)

			assert.ErrorContains(t, err, "duplicate key value violates unique constraint")
			stored, err := suite.sut.GetBySlackIds(context.Background(), "C123", "1728391823.001200")
			require.NoError(t, err)
			assert.Equal(t, first.BrokerMessageID, stored.BrokerMessageID)
		})
	})

	t.Run("Given the slack message link does not exist", func(t *testing.T) {
		t.Parallel()

		t.Run("Should persist the link", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingSlackMessageBeforeEach(t)
			defer WhenCreatingSlackMessageAfterEach(suite)

			entity := &models.SlackMessage{
				SlackChannelId:  "C123",
				SlackMessageTs:  "1728391823.001200",
				BrokerMessageID: uuid.New(),
				CreatedAt:       time.Now(),
			}

			_, err := suite.sut.Create(context.Background(), entity)

			assert.NoError(t, err)
		})
	})
}
