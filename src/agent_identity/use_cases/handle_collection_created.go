package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
)

type HandleCollectionCreatedInterface interface {
	// Handle queues the event with the rest of its block, which is processed once final.
	Handle(ctx context.Context, event *interfaces.CollectionCreatedEvent) error
}

type HandleCollectionCreated struct {
	blockEventsQueue interfaces.BlockEventsQueueInterface
	blockFinalizer   interfaces.BlockFinalizerInterface
}

func NewHandleCollectionCreated(
	blockEventsQueue interfaces.BlockEventsQueueInterface,
	blockFinalizer interfaces.BlockFinalizerInterface,
) *HandleCollectionCreated {
	return &HandleCollectionCreated{blockEventsQueue: blockEventsQueue, blockFinalizer: blockFinalizer}
}

func (uc *HandleCollectionCreated) Handle(
	ctx context.Context,
	event *interfaces.CollectionCreatedEvent,
) error {
	uc.blockFinalizer.ScheduleFinalization(event.BlockNumber)

	return uc.blockEventsQueue.AddAgentCollectionsManagerCollectionCreatedEvents(
		ctx,
		event.BlockNumber,
		[]*interfaces.CollectionCreatedEvent{event},
	)
}
