package services

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/settings"
	"go.uber.org/zap"
)

type BlockEventsDequeueDaemon struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	loopWg sync.WaitGroup
	failed chan error

	logger *zap.Logger

	syncSettings *settings.SyncSettings

	blockEventsQueue interfaces.BlockEventsQueueInterface

	blockEventsProcessor interfaces.BlockEventsProcessorInterface
}

func NewBlockEventsDequeueDaemon(
	logger *zap.Logger,
	syncSettings *settings.SyncSettings,
	blockEventsQueue interfaces.BlockEventsQueueInterface,
	blockEventsProcessor interfaces.BlockEventsProcessorInterface,
) *BlockEventsDequeueDaemon {
	return &BlockEventsDequeueDaemon{
		failed:               make(chan error, 1),
		logger:               logger,
		syncSettings:         syncSettings,
		blockEventsQueue:     blockEventsQueue,
		blockEventsProcessor: blockEventsProcessor,
	}
}

func (d *BlockEventsDequeueDaemon) Start(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cancel != nil {
		return interfaces.ErrBlockEventsDequeueDaemonRunning
	}

	ctx, d.cancel = context.WithCancel(ctx)
	d.failed = make(chan error, 1)

	d.logger.Info("Starting block event dequeue synchronizer daemon...")
	d.loopWg.Add(1)
	go d.runLoop(ctx, d.failed)

	return nil
}

func (d *BlockEventsDequeueDaemon) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cancel == nil {
		return
	}

	d.logger.Info("Stopping block event dequeue synchronizer daemon...")
	d.cancel()
	d.loopWg.Wait()
	d.cancel = nil
	d.logger.Info("Block event dequeue synchronizer daemon stopped")
}

func (d *BlockEventsDequeueDaemon) Failed() <-chan error {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.failed
}

func (d *BlockEventsDequeueDaemon) runLoop(ctx context.Context, failed chan<- error) {
	defer d.loopWg.Done()
	ticker := time.NewTicker(d.syncSettings.BlockEventsPollInterval)
	defer ticker.Stop()

	for {
		if ctx.Err() != nil {
			return
		}

		if err := d.DequeueAndProcess(ctx); err != nil {
			if ctx.Err() != nil {
				if !errors.Is(err, context.Canceled) {
					d.logger.Error("Block failed during shutdown", zap.Error(err))
				}
				return
			}
			failed <- err
			return
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (d *BlockEventsDequeueDaemon) DequeueAndProcess(ctx context.Context) error {
	blockNumber, item := d.blockEventsQueue.Dequeue(ctx)
	if item == nil {
		return nil
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	err := d.blockEventsProcessor.ProcessBlock(ctx, blockNumber, item)
	if err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	d.logger.Info("Processed block events successfully",
		zap.Uint64("blockNumber", blockNumber),
	)

	return nil
}
