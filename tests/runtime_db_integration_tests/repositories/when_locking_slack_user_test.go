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

type WhenLockingSlackUserTestingSuite struct {
	dbName   string
	dbClient *runtime_db.DatabaseClient

	sut *repositories.SlackUserRepository
}

func WhenLockingSlackUserBeforeEach(t *testing.T) *WhenLockingSlackUserTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	return &WhenLockingSlackUserTestingSuite{
		sut: repositories.NewSlackUserRepository(dbClient),

		dbName:   dbName,
		dbClient: dbClient,
	}
}

func WhenLockingSlackUserAfterEach(suite *WhenLockingSlackUserTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(suite.dbName)
}

func TestWhenLockingSlackUser(t *testing.T) {
	t.Parallel()

	t.Run("Given a unit of work read it to lock", func(t *testing.T) {
		t.Parallel()

		t.Run("Should hold the row until the unit of work ends", func(t *testing.T) {
			t.Parallel()

			suite := WhenLockingSlackUserBeforeEach(t)
			defer WhenLockingSlackUserAfterEach(suite)

			entity := model_builders.NewSlackUserBuilder().Build()
			_, err := suite.sut.Save(context.Background(), entity)
			require.NoError(t, err)
			unitOfWorkFactory := db_services.NewUnitOfWorkFactory(suite.dbClient)
			unitOfWork, err := unitOfWorkFactory.Start(context.Background())
			require.NoError(t, err)
			defer func() { _ = unitOfWork.Rollback() }()
			_, err = suite.sut.GetById(unitOfWork.Context(), entity.Id, runtime_common_repositories.ToLock)
			require.NoError(t, err)

			var free []string
			err = suite.dbClient.GetDB(context.Background()).
				Raw("SELECT id FROM slack_users FOR KEY SHARE SKIP LOCKED").
				Scan(&free).
				Error

			require.NoError(t, err)
			assert.Empty(t, free)
		})
	})
}
