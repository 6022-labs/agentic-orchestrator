package services_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/agent-identity/src/registry_synchronizer_blockchain/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type WhenGettingLiveBlockNumberTestingSuite struct {
	fixture *chainFixture
	sut     *services.BlockchainRequester
}

func WhenGettingLiveBlockNumberBeforeEach(t *testing.T) *WhenGettingLiveBlockNumberTestingSuite {
	fixture := newChainFixture(t)
	return &WhenGettingLiveBlockNumberTestingSuite{
		fixture: fixture,
		sut:     fixture.blockchainRequester(),
	}
}

func TestWhenGettingLiveBlockNumber(t *testing.T) {
	t.Parallel()

	t.Run("Given a chain that has mined the stack deployment", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report the head block", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingLiveBlockNumberBeforeEach(t)
			// Parallel tests share the chain.
			minimumBlock := suite.fixture.currentBlock()

			blockNumber, err := suite.sut.GetLiveBlockNumber(context.Background())

			require.NoError(t, err)
			assert.GreaterOrEqual(t, *blockNumber, minimumBlock)
		})

		t.Run("Should not ask the HTTP node", func(t *testing.T) {
			t.Parallel()
			suite := WhenGettingLiveBlockNumberBeforeEach(t)
			client, requests := suite.fixture.flakyHttpClient(nil, suite.fixture.replyStatus(http.StatusBadRequest))

			_, err := suite.fixture.blockchainRequesterThrough(client).GetLiveBlockNumber(context.Background())

			assert.NoError(t, err)
			assert.Zero(t, requests.Load())
		})
	})
}
