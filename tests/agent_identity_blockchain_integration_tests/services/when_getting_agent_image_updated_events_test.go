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

type WhenGettingAgentImageUpdatedEventsTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionRequester
}

func WhenGettingAgentImageUpdatedEventsBeforeEach(t *testing.T) *WhenGettingAgentImageUpdatedEventsTestingSuite {
	fixture := newChainFixture(t)
	return &WhenGettingAgentImageUpdatedEventsTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionRequester(),
	}
}

func TestWhenGettingAgentImageUpdatedEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given an agent image updated inside the scanned block range", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the decoded event", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentImageUpdatedEventsBeforeEach(t)
			suite.fixture.mintAgent("image-updated-agent")
			from := suite.fixture.currentBlock() + 1
			suite.fixture.setAgentImage(1, "default", "bafy-updated-image")

			events, err := suite.sut.GetAgentCollectionV1AgentImageUpdatedEvent(context.Background(),
				from,
				suite.fixture.currentBlock(),
				[]common.Address{suite.fixture.stack.Collection},
			)

			assert.NoError(t, err)
			if assert.Len(t, events, 1) {
				event := events[0]
				assert.Equal(t, uint64(1), event.TokenId.Uint64())
				assert.Equal(t, crypto.Keccak256Hash([]byte("default")), event.Key)
				assert.Equal(t, fixtures.MintedAgentDefaultImage, event.OldValue)
				assert.Equal(t, "bafy-updated-image", event.NewValue)
				assert.Equal(t, suite.fixture.stack.Collection, event.CollectionAddress)
			}
		})
	})

	t.Run("Given an agent image updated in a collection that is not scanned", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nothing", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentImageUpdatedEventsBeforeEach(t)
			suite.fixture.mintAgent("image-updated-agent")
			from := suite.fixture.currentBlock() + 1
			suite.fixture.setAgentImage(1, "default", "bafy-updated-image")

			events, err := suite.sut.GetAgentCollectionV1AgentImageUpdatedEvent(context.Background(),
				from,
				suite.fixture.currentBlock(),
				[]common.Address{common_tests.RandomEthAddress()},
			)

			assert.NoError(t, err)
			assert.Empty(t, events)
		})
	})
}
