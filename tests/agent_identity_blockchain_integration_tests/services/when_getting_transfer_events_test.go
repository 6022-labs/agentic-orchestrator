package services_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/services"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
)

type WhenGettingTransferEventsTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionRequester
}

func WhenGettingTransferEventsBeforeEach(t *testing.T) *WhenGettingTransferEventsTestingSuite {
	fixture := newChainFixture(t)
	return &WhenGettingTransferEventsTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionRequester(),
	}
}

func TestWhenGettingTransferEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given an agent transferred to another address inside the scanned block range", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the decoded event", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingTransferEventsBeforeEach(t)
			recipient := common_tests.RandomEthAddress()
			suite.fixture.mintAgent("transferred-agent")
			from := suite.fixture.currentBlock() + 1
			suite.fixture.transferAgent(1, recipient)

			events, err := suite.sut.GetAgentCollectionV1TransferEvent(context.Background(),
				from,
				suite.fixture.currentBlock(),
				[]common.Address{suite.fixture.stack.Collection},
			)

			assert.NoError(t, err)
			if assert.Len(t, events, 1) {
				event := events[0]
				assert.Equal(t, suite.fixture.anvilAccountSettings.Address, event.From)
				assert.Equal(t, recipient, event.To)
				assert.Equal(t, uint64(1), event.TokenId.Uint64())
				assert.Equal(t, suite.fixture.stack.Collection, event.CollectionAddress)
			}
		})
	})

	t.Run("Given an agent transferred to another address in a collection that is not scanned", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nothing", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingTransferEventsBeforeEach(t)
			recipient := common_tests.RandomEthAddress()
			suite.fixture.mintAgent("transferred-agent")
			from := suite.fixture.currentBlock() + 1
			suite.fixture.transferAgent(1, recipient)

			events, err := suite.sut.GetAgentCollectionV1TransferEvent(context.Background(),
				from,
				suite.fixture.currentBlock(),
				[]common.Address{common_tests.RandomEthAddress()},
			)

			assert.NoError(t, err)
			assert.Empty(t, events)
		})
	})
}
