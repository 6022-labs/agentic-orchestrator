package factories

import (
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_db/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db/settings"
	"go.uber.org/zap"
)

type DatabaseClientFactory struct {
	logger             *zap.Logger
	dbQueryMetrics     metrics_interfaces.DbQueryMetricsInterface
	migrationsSettings *settings.MigrationsSettings
	databaseSettings   *settings.DatabaseSettings
}

func NewDatabaseClientFactory(
	logger *zap.Logger,
	dbQueryMetrics metrics_interfaces.DbQueryMetricsInterface,
	migrationsSettings *settings.MigrationsSettings,
	databaseSettings *settings.DatabaseSettings,
) *DatabaseClientFactory {
	return &DatabaseClientFactory{
		logger:             logger,
		dbQueryMetrics:     dbQueryMetrics,
		migrationsSettings: migrationsSettings,
		databaseSettings:   databaseSettings,
	}
}

func (factory *DatabaseClientFactory) CreateDatabaseClient() (*runtime_db.DatabaseClient, error) {
	return runtime_db.NewDatabaseClient(
		factory.databaseSettings,
		factory.logger,
		factory.migrationsSettings,
		factory.dbQueryMetrics,
	)
}
