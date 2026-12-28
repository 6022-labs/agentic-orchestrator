package use_cases_test

import (
	"context"
	"errors"
	"testing"

	agent_identity_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenHandlingMintProposalCreatedTestingSuite struct {
	sut *use_cases.HandleMintProposalCreated

	blockEventsQueue *interfaces_mocks.MockBlockEventsQueueInterface
	blockFinalizer   *interfaces_mocks.MockBlockFinalizerInterface
}

func WhenHandlingMintProposalCreatedBeforeEach(t *testing.T) *WhenHandlingMintProposalCreatedTestingSuite {
	mockController := gomock.NewController(t)
	blockEventsQueue := interfaces_mocks.NewMockBlockEventsQueueInterface(mockController)
	blockFinalizer := interfaces_mocks.NewMockBlockFinalizerInterface(mockController)

	return &WhenHandlingMintProposalCreatedTestingSuite{
		sut:              use_cases.NewHandleMintProposalCreated(blockEventsQueue, blockFinalizer),
		blockEventsQueue: blockEventsQueue,
		blockFinalizer:   blockFinalizer,
	}
}

func TestWhenHandlingMintProposalCreated(t *testing.T) {
	t.Parallel()

	event := &agent_identity_interfaces.MintProposalCreatedEvent{BlockNumber: 42}

	t.Run("Given the queue refuses the event", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the queue error", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalCreatedBeforeEach(t)
			suite.blockFinalizer.EXPECT().ScheduleFinalization(gomock.Any())
			queueErr := errors.New("queue refused")
			suite.blockEventsQueue.EXPECT().
				AddAgentCollectionV1MintProposalCreatedEvents(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(queueErr)

			assert.ErrorIs(t, suite.sut.Handle(context.Background(), event), queueErr)
		})
	})

	t.Run("Given the queue accepts the event", func(t *testing.T) {
		t.Parallel()

		t.Run("Should queue it under its block number", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalCreatedBeforeEach(t)
			suite.blockFinalizer.EXPECT().ScheduleFinalization(gomock.Any())
			suite.blockEventsQueue.EXPECT().
				AddAgentCollectionV1MintProposalCreatedEvents(
					gomock.Any(),
					uint64(42),
					[]*agent_identity_interfaces.MintProposalCreatedEvent{event},
				).
				Return(nil)

			assert.NoError(t, suite.sut.Handle(context.Background(), event))
		})

		t.Run("Should schedule the finalization of its block", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingMintProposalCreatedBeforeEach(t)
			suite.blockEventsQueue.EXPECT().
				AddAgentCollectionV1MintProposalCreatedEvents(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil)
			suite.blockFinalizer.EXPECT().ScheduleFinalization(uint64(42))

			assert.NoError(t, suite.sut.Handle(context.Background(), event))
		})
	})
}
