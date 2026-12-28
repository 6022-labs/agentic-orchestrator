package services_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/services"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/settings"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/model_builders"
	db_metrics_mocks "github.com/6022-labs/agentic-orchestrator/tests/runtime_db_mocks/metrics_mocks/interfaces_mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

// newMigratedDatabase creates a fresh migrated database and returns its name for teardown plus its client.
func newMigratedDatabase(t *testing.T) (string, *runtime_db.DatabaseClient) {
	dbName, connectionString := container_builders.GetPostgresContainerBuilder().Create()

	migrationFolderPath, err := common_tests.FindMigrationFolderPath()
	if err != nil {
		panic(err)
	}

	dbQueryMetrics := db_metrics_mocks.NewMockDbQueryMetricsInterface(gomock.NewController(t))
	dbQueryMetrics.EXPECT().
		RecordQuery(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	dbClient, err := runtime_db.NewDatabaseClient(
		&settings.DatabaseSettings{Url: connectionString},
		zap.NewNop(),
		&settings.MigrationsSettings{
			MigrationsFolderPath: *migrationFolderPath,
		},
		dbQueryMetrics,
	)
	if err != nil {
		panic(err)
	}
	if err := dbClient.Migrate(); err != nil {
		panic(err)
	}

	return dbName, dbClient
}

type unitOfWorkTestingSuite struct {
	dbName                 string
	sut                    *services.UnitOfWorkFactory
	bridgeId               uuid.UUID
	conversationRepository *repositories.ConversationRepository
}

func newUnitOfWorkTestingSuite(t *testing.T) *unitOfWorkTestingSuite {
	dbName, dbClient := newMigratedDatabase(t)

	bridge, err := repositories.NewBridgeRepository(dbClient).
		Save(context.Background(), model_builders.NewBridgeBuilder().Build())
	require.NoError(t, err)

	return &unitOfWorkTestingSuite{
		dbName:                 dbName,
		sut:                    services.NewUnitOfWorkFactory(dbClient),
		bridgeId:               bridge.ID,
		conversationRepository: repositories.NewConversationRepository(dbClient),
	}
}

func (s *unitOfWorkTestingSuite) close() {
	container_builders.GetPostgresContainerBuilder().DropDatabase(s.dbName)
}

func (s *unitOfWorkTestingSuite) saveConversation(ctx context.Context, t *testing.T) uuid.UUID {
	t.Helper()

	conversation, err := s.conversationRepository.Save(
		ctx,
		model_builders.NewConversationBuilder().WithBridgeID(s.bridgeId).Build(),
	)
	require.NoError(t, err)
	return conversation.ID
}

func (s *unitOfWorkTestingSuite) isStored(t *testing.T, id uuid.UUID) bool {
	t.Helper()

	conversation, err := s.conversationRepository.GetById(context.Background(), id)
	require.NoError(t, err)
	return conversation != nil
}
