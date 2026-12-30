package services

import (
	"context"
	"sync"
	"time"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer/settings"
)

type BlockFinalizer struct {
	syncSettings *settings.SyncSettings

	blockEventsQueue interfaces.BlockEventsQueueInterface

	mu                   sync.Mutex
	started              bool
	latestScheduledBlock uint64
	latestFinalizedBlock uint64
}

func NewBlockFinalizer(
	syncSettings *settings.SyncSettings,
	blockEventsQueue interfaces.BlockEventsQueueInterface,
) *BlockFinalizer {
	return &BlockFinalizer{
		syncSettings:     syncSettings,
		blockEventsQueue: blockEventsQueue,
	}
}

func (f *BlockFinalizer) ScheduleFinalization(blockNumber uint64) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if blockNumber <= f.latestScheduledBlock {
		return
	}
	f.latestScheduledBlock = blockNumber

	time.AfterFunc(f.syncSettings.BlockFinalizationDelay, func() { f.finalize(blockNumber) })
}

func (f *BlockFinalizer) Start() {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.started = true
	f.blockEventsQueue.RaiseDequeueCeiling(context.Background(), f.latestFinalizedBlock)
}

func (f *BlockFinalizer) finalize(blockNumber uint64) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.latestFinalizedBlock = max(f.latestFinalizedBlock, blockNumber)
	if f.started {
		f.blockEventsQueue.RaiseDequeueCeiling(context.Background(), f.latestFinalizedBlock)
	}
}
