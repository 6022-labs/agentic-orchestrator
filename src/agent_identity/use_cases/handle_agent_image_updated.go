package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
)

type HandleAgentImageUpdatedInterface interface {
	// Handle queues the event with the rest of its block, which is processed once final.
	Handle(ctx context.Context, event *interfaces.AgentImageUpdatedEvent) error
}

type HandleAgentImageUpdated struct {
	blockEventsQueue interfaces.BlockEventsQueueInterface
	blockFinalizer   interfaces.BlockFinalizerInterface
}

func NewHandleAgentImageUpdated(
	blockEventsQueue interfaces.BlockEventsQueueInterface,
	blockFinalizer interfaces.BlockFinalizerInterface,
) *HandleAgentImageUpdated {
	return &HandleAgentImageUpdated{blockEventsQueue: blockEventsQueue, blockFinalizer: blockFinalizer}
}

func (uc *HandleAgentImageUpdated) Handle(ctx context.Context, event *interfaces.AgentImageUpdatedEvent) error {
	uc.blockFinalizer.ScheduleFinalization(event.BlockNumber)

	return uc.blockEventsQueue.AddAgentCollectionV1AgentImageUpdatedEvents(
		ctx,
		event.BlockNumber,
		[]*interfaces.AgentImageUpdatedEvent{event},
	)
}
