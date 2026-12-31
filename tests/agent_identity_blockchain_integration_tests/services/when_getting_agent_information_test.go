package services_test

import (
	"context"
	"net/http"

	"math/big"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/services"
	"github.com/stretchr/testify/assert"
)

type WhenGettingAgentInformationTestingSuite struct {
	fixture *chainFixture
	sut     *services.AgentCollectionRequester
}

func WhenGettingAgentInformationBeforeEach(t *testing.T) *WhenGettingAgentInformationTestingSuite {
	fixture := newChainFixture(t)
	return &WhenGettingAgentInformationTestingSuite{
		fixture: fixture,
		sut:     fixture.agentCollectionRequester(),
	}
}

func TestWhenGettingAgentInformation(t *testing.T) {
	t.Parallel()

	t.Run("Given a minted agent", func(t *testing.T) {
		t.Parallel()

		t.Run("Should decode its name, creator, images and attributes", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentInformationBeforeEach(t)
			suite.fixture.mintAgent("described-agent")

			information, err := suite.sut.GetAgentInformation(
				context.Background(),
				suite.fixture.stack.Collection,
				*big.NewInt(1),
			)

			assert.NoError(t, err)
			if assert.NotNil(t, information) {
				assert.Equal(t, "described-agent", information.Name)
				assert.Equal(t, suite.fixture.anvilAccountSettings.Address, information.Creator)
				assert.Nil(t, information.CloneOf)
				if assert.Len(t, information.Images, 1) {
					assert.Equal(t, "default", information.Images[0].Key)
				}
				if assert.Len(t, information.Attributes, 2) {
					assert.Equal(t, "role", information.Attributes[0].Key)
					assert.Equal(t, "facilitator", information.Attributes[0].Value)
				}
				if assert.Len(t, information.Addresses, 1) {
					assert.Equal(t, "evm", information.Addresses[0].AddressType)
				}
			}
		})
	})

	t.Run("Given the node rate-limits the first request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should retry and return the information", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentInformationBeforeEach(t)
			suite.fixture.mintAgent("rate-limited-information-agent")
			client, requests := suite.fixture.flakyHttpClient(
				[]int32{1},
				suite.fixture.replyStatus(http.StatusTooManyRequests),
			)

			information, err := suite.fixture.agentCollectionRequesterThrough(client).
				GetAgentInformation(context.Background(), suite.fixture.stack.Collection, *big.NewInt(1))

			assert.NoError(t, err)
			if assert.NotNil(t, information) {
				assert.Equal(t, "rate-limited-information-agent", information.Name)
			}
			assert.Equal(t, int32(2), requests.Load())
		})
	})

	t.Run("Given a token id that was never minted", func(t *testing.T) {
		t.Parallel()

		t.Run("Should fail rather than return an empty struct", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingAgentInformationBeforeEach(t)

			_, err := suite.sut.GetAgentInformation(
				context.Background(),
				suite.fixture.stack.Collection,
				*big.NewInt(999),
			)

			assert.ErrorContains(t, err, "custom error 0x7e273289")
		})
	})
}
