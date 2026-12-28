package services_test

import (
	"context"
	"testing"
	"time"

	agent_identity_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/services"
	"github.com/6022-labs/agentic-orchestrator/tests/agent_identity_blockchain_integration_tests/fixtures"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/assert"
)

const (
	whenAgentImageUpdatedSubscriptionTimeout      = 30 * time.Second
	whenAgentImageUpdatedSubscriptionSettleWindow = 2 * time.Second
)

type WhenSubscribingToAgentImageUpdatedEventsTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionEventSubscriptionProvider
}

func WhenSubscribingToAgentImageUpdatedEventsBeforeEach(
	t *testing.T,
) *WhenSubscribingToAgentImageUpdatedEventsTestingSuite {
	fixture := newChainFixture(t)
	return &WhenSubscribingToAgentImageUpdatedEventsTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionEventSubscriptionProvider(),
	}
}

func TestWhenSubscribingToAgentImageUpdatedEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given a live subscription on the deployed collection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should deliver the event that happens after subscribing", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToAgentImageUpdatedEventsBeforeEach(t)
			suite.fixture.mintAgent("image-updated-agent")

			events, subscription, err := suite.sut.StartAgentImageUpdatedSubscription(context.Background(),
				[]common.Address{suite.fixture.stack.Collection},
			)
			assert.NoError(t, err)
			if !assert.NotNil(t, subscription) {
				return
			}
			defer subscription.Unsubscribe()

			suite.fixture.setAgentImage(1, "default", "bafy-updated-image")

			var event *agent_identity_interfaces.AgentImageUpdatedEvent
			select {
			case event = <-events:
			case err := <-subscription.Err():
				t.Fatalf("subscription failed: %v", err)
			case <-time.After(whenAgentImageUpdatedSubscriptionTimeout):
				t.Fatal("timed out waiting for the AgentImageUpdated event")
			}

			if assert.NotNil(t, event) {
				assert.Equal(t, uint64(1), event.TokenId.Uint64())
				assert.Equal(t, crypto.Keccak256Hash([]byte("default")), event.Key)
				assert.Equal(t, fixtures.MintedAgentDefaultImage, event.OldValue)
				assert.Equal(t, "bafy-updated-image", event.NewValue)
				assert.Equal(t, suite.fixture.stack.Collection, event.CollectionAddress)
			}
		})
	})

	t.Run("Given a subscription filtered on an unrelated address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not deliver the event of the deployed collection", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToAgentImageUpdatedEventsBeforeEach(t)
			suite.fixture.mintAgent("image-updated-agent")

			events, subscription, err := suite.sut.StartAgentImageUpdatedSubscription(context.Background(),
				[]common.Address{common_tests.RandomEthAddress()},
			)
			assert.NoError(t, err)
			if !assert.NotNil(t, subscription) {
				return
			}
			defer subscription.Unsubscribe()

			suite.fixture.setAgentImage(1, "default", "bafy-updated-image")

			select {
			case event := <-events:
				assert.Nil(t, event, "the filter should have excluded this collection")
			case <-time.After(whenAgentImageUpdatedSubscriptionSettleWindow):
			}
		})
	})
}
