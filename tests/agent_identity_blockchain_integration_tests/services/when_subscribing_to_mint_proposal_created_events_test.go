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
	whenMintProposalCreatedSubscriptionTimeout      = 30 * time.Second
	whenMintProposalCreatedSubscriptionSettleWindow = 2 * time.Second
)

type WhenSubscribingToMintProposalCreatedEventsTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionEventSubscriptionProvider
}

func WhenSubscribingToMintProposalCreatedEventsBeforeEach(
	t *testing.T,
) *WhenSubscribingToMintProposalCreatedEventsTestingSuite {
	fixture := newChainFixture(t)
	return &WhenSubscribingToMintProposalCreatedEventsTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionEventSubscriptionProvider(),
	}
}

func TestWhenSubscribingToMintProposalCreatedEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given a live subscription on the deployed collection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should deliver the event that happens after subscribing", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToMintProposalCreatedEventsBeforeEach(t)

			events, subscription, err := suite.sut.StartMintProposalCreatedSubscription(context.Background(),
				[]common.Address{suite.fixture.stack.Collection},
			)
			assert.NoError(t, err)
			if !assert.NotNil(t, subscription) {
				return
			}
			defer subscription.Unsubscribe()

			suite.fixture.createMintProposal("proposed-agent")

			var event *agent_identity_interfaces.MintProposalCreatedEvent
			select {
			case event = <-events:
			case err := <-subscription.Err():
				t.Fatalf("subscription failed: %v", err)
			case <-time.After(whenMintProposalCreatedSubscriptionTimeout):
				t.Fatal("timed out waiting for the MintProposalCreated event")
			}

			if assert.NotNil(t, event) {
				assert.Equal(t, suite.fixture.anvilAccountSettings.Address, event.From)
				assert.Equal(t, uint64(1), event.ProposalId.Uint64())
				assert.Equal(t, suite.fixture.stack.Collection, event.CollectionAddress)
			}
		})
	})

	t.Run("Given a subscription filtered on an unrelated address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not deliver the event of the deployed collection", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToMintProposalCreatedEventsBeforeEach(t)

			events, subscription, err := suite.sut.StartMintProposalCreatedSubscription(context.Background(),
				[]common.Address{common_tests.RandomEthAddress()},
			)
			assert.NoError(t, err)
			if !assert.NotNil(t, subscription) {
				return
			}
			defer subscription.Unsubscribe()

			suite.fixture.createMintProposal("proposed-agent")

			select {
			case event := <-events:
				assert.Nil(t, event, "the filter should have excluded this collection")
			case <-time.After(whenMintProposalCreatedSubscriptionSettleWindow):
			}
		})
	})
}
