package use_cases

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
)

type HandleMintProposalCreatedInterface interface {
	// Handle queues the event with the rest of its block, which is processed once final.
	Handle(ctx context.Context, event *interfaces.MintProposalCreatedEvent) error
}

type HandleMintProposalCreated struct {
	blockEventsQueue interfaces.BlockEventsQueueInterface
	blockFinalizer   interfaces.BlockFinalizerInterface
}

func NewHandleMintProposalCreated(
	blockEventsQueue interfaces.BlockEventsQueueInterface,
	blockFinalizer interfaces.BlockFinalizerInterface,
) *HandleMintProposalCreated {
	return &HandleMintProposalCreated{blockEventsQueue: blockEventsQueue, blockFinalizer: blockFinalizer}
}

func (uc *HandleMintProposalCreated) Handle(
	ctx context.Context,
	event *interfaces.MintProposalCreatedEvent,
) error {
	uc.blockFinalizer.ScheduleFinalization(event.BlockNumber)

	return uc.blockEventsQueue.AddAgentCollectionV1MintProposalCreatedEvents(
		ctx,
		event.BlockNumber,
		[]*interfaces.MintProposalCreatedEvent{event},
	)
}
