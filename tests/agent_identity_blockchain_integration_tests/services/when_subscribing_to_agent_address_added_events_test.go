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
	whenAgentAddressAddedSubscriptionTimeout      = 30 * time.Second
	whenAgentAddressAddedSubscriptionSettleWindow = 2 * time.Second
)

type WhenSubscribingToAgentAddressAddedEventsTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionEventSubscriptionProvider
}

func WhenSubscribingToAgentAddressAddedEventsBeforeEach(
	t *testing.T,
) *WhenSubscribingToAgentAddressAddedEventsTestingSuite {
	fixture := newChainFixture(t)
	return &WhenSubscribingToAgentAddressAddedEventsTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionEventSubscriptionProvider(),
	}
}

func TestWhenSubscribingToAgentAddressAddedEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given a live subscription on the deployed collection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should deliver the event that happens after subscribing", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToAgentAddressAddedEventsBeforeEach(t)
			value := strings.ToLower(common_tests.RandomEthAddress().Hex())
			suite.fixture.mintAgent("address-added-agent")

			events, subscription, err := suite.sut.StartAgentAddressAddedSubscription(context.Background(),
				[]common.Address{suite.fixture.stack.Collection},
			)
			assert.NoError(t, err)
			if !assert.NotNil(t, subscription) {
				return
			}
			defer subscription.Unsubscribe()

			suite.fixture.addAgentAddress(1, "evm", value)

			var event *agent_identity_interfaces.AgentAddressAddedEvent
			select {
			case event = <-events:
			case err := <-subscription.Err():
				t.Fatalf("subscription failed: %v", err)
			case <-time.After(whenAgentAddressAddedSubscriptionTimeout):
				t.Fatal("timed out waiting for the AgentAddressAdded event")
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
			suite := WhenSubscribingToAgentAddressAddedEventsBeforeEach(t)
			value := strings.ToLower(common_tests.RandomEthAddress().Hex())
			suite.fixture.mintAgent("address-added-agent")

			events, subscription, err := suite.sut.StartAgentAddressAddedSubscription(context.Background(),
				[]common.Address{common_tests.RandomEthAddress()},
			)
			assert.NoError(t, err)
			if !assert.NotNil(t, subscription) {
				return
			}
			defer subscription.Unsubscribe()

			suite.fixture.addAgentAddress(1, "evm", value)

			select {
			case event := <-events:
				assert.Nil(t, event, "the filter should have excluded this collection")
			case <-time.After(whenAgentAddressAddedSubscriptionSettleWindow):
			}
		})
	})
}
