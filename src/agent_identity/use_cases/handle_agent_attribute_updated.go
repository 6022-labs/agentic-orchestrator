package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
)

type HandleAgentAttributeUpdatedInterface interface {
	// Handle queues the event with the rest of its block, which is processed once final.
	Handle(ctx context.Context, event *interfaces.AgentAttributeUpdatedEvent) error
}

type HandleAgentAttributeUpdated struct {
	blockEventsQueue interfaces.BlockEventsQueueInterface
	blockFinalizer   interfaces.BlockFinalizerInterface
}

func NewHandleAgentAttributeUpdated(
	blockEventsQueue interfaces.BlockEventsQueueInterface,
	blockFinalizer interfaces.BlockFinalizerInterface,
) *HandleAgentAttributeUpdated {
	return &HandleAgentAttributeUpdated{blockEventsQueue: blockEventsQueue, blockFinalizer: blockFinalizer}
}

func (uc *HandleAgentAttributeUpdated) Handle(
	ctx context.Context,
	event *interfaces.AgentAttributeUpdatedEvent,
) error {
	uc.blockFinalizer.ScheduleFinalization(event.BlockNumber)

	return uc.blockEventsQueue.AddAgentCollectionV1AgentAttributeUpdatedEvents(
		ctx,
		event.BlockNumber,
		[]*interfaces.AgentAttributeUpdatedEvent{event},
	)
}
