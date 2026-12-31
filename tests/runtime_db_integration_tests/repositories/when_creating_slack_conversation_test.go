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

type WhenCreatingSlackConversationTestingSuite struct {
	sut *repositories.SlackConversationRepository

	dbName   string
	dbClient *runtime_db.DatabaseClient
}

func WhenCreatingSlackConversationBeforeEach(t *testing.T) *WhenCreatingSlackConversationTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	return &WhenCreatingSlackConversationTestingSuite{
		sut:      repositories.NewSlackConversationRepository(dbClient),
		dbName:   dbName,
		dbClient: dbClient,
	}
}

func WhenCreatingSlackConversationAfterEach(s *WhenCreatingSlackConversationTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(s.dbName)
}

func TestWhenCreatingSlackConversation(t *testing.T) {
	t.Parallel()

	t.Run("Given the slack conversation link already exists", func(t *testing.T) {
		t.Parallel()

		t.Run("Should fail and keep the first link", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingSlackConversationBeforeEach(t)
			defer WhenCreatingSlackConversationAfterEach(suite)
			first := &models.SlackConversation{
				SlackChannelId:       "C123",
				SlackThreadTs:        "1728391823.001200",
				BrokerConversationID: uuid.New(),
			}
			_, err := suite.sut.Create(context.Background(), first)
			require.NoError(t, err)

			_, err = suite.sut.Create(
				context.Background(),
				&models.SlackConversation{
					SlackChannelId:       "C123",
					SlackThreadTs:        "1728391823.001200",
					BrokerConversationID: uuid.New(),
				},
			)

			assert.ErrorContains(t, err, "duplicate key value violates unique constraint")
			stored, err := suite.sut.GetBySlackIds(context.Background(), "C123", "1728391823.001200")
			require.NoError(t, err)
			assert.Equal(t, first.BrokerConversationID, stored.BrokerConversationID)
		})
	})

	t.Run("Given the slack conversation link does not exist", func(t *testing.T) {
		t.Parallel()

		t.Run("Should persist the link", func(t *testing.T) {
			t.Parallel()

			suite := WhenCreatingSlackConversationBeforeEach(t)
			defer WhenCreatingSlackConversationAfterEach(suite)

			entity := &models.SlackConversation{
				SlackChannelId:       "C123",
				SlackThreadTs:        "1728391823.001200",
				BrokerConversationID: uuid.New(),
				CreatedAt:            time.Now(),
			}

			_, err := suite.sut.Create(context.Background(), entity)

			assert.NoError(t, err)
		})
	})
}
