package services_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/services"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/assert"
)

type WhenGettingAgentImageRemovedEventsTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionRequester
}

func WhenGettingAgentImageRemovedEventsBeforeEach(t *testing.T) *WhenGettingAgentImageRemovedEventsTestingSuite {
	fixture := newChainFixture(t)
	return &WhenGettingAgentImageRemovedEventsTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionRequester(),
	}
}

func TestWhenGettingAgentImageRemovedEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given an agent image removed inside the scanned block range", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the decoded event", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentImageRemovedEventsBeforeEach(t)
			suite.fixture.mintAgent("image-removed-agent")
			suite.fixture.setAgentImage(1, "banner", "bafy-banner-image")
			from := suite.fixture.currentBlock() + 1
			suite.fixture.removeAgentImage(1, "banner")

			events, err := suite.sut.GetAgentCollectionV1AgentImageRemovedEvent(context.Background(),
				from,
				suite.fixture.currentBlock(),
				[]common.Address{suite.fixture.stack.Collection},
			)

			assert.NoError(t, err)
			if assert.Len(t, events, 1) {
				event := events[0]
				assert.Equal(t, uint64(1), event.TokenId.Uint64())
				assert.Equal(t, crypto.Keccak256Hash([]byte("banner")), event.Key)
				assert.Equal(t, suite.fixture.stack.Collection, event.CollectionAddress)
			}
		})
	})

	t.Run("Given an agent image removed in a collection that is not scanned", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nothing", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentImageRemovedEventsBeforeEach(t)
			suite.fixture.mintAgent("image-removed-agent")
			suite.fixture.setAgentImage(1, "banner", "bafy-banner-image")
			from := suite.fixture.currentBlock() + 1
			suite.fixture.removeAgentImage(1, "banner")

			events, err := suite.sut.GetAgentCollectionV1AgentImageRemovedEvent(context.Background(),
				from,
				suite.fixture.currentBlock(),
				[]common.Address{common_tests.RandomEthAddress()},
			)

			assert.NoError(t, err)
			assert.Empty(t, events)
		})
	})
}
