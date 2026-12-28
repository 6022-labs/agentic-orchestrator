package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
)

type HandleMintProposalRemovedInterface interface {
	// Handle queues the event with the rest of its block, which is processed once final.
	Handle(ctx context.Context, event *interfaces.MintProposalRemovedEvent) error
}

type HandleMintProposalRemoved struct {
	blockEventsQueue interfaces.BlockEventsQueueInterface
	blockFinalizer   interfaces.BlockFinalizerInterface
}

func NewHandleMintProposalRemoved(
	blockEventsQueue interfaces.BlockEventsQueueInterface,
	blockFinalizer interfaces.BlockFinalizerInterface,
) *HandleMintProposalRemoved {
	return &HandleMintProposalRemoved{blockEventsQueue: blockEventsQueue, blockFinalizer: blockFinalizer}
}

func (uc *HandleMintProposalRemoved) Handle(
	ctx context.Context,
	event *interfaces.MintProposalRemovedEvent,
) error {
	uc.blockFinalizer.ScheduleFinalization(event.BlockNumber)

	return uc.blockEventsQueue.AddAgentCollectionV1MintProposalRemovedEvents(
		ctx,
		event.BlockNumber,
		[]*interfaces.MintProposalRemovedEvent{event},
	)
}
