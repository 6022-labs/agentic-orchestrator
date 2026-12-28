package services_test

import (
	"context"
	"testing"
	"time"

	agent_identity_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/services"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/assert"
)

const (
	whenAgentImageRemovedSubscriptionTimeout      = 30 * time.Second
	whenAgentImageRemovedSubscriptionSettleWindow = 2 * time.Second
)

type WhenSubscribingToAgentImageRemovedEventsTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionEventSubscriptionProvider
}

func WhenSubscribingToAgentImageRemovedEventsBeforeEach(
	t *testing.T,
) *WhenSubscribingToAgentImageRemovedEventsTestingSuite {
	fixture := newChainFixture(t)
	return &WhenSubscribingToAgentImageRemovedEventsTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionEventSubscriptionProvider(),
	}
}

func TestWhenSubscribingToAgentImageRemovedEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given a live subscription on the deployed collection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should deliver the event that happens after subscribing", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToAgentImageRemovedEventsBeforeEach(t)
			suite.fixture.mintAgent("image-removed-agent")
			suite.fixture.setAgentImage(1, "banner", "bafy-banner-image")

			events, subscription, err := suite.sut.StartAgentImageRemovedSubscription(context.Background(),
				[]common.Address{suite.fixture.stack.Collection},
			)
			assert.NoError(t, err)
			if !assert.NotNil(t, subscription) {
				return
			}
			defer subscription.Unsubscribe()

			suite.fixture.removeAgentImage(1, "banner")

			var event *agent_identity_interfaces.AgentImageRemovedEvent
			select {
			case event = <-events:
			case err := <-subscription.Err():
				t.Fatalf("subscription failed: %v", err)
			case <-time.After(whenAgentImageRemovedSubscriptionTimeout):
				t.Fatal("timed out waiting for the AgentImageRemoved event")
			}

			if assert.NotNil(t, event) {
				assert.Equal(t, uint64(1), event.TokenId.Uint64())
				assert.Equal(t, crypto.Keccak256Hash([]byte("banner")), event.Key)
				assert.Equal(t, suite.fixture.stack.Collection, event.CollectionAddress)
			}
		})
	})

	t.Run("Given a subscription filtered on an unrelated address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not deliver the event of the deployed collection", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToAgentImageRemovedEventsBeforeEach(t)
			suite.fixture.mintAgent("image-removed-agent")
			suite.fixture.setAgentImage(1, "banner", "bafy-banner-image")

			events, subscription, err := suite.sut.StartAgentImageRemovedSubscription(context.Background(),
				[]common.Address{common_tests.RandomEthAddress()},
			)
			assert.NoError(t, err)
			if !assert.NotNil(t, subscription) {
				return
			}
			defer subscription.Unsubscribe()

			suite.fixture.removeAgentImage(1, "banner")

			select {
			case event := <-events:
				assert.Nil(t, event, "the filter should have excluded this collection")
			case <-time.After(whenAgentImageRemovedSubscriptionSettleWindow):
			}
		})
	})
}
