package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
)

type HandleAgentAddressRemovedInterface interface {
	// Handle queues the event with the rest of its block, which is processed once final.
	Handle(ctx context.Context, event *interfaces.AgentAddressRemovedEvent) error
}

type HandleAgentAddressRemoved struct {
	blockEventsQueue interfaces.BlockEventsQueueInterface
	blockFinalizer   interfaces.BlockFinalizerInterface
}

func NewHandleAgentAddressRemoved(
	blockEventsQueue interfaces.BlockEventsQueueInterface,
	blockFinalizer interfaces.BlockFinalizerInterface,
) *HandleAgentAddressRemoved {
	return &HandleAgentAddressRemoved{blockEventsQueue: blockEventsQueue, blockFinalizer: blockFinalizer}
}

func (uc *HandleAgentAddressRemoved) Handle(
	ctx context.Context,
	event *interfaces.AgentAddressRemovedEvent,
) error {
	uc.blockFinalizer.ScheduleFinalization(event.BlockNumber)

	return uc.blockEventsQueue.AddAgentCollectionV1AgentAddressRemovedEvents(
		ctx,
		event.BlockNumber,
		[]*interfaces.AgentAddressRemovedEvent{event},
	)
}
