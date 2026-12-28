package services_test

import (
	"context"
	"strings"
	"testing"
	"time"

	agent_identity_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/services"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
)

const (
	whenAgentAddressRemovedSubscriptionTimeout      = 30 * time.Second
	whenAgentAddressRemovedSubscriptionSettleWindow = 2 * time.Second
)

type WhenSubscribingToAgentAddressRemovedEventsTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionEventSubscriptionProvider
}

func WhenSubscribingToAgentAddressRemovedEventsBeforeEach(
	t *testing.T,
) *WhenSubscribingToAgentAddressRemovedEventsTestingSuite {
	fixture := newChainFixture(t)
	return &WhenSubscribingToAgentAddressRemovedEventsTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionEventSubscriptionProvider(),
	}
}

func TestWhenSubscribingToAgentAddressRemovedEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given a live subscription on the deployed collection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should deliver the event that happens after subscribing", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToAgentAddressRemovedEventsBeforeEach(t)
			value := strings.ToLower(common_tests.RandomEthAddress().Hex())
			suite.fixture.mintAgent("address-removed-agent")
			suite.fixture.addAgentAddress(1, "evm", value)

			events, subscription, err := suite.sut.StartAgentAddressRemovedSubscription(context.Background(),
				[]common.Address{suite.fixture.stack.Collection},
			)
			assert.NoError(t, err)
			if !assert.NotNil(t, subscription) {
				return
			}
			defer subscription.Unsubscribe()

			suite.fixture.removeAgentAddress(1, "evm", value)

			var event *agent_identity_interfaces.AgentAddressRemovedEvent
			select {
			case event = <-events:
			case err := <-subscription.Err():
				t.Fatalf("subscription failed: %v", err)
			case <-time.After(whenAgentAddressRemovedSubscriptionTimeout):
				t.Fatal("timed out waiting for the AgentAddressRemoved event")
			}

			if assert.NotNil(t, event) {
				assert.Equal(t, uint64(1), event.TokenId.Uint64())
				assert.Equal(t, "evm", event.AddressType)
				assert.Equal(t, value, event.Value)
				assert.Equal(t, suite.fixture.stack.Collection, event.CollectionAddress)
			}
		})
	})

	t.Run("Given a subscription filtered on an unrelated address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not deliver the event of the deployed collection", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToAgentAddressRemovedEventsBeforeEach(t)
			value := strings.ToLower(common_tests.RandomEthAddress().Hex())
			suite.fixture.mintAgent("address-removed-agent")
			suite.fixture.addAgentAddress(1, "evm", value)

			events, subscription, err := suite.sut.StartAgentAddressRemovedSubscription(context.Background(),
				[]common.Address{common_tests.RandomEthAddress()},
			)
			assert.NoError(t, err)
			if !assert.NotNil(t, subscription) {
				return
			}
			defer subscription.Unsubscribe()

			suite.fixture.removeAgentAddress(1, "evm", value)

			select {
			case event := <-events:
				assert.Nil(t, event, "the filter should have excluded this collection")
			case <-time.After(whenAgentAddressRemovedSubscriptionSettleWindow):
			}
		})
	})
}
