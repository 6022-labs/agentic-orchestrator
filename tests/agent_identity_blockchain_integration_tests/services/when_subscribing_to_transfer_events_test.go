package services_test

import (
	"context"
	"testing"
	"time"

	agent_identity_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/services"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
)

const (
	whenTransferSubscriptionTimeout      = 30 * time.Second
	whenTransferSubscriptionSettleWindow = 2 * time.Second
)

type WhenSubscribingToTransferEventsTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionEventSubscriptionProvider
}

func WhenSubscribingToTransferEventsBeforeEach(t *testing.T) *WhenSubscribingToTransferEventsTestingSuite {
	fixture := newChainFixture(t)
	return &WhenSubscribingToTransferEventsTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionEventSubscriptionProvider(),
	}
}

func TestWhenSubscribingToTransferEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given a live subscription on the deployed collection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should deliver the event that happens after subscribing", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToTransferEventsBeforeEach(t)
			recipient := common_tests.RandomEthAddress()
			suite.fixture.mintAgent("transferred-agent")

			events, subscription, err := suite.sut.StartTransferSubscription(context.Background(),
				[]common.Address{suite.fixture.stack.Collection},
			)
			assert.NoError(t, err)
			if !assert.NotNil(t, subscription) {
				return
			}
			defer subscription.Unsubscribe()

			suite.fixture.transferAgent(1, recipient)

			var event *agent_identity_interfaces.TransferEvent
			select {
			case event = <-events:
			case err := <-subscription.Err():
				t.Fatalf("subscription failed: %v", err)
			case <-time.After(whenTransferSubscriptionTimeout):
				t.Fatal("timed out waiting for the Transfer event")
			}

			if assert.NotNil(t, event) {
				assert.Equal(t, suite.fixture.anvilAccountSettings.Address, event.From)
				assert.Equal(t, recipient, event.To)
				assert.Equal(t, uint64(1), event.TokenId.Uint64())
				assert.Equal(t, suite.fixture.stack.Collection, event.CollectionAddress)
			}
		})
	})

	t.Run("Given a subscription filtered on an unrelated address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not deliver the event of the deployed collection", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToTransferEventsBeforeEach(t)
			recipient := common_tests.RandomEthAddress()
			suite.fixture.mintAgent("transferred-agent")

			events, subscription, err := suite.sut.StartTransferSubscription(context.Background(),
				[]common.Address{common_tests.RandomEthAddress()},
			)
			assert.NoError(t, err)
			if !assert.NotNil(t, subscription) {
				return
			}
			defer subscription.Unsubscribe()

			suite.fixture.transferAgent(1, recipient)

			select {
			case event := <-events:
				assert.Nil(t, event, "the filter should have excluded this collection")
			case <-time.After(whenTransferSubscriptionSettleWindow):
			}
		})
	})
}
