package migrations_test

import (
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/migrations/schema"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/settings"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests/container_builders"
	db_metrics_mocks "github.com/6022-labs/agentic-orchestrator/tests/runtime_db_mocks/metrics_mocks/interfaces_mocks"
	"github.com/pressly/goose"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenMigratingMigrationsTestingSuite struct {
	dbName            string
	migrationSettings *settings.MigrationsSettings

	sut *runtime_db.DatabaseClient
}

func WhenMigratingMigrationsBeforeEach(t *testing.T) *WhenMigratingMigrationsTestingSuite {
	dbName, connectionString := container_builders.GetPostgresContainerBuilder().Create()

	migrationFolderPath, err := common_tests.FindMigrationFolderPath()
	if err != nil {
		panic(err)
	}

	migrationsSettings := &settings.MigrationsSettings{
		MigrationsFolderPath: *migrationFolderPath,
	}

	dbQueryMetrics := db_metrics_mocks.NewMockDbQueryMetricsInterface(gomock.NewController(t))
	dbQueryMetrics.EXPECT().
		RecordQuery(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		AnyTimes()

	dbClient, _ := runtime_db.NewDatabaseClient(
		&settings.DatabaseSettings{Url: connectionString},
		zap.NewNop(),
		migrationsSettings,
		dbQueryMetrics,
	)

	return &WhenMigratingMigrationsTestingSuite{
		dbName:            dbName,
		migrationSettings: migrationsSettings,

		sut: dbClient,
	}
}

func WhenMigratingMigrationsAfterEach(suite *WhenMigratingMigrationsTestingSuite) {
	container_builders.GetPostgresContainerBuilder().DropDatabase(suite.dbName)
}

func TestWhenMigratingMigrations(t *testing.T) {
	t.Parallel()

	t.Run("Given migrations are already applied", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not apply migrations again and not return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenMigratingMigrationsBeforeEach(t)
			defer WhenMigratingMigrationsAfterEach(suite)

			err := suite.sut.Migrate()
			assert.NoError(t, err)

			err = suite.sut.Migrate()
			assert.NoError(t, err)
		})
	})

	t.Run("Given migrations are partially applied", func(t *testing.T) {
		t.Parallel()

		t.Run("Should apply the remaining migrations and not return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenMigratingMigrationsBeforeEach(t)
			defer WhenMigratingMigrationsAfterEach(suite)

			err := suite.sut.Migrate()
			assert.NoError(t, err)

			sqlDB, _ := suite.sut.DB.DB()
			if err := goose.SetDialect("postgres"); err != nil {
				t.Fatalf("failed to set goose dialect: %v", err)
			}
			err = goose.Down(sqlDB, suite.migrationSettings.MigrationsFolderPath)
			assert.NoError(t, err)

			err = suite.sut.Migrate()
			assert.NoError(t, err)
		})
	})

	t.Run("Given no migrations are applied", func(t *testing.T) {
		t.Parallel()

		t.Run("Should create every table of the initial migration", func(t *testing.T) {
			t.Parallel()

			suite := WhenMigratingMigrationsBeforeEach(t)
			defer WhenMigratingMigrationsAfterEach(suite)

			require.NoError(t, suite.sut.Migrate())

			var tables []string
			suite.sut.DB.Raw(
				"SELECT table_name FROM information_schema.tables WHERE table_schema = 'public'",
			).Scan(&tables)

			assert.Subset(t, tables, []string{
				"leases",
				"agent_collections",
				"agent_prompt_templates",
				"agents",
				"bridges",
				"sync_checkpoints",
				"slack_messages",
				"slack_conversations",
				"agent_addresses",
				"conversations",
				"participants",
				"conversation_memory_bindings",
				"conversation_messages",
				"conversation_participants",
				"slack_agents",
				"slack_channels",
				"slack_channel_agents",
				"slack_users",
			})
		})

		t.Run("Should create a table for every registered model", func(t *testing.T) {
			t.Parallel()

			suite := WhenMigratingMigrationsBeforeEach(t)
			defer WhenMigratingMigrationsAfterEach(suite)

			require.NoError(t, suite.sut.Migrate())

			for _, model := range schema.Models {
				assert.True(t, suite.sut.DB.Migrator().HasTable(model), "%T has no table", model)
			}
		})

		t.Run("Should apply all migrations and not return an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenMigratingMigrationsBeforeEach(t)
			defer WhenMigratingMigrationsAfterEach(suite)

			err := suite.sut.Migrate()
			assert.NoError(t, err)
		})
	})
}
