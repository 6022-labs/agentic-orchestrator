package interfaces

type BlockFinalizerInterface interface {
	// ScheduleFinalization lets blocks up to blockNumber be dequeued after the finalization delay.
	ScheduleFinalization(blockNumber uint64)
	// Start must run once the gap is enqueued: until then, finalized blocks are held.
	Start()
	// Stop forgets every scheduled block; Start can be called again.
	Stop()
}
