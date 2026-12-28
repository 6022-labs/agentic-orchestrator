package mappers_test

import (
	"math/big"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/abi"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/mappers"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingTransferEvent(t *testing.T) {
	t.Parallel()

	t.Run("Given a contract event", func(t *testing.T) {
		t.Parallel()

		collectionAddress := common_tests.RandomEthAddress()
		account := common_tests.RandomEthAddress()
		event := &abi.AgentCollectionV1Transfer{
			From:    collectionAddress,
			To:      account,
			TokenId: big.NewInt(7),
			Raw:     types.Log{BlockNumber: 42, Address: collectionAddress},
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &interfaces.TransferEvent{
				BlockNumber:       42,
				CollectionAddress: collectionAddress,
				From:              collectionAddress,
				To:                account,
				TokenId:           big.NewInt(7),
			}, mappers.AgentCollectionMapper{}.ToTransferEvent(event))
		})
	})
}
