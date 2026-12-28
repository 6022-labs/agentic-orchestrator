package repositories_test

import (
	"context"

	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type WhenGettingAgentByIdTestingSuite struct {
	dbName string

	dbClient *runtime_db.DatabaseClient
	sut      *repositories.AgentRepository
}

func WhenGettingAgentByIdBeforeEach(t *testing.T) *WhenGettingAgentByIdTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	sut := repositories.NewAgentRepository(dbClient)

	return &WhenGettingAgentByIdTestingSuite{
		sut:    sut,
		dbName: dbName,

		dbClient: dbClient,
	}
}

func WhenGettingAgentByIdAfterEach(suite *WhenGettingAgentByIdTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(suite.dbName)
}

func TestWhenGettingAgentById(t *testing.T) {
	t.Parallel()

	t.Run("Given the agent exists", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the agent", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentByIdBeforeEach(t)
			defer WhenGettingAgentByIdAfterEach(suite)

			entity := model_builders.NewAgentBuilder().Build()
			createdEntity, _ := suite.sut.Save(context.Background(), entity)

			fetchedEntity, err := suite.sut.GetById(context.Background(), createdEntity.ID)

			assert.Nil(t, err)
			assert.Equal(t, createdEntity.ID, fetchedEntity.ID)
			assert.Equal(t, createdEntity.Name, fetchedEntity.Name)
		})
	})

	t.Run("Given the agent does not exist", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil without error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingAgentByIdBeforeEach(t)
			defer WhenGettingAgentByIdAfterEach(suite)

			nonExistentID := uuid.New()
			fetchedAgent, err := suite.sut.GetById(context.Background(), nonExistentID)

			assert.Nil(t, err)
			assert.Nil(t, fetchedAgent)
		})
	})
}
