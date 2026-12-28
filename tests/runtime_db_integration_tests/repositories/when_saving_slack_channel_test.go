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

type WhenSavingSlackChannelTestingSuite struct {
	dbName string

	dbClient *runtime_db.DatabaseClient
	sut      *repositories.SlackChannelRepository
}

func WhenSavingSlackChannelBeforeEach(t *testing.T) *WhenSavingSlackChannelTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	sut := repositories.NewSlackChannelRepository(dbClient)

	return &WhenSavingSlackChannelTestingSuite{
		sut:    sut,
		dbName: dbName,

		dbClient: dbClient,
	}
}

func WhenSavingSlackChannelAfterEach(suite *WhenSavingSlackChannelTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(suite.dbName)
}

func TestWhenSavingSlackChannel(t *testing.T) {
	t.Parallel()

	t.Run("Given entity does not exist", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return created entity", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingSlackChannelBeforeEach(t)
			defer WhenSavingSlackChannelAfterEach(suite)

			entityToCreate := model_builders.NewSlackChannelBuilder().Build()
			createdEntity, err := suite.sut.Save(context.Background(), entityToCreate)

			assert.Nil(t, err)
			assert.Equal(t, entityToCreate, createdEntity)
		})

		t.Run("Should store entity in database", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingSlackChannelBeforeEach(t)
			defer WhenSavingSlackChannelAfterEach(suite)

			entityToCreate := model_builders.NewSlackChannelBuilder().Build()
			createdEntity, _ := suite.sut.Save(context.Background(), entityToCreate)

			suite.dbClient.GetDB(context.Background()).First(entityToCreate, "id = ?", createdEntity.Id)

			assert.Equal(t, entityToCreate, createdEntity)
			assert.NotEqual(t, uuid.Nil, createdEntity.Id)
		})
	})

	t.Run("Given entity exists", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return updated entity", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingSlackChannelBeforeEach(t)
			defer WhenSavingSlackChannelAfterEach(suite)

			entityToCreate := model_builders.NewSlackChannelBuilder().Build()
			createdEntity, _ := suite.sut.Save(context.Background(), entityToCreate)

			entityToUpdate := model_builders.NewSlackChannelBuilder().WithId(createdEntity.Id).Build()
			updatedEntity, err := suite.sut.Save(context.Background(), entityToUpdate)

			assert.Nil(t, err)
			assert.Equal(t, entityToUpdate, updatedEntity)
		})

		t.Run("Should update entity in database", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingSlackChannelBeforeEach(t)
			defer WhenSavingSlackChannelAfterEach(suite)

			entityToCreate := model_builders.NewSlackChannelBuilder().Build()
			createdEntity, _ := suite.sut.Save(context.Background(), entityToCreate)

			entityToUpdate := model_builders.NewSlackChannelBuilder().WithId(createdEntity.Id).Build()
			suite.sut.Save(context.Background(), entityToUpdate)

			suite.dbClient.GetDB(context.Background()).First(entityToCreate, "id = ?", createdEntity.Id)

			assert.Equal(t, entityToCreate.Id, entityToUpdate.Id)
			assert.Equal(t, entityToCreate.Name, entityToUpdate.Name)
			assert.Equal(t, entityToCreate.Agents, entityToUpdate.Agents)
			assert.Equal(t, entityToCreate.Description, entityToUpdate.Description)
		})
	})
}
