package repositories_test

import (
	"context"

	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
)

type WhenGettingSlackAgentByCollectionAddressAndCollectionTokenIdTestingSuite struct {
	dbName   string
	dbClient *runtime_db.DatabaseClient

	sut *repositories.SlackAgentRepository
}

func WhenGettingSlackAgentByCollectionAddressAndCollectionTokenIdBeforeEach(
	t *testing.T,
) *WhenGettingSlackAgentByCollectionAddressAndCollectionTokenIdTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	sut := repositories.NewSlackAgentRepository(dbClient)

	return &WhenGettingSlackAgentByCollectionAddressAndCollectionTokenIdTestingSuite{
		dbName:   dbName,
		dbClient: dbClient,
		sut:      sut,
	}
}

func WhenGettingSlackAgentByCollectionAddressAndCollectionTokenIdAfterEach(
	suite *WhenGettingSlackAgentByCollectionAddressAndCollectionTokenIdTestingSuite,
) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(suite.dbName)
}

func TestWhenGettingSlackAgentByCollectionAddressAndCollectionTokenId(t *testing.T) {
	t.Parallel()

	t.Run("Given agent does not exist", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingSlackAgentByCollectionAddressAndCollectionTokenIdBeforeEach(t)
			defer WhenGettingSlackAgentByCollectionAddressAndCollectionTokenIdAfterEach(suite)

			collectionAddress := common_tests.RandomEthAddress().Hex()
			collectionTokenId := uint64(12345)

			agent, err := suite.sut.GetByCollectionAddressAndCollectionTokenId(
				context.Background(),
				collectionAddress,
				collectionTokenId,
			)

			assert.NoError(t, err)
			assert.Nil(t, agent)
		})
	})

	t.Run("Given agent exists for address but not tokenId", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingSlackAgentByCollectionAddressAndCollectionTokenIdBeforeEach(t)
			defer WhenGettingSlackAgentByCollectionAddressAndCollectionTokenIdAfterEach(suite)

			collectionAddress := common_tests.RandomEthAddress().Hex()
			collectionTokenId := uint64(111)

			agentModel := model_builders.NewSlackAgentBuilder().
				WithCollectionAddress(collectionAddress).
				WithCollectionTokenId(collectionTokenId).
				Build()
			suite.sut.Save(context.Background(), agentModel)

			agent, err := suite.sut.GetByCollectionAddressAndCollectionTokenId(
				context.Background(),
				collectionAddress,
				collectionTokenId+1,
			)
			assert.NoError(t, err)
			assert.Nil(t, agent)
		})
	})

	t.Run("Given agent exists for tokenId but not address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nil", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingSlackAgentByCollectionAddressAndCollectionTokenIdBeforeEach(t)
			defer WhenGettingSlackAgentByCollectionAddressAndCollectionTokenIdAfterEach(suite)

			collectionAddress := common_tests.RandomEthAddress().Hex()
			collectionTokenId := uint64(222)

			agentModel := model_builders.NewSlackAgentBuilder().
				WithCollectionAddress(collectionAddress).
				WithCollectionTokenId(collectionTokenId).
				Build()
			suite.sut.Save(context.Background(), agentModel)

			agent, err := suite.sut.GetByCollectionAddressAndCollectionTokenId(context.Background(),
				"non-existing-address",
				collectionTokenId,
			)
			assert.NoError(t, err)
			assert.Nil(t, agent)
		})
	})

	t.Run("Given agent exists for address and tokenId", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return agent", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingSlackAgentByCollectionAddressAndCollectionTokenIdBeforeEach(t)
			defer WhenGettingSlackAgentByCollectionAddressAndCollectionTokenIdAfterEach(suite)

			address := common_tests.RandomEthAddress().Hex()
			tokenId := uint64(444)

			agentModel := model_builders.NewSlackAgentBuilder().
				WithCollectionAddress(address).
				WithCollectionTokenId(tokenId).
				Build()
			suite.sut.Save(context.Background(), agentModel)

			agent, err := suite.sut.GetByCollectionAddressAndCollectionTokenId(context.Background(), address, tokenId)
			assert.Nil(t, err)
			assert.NotNil(t, agent)
			assert.Equal(t, address, agent.CollectionAddress)
			assert.Equal(t, tokenId, agent.CollectionTokenId)
		})
	})
}
