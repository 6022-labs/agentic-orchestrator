package configurations

import (
	"context"

	"fmt"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer_listeners"
	"go.uber.org/dig"
	"go.uber.org/zap"
)

type Synchronizer struct {
	logger *zap.Logger

	eventListeners []registry_synchronizer_listeners.EventListenerInterface

	blockFinalizer           interfaces.BlockFinalizerInterface
	blockEventsGapEnqueuer   interfaces.BlockEventsGapEnqueuerInterface
	blockEventsDequeueDaemon interfaces.BlockEventsDequeueDaemonInterface
}

type newSynchronizerParams struct {
	dig.In

	Logger *zap.Logger

	EventListeners []registry_synchronizer_listeners.EventListenerInterface `group:"event_listeners"`

	BlockFinalizer           interfaces.BlockFinalizerInterface
	BlockEventsGapEnqueuer   interfaces.BlockEventsGapEnqueuerInterface
	BlockEventsDequeueDaemon interfaces.BlockEventsDequeueDaemonInterface
}

func NewSynchronizer(
	params newSynchronizerParams,
) *Synchronizer {
	return &Synchronizer{
		logger:                   params.Logger,
		eventListeners:           params.EventListeners,
		blockFinalizer:           params.BlockFinalizer,
		blockEventsGapEnqueuer:   params.BlockEventsGapEnqueuer,
		blockEventsDequeueDaemon: params.BlockEventsDequeueDaemon,
	}
}

func (app *Synchronizer) Start(ctx context.Context) error {
	for _, listener := range app.eventListeners {
		if err := listener.SubscribeAll(ctx); err != nil {
			return fmt.Errorf("failed to subscribe listener: %w", err)
		}

		go func(listener registry_synchronizer_listeners.EventListenerInterface) {
			if err := listener.Listen(ctx); err != nil {
				app.logger.Error("Listener stopped", zap.Error(err))
				panic(err)
			}
		}(listener)
	}

	app.blockEventsDequeueDaemon.Start(ctx)
	defer app.blockEventsDequeueDaemon.Stop()

	gapCtx, cancelGap := context.WithCancel(ctx)
	defer cancelGap()

	gapEnqueued := make(chan error, 1)
	go func() {
		gapEnqueued <- app.blockEventsGapEnqueuer.EnqueueGapSinceCheckpoint(gapCtx)
	}()

	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-app.blockEventsDequeueDaemon.Failed():
			return err
		case err := <-gapEnqueued:
			if ctx.Err() != nil {
				return nil
			}
			if err != nil {
				app.logger.Error("Error syncing", zap.Error(err))
				return err
			}
			app.blockFinalizer.Start()
		}
	}
}
