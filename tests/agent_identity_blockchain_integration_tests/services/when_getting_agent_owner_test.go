package services_test

import (
	"context"
	"net/http"

	"math/big"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/services"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

type WhenGettingAgentOwnerTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionRequester
}

func WhenGettingAgentOwnerBeforeEach(t *testing.T) *WhenGettingAgentOwnerTestingSuite {
	fixture := newChainFixture(t)
	return &WhenGettingAgentOwnerTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionRequester(),
	}
}

func TestWhenGettingAgentOwner(t *testing.T) {
	t.Parallel()

	t.Run("Given a minted agent", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the wallet it was minted to", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentOwnerBeforeEach(t)
			suite.fixture.mintAgent("owned-agent")

			owner, err := suite.sut.GetAgentOwner(context.Background(), suite.fixture.stack.Collection, *big.NewInt(1))

			assert.NoError(t, err)
			if assert.NotNil(t, owner) {
				assert.Equal(t, suite.fixture.anvilAccountSettings.Address, *owner)
			}
		})
	})

	t.Run("Given the node rate-limits the first request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should retry and return the owner", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentOwnerBeforeEach(t)
			suite.fixture.mintAgent("rate-limited-owner-agent")
			client, requests := suite.fixture.flakyHttpClient(
				[]int32{1},
				suite.fixture.replyStatus(http.StatusTooManyRequests),
			)

			owner, err := suite.fixture.agentCollectionRequesterThrough(client).
				GetAgentOwner(context.Background(), suite.fixture.stack.Collection, *big.NewInt(1))

			assert.NoError(t, err)
			if assert.NotNil(t, owner) {
				assert.Equal(t, suite.fixture.anvilAccountSettings.Address, *owner)
			}
			assert.Equal(t, int32(2), requests.Load())
		})
	})

	t.Run("Given a token id that was never minted", func(t *testing.T) {
		t.Parallel()

		t.Run("Should fail rather than report a zero owner", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentOwnerBeforeEach(t)

			_, err := suite.sut.GetAgentOwner(context.Background(), suite.fixture.stack.Collection, *big.NewInt(999))

			assert.ErrorContains(t, err, "custom error 0x7e273289")
		})
	})

	t.Run("Given an address that holds no collection contract", func(t *testing.T) {
		t.Parallel()

		t.Run("Should fail rather than decode empty return data", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentOwnerBeforeEach(t)

			_, err := suite.sut.GetAgentOwner(context.Background(), common_tests.RandomEthAddress(), *big.NewInt(1))

			assert.ErrorContains(t, err, "no contract code at given address")
		})
	})
}
