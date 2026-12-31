package repositories_test

import (
	"context"
	"testing"

	runtime_common_repositories "github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/repositories"
	db_services "github.com/6022-labs/agentic-orchestrator/src/runtime_db/services"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type WhenLockingConversationTestingSuite struct {
	dbName   string
	dbClient *runtime_db.DatabaseClient

	sut *repositories.ConversationRepository
}

func WhenLockingConversationBeforeEach(t *testing.T) *WhenLockingConversationTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	return &WhenLockingConversationTestingSuite{
		sut: repositories.NewConversationRepository(dbClient),

		dbName:   dbName,
		dbClient: dbClient,
	}
}

func WhenLockingConversationAfterEach(suite *WhenLockingConversationTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(suite.dbName)
}

func TestWhenLockingConversation(t *testing.T) {
	t.Parallel()

	t.Run("Given a unit of work read it to lock", func(t *testing.T) {
		t.Parallel()

		t.Run("Should hold the row until the unit of work ends", func(t *testing.T) {
			t.Parallel()

			suite := WhenLockingConversationBeforeEach(t)
			defer WhenLockingConversationAfterEach(suite)

			bridge := model_builders.NewBridgeBuilder().Build()
			_, err := repositories.NewBridgeRepository(suite.dbClient).Save(context.Background(), bridge)
			require.NoError(t, err)
			entity := model_builders.NewConversationBuilder().WithBridgeID(bridge.ID).Build()
			_, err = suite.sut.Save(context.Background(), entity)
			require.NoError(t, err)
			unitOfWorkFactory := db_services.NewUnitOfWorkFactory(suite.dbClient)
			unitOfWork, err := unitOfWorkFactory.Start(context.Background())
			require.NoError(t, err)
			defer func() { _ = unitOfWork.Rollback() }()
			_, err = suite.sut.GetById(unitOfWork.Context(), entity.ID, runtime_common_repositories.ToLock)
			require.NoError(t, err)

			var free []string
			err = suite.dbClient.GetDB(context.Background()).
				Raw("SELECT id FROM conversations FOR KEY SHARE SKIP LOCKED").
				Scan(&free).
				Error

			require.NoError(t, err)
			assert.Empty(t, free)
		})
	})
}
