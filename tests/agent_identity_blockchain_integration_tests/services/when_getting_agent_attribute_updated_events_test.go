package services_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/services"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_blockchain_integration_tests/fixtures"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/assert"
)

type WhenGettingAgentAttributeUpdatedEventsTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionRequester
}

func WhenGettingAgentAttributeUpdatedEventsBeforeEach(
	t *testing.T,
) *WhenGettingAgentAttributeUpdatedEventsTestingSuite {
	fixture := newChainFixture(t)
	return &WhenGettingAgentAttributeUpdatedEventsTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionRequester(),
	}
}

func TestWhenGettingAgentAttributeUpdatedEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given an agent attribute updated inside the scanned block range", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the decoded event", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentAttributeUpdatedEventsBeforeEach(t)
			suite.fixture.mintAgent("attribute-updated-agent")
			from := suite.fixture.currentBlock() + 1
			suite.fixture.setAgentAttribute(1, "role", "planner")

			events, err := suite.sut.GetAgentCollectionV1AgentAttributeUpdatedEvent(context.Background(),
				from,
				suite.fixture.currentBlock(),
				[]common.Address{suite.fixture.stack.Collection},
			)

			assert.NoError(t, err)
			if assert.Len(t, events, 1) {
				event := events[0]
				assert.Equal(t, uint64(1), event.TokenId.Uint64())
				assert.Equal(t, crypto.Keccak256Hash([]byte("role")), event.Key)
				assert.Equal(t, fixtures.MintedAgentRole, event.OldValue)
				assert.Equal(t, "planner", event.NewValue)
				assert.Equal(t, suite.fixture.stack.Collection, event.CollectionAddress)
			}
		})
	})

	t.Run("Given an agent attribute updated in a collection that is not scanned", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nothing", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentAttributeUpdatedEventsBeforeEach(t)
			suite.fixture.mintAgent("attribute-updated-agent")
			from := suite.fixture.currentBlock() + 1
			suite.fixture.setAgentAttribute(1, "role", "planner")

			events, err := suite.sut.GetAgentCollectionV1AgentAttributeUpdatedEvent(context.Background(),
				from,
				suite.fixture.currentBlock(),
				[]common.Address{common_tests.RandomEthAddress()},
			)

			assert.NoError(t, err)
			assert.Empty(t, events)
		})
	})
}
