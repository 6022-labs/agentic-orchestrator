package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
)

type HandleMintedInterface interface {
	// Handle queues the event with the rest of its block, which is processed once final.
	Handle(ctx context.Context, event *interfaces.MintedEvent) error
}

type HandleMinted struct {
	blockEventsQueue interfaces.BlockEventsQueueInterface
	blockFinalizer   interfaces.BlockFinalizerInterface
}

func NewHandleMinted(
	blockEventsQueue interfaces.BlockEventsQueueInterface,
	blockFinalizer interfaces.BlockFinalizerInterface,
) *HandleMinted {
	return &HandleMinted{blockEventsQueue: blockEventsQueue, blockFinalizer: blockFinalizer}
}

func (uc *HandleMinted) Handle(ctx context.Context, event *interfaces.MintedEvent) error {
	uc.blockFinalizer.ScheduleFinalization(event.BlockNumber)

	return uc.blockEventsQueue.AddAgentCollectionV1MintedEvents(
		ctx,
		event.BlockNumber,
		[]*interfaces.MintedEvent{event},
	)
}
