package services_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/services"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
)

type WhenGettingMintProposalCreatedEventsTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionRequester
}

func WhenGettingMintProposalCreatedEventsBeforeEach(t *testing.T) *WhenGettingMintProposalCreatedEventsTestingSuite {
	fixture := newChainFixture(t)
	return &WhenGettingMintProposalCreatedEventsTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionRequester(),
	}
}

func TestWhenGettingMintProposalCreatedEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given a mint proposal created inside the scanned block range", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the decoded event", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingMintProposalCreatedEventsBeforeEach(t)
			from := suite.fixture.currentBlock() + 1
			suite.fixture.createMintProposal("proposed-agent")

			events, err := suite.sut.GetAgentCollectionV1MintProposalCreatedEvent(context.Background(),
				from,
				suite.fixture.currentBlock(),
				[]common.Address{suite.fixture.stack.Collection},
			)

			assert.NoError(t, err)
			if assert.Len(t, events, 1) {
				event := events[0]
				assert.Equal(t, suite.fixture.anvilAccountSettings.Address, event.From)
				assert.Equal(t, uint64(1), event.ProposalId.Uint64())
				assert.Equal(t, suite.fixture.stack.Collection, event.CollectionAddress)
			}
		})
	})

	t.Run("Given a mint proposal created in a collection that is not scanned", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nothing", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingMintProposalCreatedEventsBeforeEach(t)
			from := suite.fixture.currentBlock() + 1
			suite.fixture.createMintProposal("proposed-agent")

			events, err := suite.sut.GetAgentCollectionV1MintProposalCreatedEvent(context.Background(),
				from,
				suite.fixture.currentBlock(),
				[]common.Address{common_tests.RandomEthAddress()},
			)

			assert.NoError(t, err)
			assert.Empty(t, events)
		})
	})
}
