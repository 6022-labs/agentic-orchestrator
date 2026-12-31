package services_test

import (
	"context"
	"strings"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/services"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
)

type WhenGettingAgentAddressAddedEventsTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionRequester
}

func WhenGettingAgentAddressAddedEventsBeforeEach(t *testing.T) *WhenGettingAgentAddressAddedEventsTestingSuite {
	fixture := newChainFixture(t)
	return &WhenGettingAgentAddressAddedEventsTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionRequester(),
	}
}

func TestWhenGettingAgentAddressAddedEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given an address added to an agent inside the scanned block range", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the decoded event", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentAddressAddedEventsBeforeEach(t)
			value := strings.ToLower(common_tests.RandomEthAddress().Hex())
			suite.fixture.mintAgent("address-added-agent")
			from := suite.fixture.currentBlock() + 1
			suite.fixture.addAgentAddress(1, "evm", value)

			events, err := suite.sut.GetAgentCollectionV1AgentAddressAddedEvent(context.Background(),
				from,
				suite.fixture.currentBlock(),
				[]common.Address{suite.fixture.stack.Collection},
			)

			assert.NoError(t, err)
			if assert.Len(t, events, 1) {
				event := events[0]
				assert.Equal(t, uint64(1), event.TokenId.Uint64())
				assert.Equal(t, "evm", event.AddressType)
				assert.Equal(t, value, event.Value)
				assert.Equal(t, suite.fixture.stack.Collection, event.CollectionAddress)
			}
		})
	})

	t.Run("Given an address added to an agent in a collection that is not scanned", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return nothing", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentAddressAddedEventsBeforeEach(t)
			value := strings.ToLower(common_tests.RandomEthAddress().Hex())
			suite.fixture.mintAgent("address-added-agent")
			from := suite.fixture.currentBlock() + 1
			suite.fixture.addAgentAddress(1, "evm", value)

			events, err := suite.sut.GetAgentCollectionV1AgentAddressAddedEvent(context.Background(),
				from,
				suite.fixture.currentBlock(),
				[]common.Address{common_tests.RandomEthAddress()},
			)

			assert.NoError(t, err)
			assert.Empty(t, events)
		})
	})
}
