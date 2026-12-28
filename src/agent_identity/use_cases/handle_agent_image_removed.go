package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
)

type HandleAgentImageRemovedInterface interface {
	// Handle queues the event with the rest of its block, which is processed once final.
	Handle(ctx context.Context, event *interfaces.AgentImageRemovedEvent) error
}

type HandleAgentImageRemoved struct {
	blockEventsQueue interfaces.BlockEventsQueueInterface
	blockFinalizer   interfaces.BlockFinalizerInterface
}

func NewHandleAgentImageRemoved(
	blockEventsQueue interfaces.BlockEventsQueueInterface,
	blockFinalizer interfaces.BlockFinalizerInterface,
) *HandleAgentImageRemoved {
	return &HandleAgentImageRemoved{blockEventsQueue: blockEventsQueue, blockFinalizer: blockFinalizer}
}

func (uc *HandleAgentImageRemoved) Handle(ctx context.Context, event *interfaces.AgentImageRemovedEvent) error {
	uc.blockFinalizer.ScheduleFinalization(event.BlockNumber)

	return uc.blockEventsQueue.AddAgentCollectionV1AgentImageRemovedEvents(
		ctx,
		event.BlockNumber,
		[]*interfaces.AgentImageRemovedEvent{event},
	)
}
