package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
)

type HandleAgentAddressAddedInterface interface {
	// Handle queues the event with the rest of its block, which is processed once final.
	Handle(ctx context.Context, event *interfaces.AgentAddressAddedEvent) error
}

type HandleAgentAddressAdded struct {
	blockEventsQueue interfaces.BlockEventsQueueInterface
	blockFinalizer   interfaces.BlockFinalizerInterface
}

func NewHandleAgentAddressAdded(
	blockEventsQueue interfaces.BlockEventsQueueInterface,
	blockFinalizer interfaces.BlockFinalizerInterface,
) *HandleAgentAddressAdded {
	return &HandleAgentAddressAdded{blockEventsQueue: blockEventsQueue, blockFinalizer: blockFinalizer}
}

func (uc *HandleAgentAddressAdded) Handle(ctx context.Context, event *interfaces.AgentAddressAddedEvent) error {
	uc.blockFinalizer.ScheduleFinalization(event.BlockNumber)

	return uc.blockEventsQueue.AddAgentCollectionV1AgentAddressAddedEvents(
		ctx,
		event.BlockNumber,
		[]*interfaces.AgentAddressAddedEvent{event},
	)
}
