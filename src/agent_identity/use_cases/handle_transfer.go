package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
)

type HandleTransferInterface interface {
	// Handle queues the event with the rest of its block, which is processed once final.
	Handle(ctx context.Context, event *interfaces.TransferEvent) error
}

type HandleTransfer struct {
	blockEventsQueue interfaces.BlockEventsQueueInterface
	blockFinalizer   interfaces.BlockFinalizerInterface
}

func NewHandleTransfer(
	blockEventsQueue interfaces.BlockEventsQueueInterface,
	blockFinalizer interfaces.BlockFinalizerInterface,
) *HandleTransfer {
	return &HandleTransfer{blockEventsQueue: blockEventsQueue, blockFinalizer: blockFinalizer}
}

func (uc *HandleTransfer) Handle(ctx context.Context, event *interfaces.TransferEvent) error {
	uc.blockFinalizer.ScheduleFinalization(event.BlockNumber)

	return uc.blockEventsQueue.AddAgentCollectionV1TransferEvents(
		ctx,
		event.BlockNumber,
		[]*interfaces.TransferEvent{event},
	)
}
