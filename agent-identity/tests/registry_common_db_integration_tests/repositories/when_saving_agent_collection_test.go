package repositories_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common/db_clients"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common/models"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_common_db/repositories"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/common_tests"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/tests/common_tests/container_builders"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type WhenSavingAgentCollectionTestingSuite struct {
	dbName   string
	dbClient db_clients.DatabaseClientInterface

	sut *repositories.AgentCollectionRepository
}

func WhenSavingAgentCollectionBeforeEach(t *testing.T) *WhenSavingAgentCollectionTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	return &WhenSavingAgentCollectionTestingSuite{
		dbName:   dbName,
		dbClient: dbClient,
		sut:      repositories.NewAgentCollectionRepository(dbClient),
	}
}

func WhenSavingAgentCollectionAfterEach(suite *WhenSavingAgentCollectionTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(suite.dbName)
}

func TestWhenSavingAgentCollection(t *testing.T) {
	t.Parallel()

	t.Run("Given the collection was already saved", func(t *testing.T) {
		t.Parallel()

		address := common_tests.RandomEthAddress().Hex()

		t.Run("Should keep its creation date", func(t *testing.T) {
			t.Parallel()

			suite := WhenSavingAgentCollectionBeforeEach(t)
			defer WhenSavingAgentCollectionAfterEach(suite)
			_, err := suite.sut.Save(context.Background(), &models.AgentCollection{Address: address, Name: "Team"})
			require.NoError(t, err)
			first, err := suite.sut.GetByAddress(context.Background(), address)
			require.NoError(t, err)

			_, err = suite.sut.Save(context.Background(), &models.AgentCollection{Address: address, Name: "Team"})

			assert.NoError(t, err)
			saved, err := suite.sut.GetByAddress(context.Background(), address)
			assert.NoError(t, err)
			assert.Equal(t, first.CreatedAt, saved.CreatedAt)
		})
	})
}
