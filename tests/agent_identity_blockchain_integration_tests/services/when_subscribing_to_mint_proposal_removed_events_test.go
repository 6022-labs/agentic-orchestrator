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
	whenMintProposalRemovedSubscriptionTimeout      = 30 * time.Second
	whenMintProposalRemovedSubscriptionSettleWindow = 2 * time.Second
)

type WhenSubscribingToMintProposalRemovedEventsTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionEventSubscriptionProvider
}

func WhenSubscribingToMintProposalRemovedEventsBeforeEach(
	t *testing.T,
) *WhenSubscribingToMintProposalRemovedEventsTestingSuite {
	fixture := newChainFixture(t)
	return &WhenSubscribingToMintProposalRemovedEventsTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionEventSubscriptionProvider(),
	}
}

func TestWhenSubscribingToMintProposalRemovedEvents(t *testing.T) {
	t.Parallel()

	t.Run("Given a live subscription on the deployed collection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should deliver the event that happens after subscribing", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToMintProposalRemovedEventsBeforeEach(t)
			suite.fixture.createMintProposal("refused-agent")

			events, subscription, err := suite.sut.StartMintProposalRemovedSubscription(context.Background(),
				[]common.Address{suite.fixture.stack.Collection},
			)
			assert.NoError(t, err)
			if !assert.NotNil(t, subscription) {
				return
			}
			defer subscription.Unsubscribe()

			suite.fixture.refuseMintProposal(1)

			var event *agent_identity_interfaces.MintProposalRemovedEvent
			select {
			case event = <-events:
			case err := <-subscription.Err():
				t.Fatalf("subscription failed: %v", err)
			case <-time.After(whenMintProposalRemovedSubscriptionTimeout):
				t.Fatal("timed out waiting for the MintProposalRemoved event")
			}

			if assert.NotNil(t, event) {
				assert.Equal(t, suite.fixture.anvilAccountSettings.Address, event.Owner)
				assert.Equal(t, uint64(1), event.ProposalId.Uint64())
				assert.Equal(t, suite.fixture.stack.Collection, event.CollectionAddress)
			}
		})
	})

	t.Run("Given a subscription filtered on an unrelated address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not deliver the event of the deployed collection", func(t *testing.T) {
			t.Parallel()
			suite := WhenSubscribingToMintProposalRemovedEventsBeforeEach(t)
			suite.fixture.createMintProposal("refused-agent")

			events, subscription, err := suite.sut.StartMintProposalRemovedSubscription(context.Background(),
				[]common.Address{common_tests.RandomEthAddress()},
			)
			assert.NoError(t, err)
			if !assert.NotNil(t, subscription) {
				return
			}
			defer subscription.Unsubscribe()

			suite.fixture.refuseMintProposal(1)

			select {
			case event := <-events:
				assert.Nil(t, event, "the filter should have excluded this collection")
			case <-time.After(whenMintProposalRemovedSubscriptionSettleWindow):
			}
		})
	})
}
