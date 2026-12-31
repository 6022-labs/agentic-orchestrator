package services_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/services"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
)

type WhenGettingMintProposalRemovedEventsTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionRequester
}

func WhenGettingMintProposalRemovedEventsBeforeEach(t *testing.T) *WhenGettingMintProposalRemovedEventsTestingSuite {
	fixture := newChainFixture(t)
	return &WhenGettingMintProposalRemovedEventsTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionRequester(),
	}
}

func TestWhenGettingMintProposalRemovedEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given a mint proposal refused inside the scanned block range", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the decoded event", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingMintProposalRemovedEventsBeforeEach(t)
			suite.fixture.createMintProposal("refused-agent")
			from := suite.fixture.currentBlock() + 1
			suite.fixture.refuseMintProposal(1)

			events, err := suite.sut.GetAgentCollectionV1MintProposalRemovedEvent(context.Background(),
				from,
				suite.fixture.currentBlock(),
				[]common.Address{suite.fixture.stack.Collection},
			)

			assert.NoError(t, err)
			if assert.Len(t, events, 1) {
				event := events[0]
				assert.Equal(t, suite.fixture.anvilAccountSettings.Address, event.Owner)
				assert.Equal(t, uint64(1), event.ProposalId.Uint64())
				assert.Equal(t, suite.fixture.stack.Collection, event.CollectionAddress)
			}
		})
	})

	t.Run("Given a mint proposal refused in a collection that is not scanned", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nothing", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingMintProposalRemovedEventsBeforeEach(t)
			suite.fixture.createMintProposal("refused-agent")
			from := suite.fixture.currentBlock() + 1
			suite.fixture.refuseMintProposal(1)

			events, err := suite.sut.GetAgentCollectionV1MintProposalRemovedEvent(context.Background(),
				from,
				suite.fixture.currentBlock(),
				[]common.Address{common_tests.RandomEthAddress()},
			)

			assert.NoError(t, err)
			assert.Empty(t, events)
		})
	})
}
