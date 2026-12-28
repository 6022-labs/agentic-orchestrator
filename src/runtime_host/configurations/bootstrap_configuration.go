package configurations

import (
	"context"

	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_db"
	"go.uber.org/dig"
	"go.uber.org/zap"
)

type startupTasksParams struct {
	dig.In

	StartupTasks []runtime_common_interfaces.StartupTaskInterface `group:"startup_tasks"`
}

// ConfigureBootstrap runs what must succeed before the host listens.
func ConfigureBootstrap(container *dig.Container) {
	err := container.Invoke(func(databaseClient *runtime_db.DatabaseClient, logger *zap.Logger) {
		if err := databaseClient.Migrate(); err != nil {
			logger.Fatal("Failed to migrate database", zap.Error(err))
		}
	})
	if err != nil {
		panic(err)
	}

	err = container.Invoke(func(params startupTasksParams) error {
		for _, startupTask := range params.StartupTasks {
			if err := startupTask.Run(context.Background()); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
}
