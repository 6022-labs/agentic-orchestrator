package services

import (
	"context"
	"sync"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/settings"
)

type BlockFinalizer struct {
	syncSettings *settings.SyncSettings

	blockEventsQueue interfaces.BlockEventsQueueInterface

	mu                   sync.Mutex
	run                  uint64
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

	run := f.run
	time.AfterFunc(f.syncSettings.BlockFinalizationDelay, func() { f.finalize(run, blockNumber) })
}

func (f *BlockFinalizer) Start() {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.started = true
	f.blockEventsQueue.RaiseDequeueCeiling(context.Background(), f.latestFinalizedBlock)
}

func (f *BlockFinalizer) Stop() {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.run++
	f.started = false
	f.latestScheduledBlock = 0
	f.latestFinalizedBlock = 0
}

func (f *BlockFinalizer) finalize(run uint64, blockNumber uint64) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if run != f.run {
		return
	}

	f.latestFinalizedBlock = max(f.latestFinalizedBlock, blockNumber)
	if f.started {
		f.blockEventsQueue.RaiseDequeueCeiling(context.Background(), f.latestFinalizedBlock)
	}
}
