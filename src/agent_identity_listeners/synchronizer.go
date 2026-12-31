package agent_identity_listeners

import (
	"context"
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/common/recovery"
	"go.uber.org/dig"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

// Synchronizer follows the chain until its context ends or any part fails; Run can then be called again.
type Synchronizer struct {
	logger         *zap.Logger
	panicRecoverer *recovery.PanicRecoverer

	eventListeners []EventListenerInterface

	blockEventsQueue         interfaces.BlockEventsQueueInterface
	blockFinalizer           interfaces.BlockFinalizerInterface
	blockEventsGapEnqueuer   interfaces.BlockEventsGapEnqueuerInterface
	blockEventsDequeueDaemon interfaces.BlockEventsDequeueDaemonInterface
}

type SynchronizerParams struct {
	dig.In

	Logger         *zap.Logger
	PanicRecoverer *recovery.PanicRecoverer

	EventListeners []EventListenerInterface `group:"event_listeners"`

	BlockEventsQueue         interfaces.BlockEventsQueueInterface
	BlockFinalizer           interfaces.BlockFinalizerInterface
	BlockEventsGapEnqueuer   interfaces.BlockEventsGapEnqueuerInterface
	BlockEventsDequeueDaemon interfaces.BlockEventsDequeueDaemonInterface
}

func NewSynchronizer(params SynchronizerParams) *Synchronizer {
	return &Synchronizer{
		logger:                   params.Logger,
		panicRecoverer:           params.PanicRecoverer,
		eventListeners:           params.EventListeners,
		blockEventsQueue:         params.BlockEventsQueue,
		blockFinalizer:           params.BlockFinalizer,
		blockEventsGapEnqueuer:   params.BlockEventsGapEnqueuer,
		blockEventsDequeueDaemon: params.BlockEventsDequeueDaemon,
	}
}

// Run subscribes before it reads the gap, so no block falls between the two; it returns once every goroutine stopped.
func (s *Synchronizer) Run(ctx context.Context) error {
	s.blockEventsQueue.Reset(ctx)
	defer s.blockFinalizer.Stop()

	group, groupCtx := errgroup.WithContext(ctx)

	s.goRecovered(group, "Synchronizer", func() error { return s.synchronize(groupCtx, group) })

	err := group.Wait()
	if ctx.Err() != nil {
		return nil
	}
	return err
}

func (s *Synchronizer) synchronize(ctx context.Context, group *errgroup.Group) error {
	for _, listener := range s.eventListeners {
		if err := listener.SubscribeAll(ctx); err != nil {
			return fmt.Errorf("failed to subscribe listener: %w", err)
		}

		s.goRecovered(group, "Listener", func() error {
			if err := listener.Listen(ctx); err != nil {
				return fmt.Errorf("listener stopped: %w", err)
			}
			return nil
		})
	}

	if err := s.blockEventsDequeueDaemon.Start(ctx); err != nil {
		return fmt.Errorf("failed to start block processing: %w", err)
	}
	s.goRecovered(group, "Block processing", func() error {
		defer s.blockEventsDequeueDaemon.Stop()

		select {
		case <-ctx.Done():
			return nil
		case err := <-s.blockEventsDequeueDaemon.Failed():
			return fmt.Errorf("block processing stopped: %w", err)
		}
	})

	if err := s.blockEventsGapEnqueuer.EnqueueGapSinceCheckpoint(ctx); err != nil {
		return fmt.Errorf("failed to enqueue the block gap: %w", err)
	}
	s.blockFinalizer.Start()
	s.logger.Info("Synchronizer caught up with the chain head, following it")

	return nil
}

// goRecovered turns a panic into an error: only the synchronizer restarts, not the whole runtime.
func (s *Synchronizer) goRecovered(group *errgroup.Group, name string, run func() error) {
	group.Go(func() error { return s.panicRecoverer.Run(name, run) })
}
