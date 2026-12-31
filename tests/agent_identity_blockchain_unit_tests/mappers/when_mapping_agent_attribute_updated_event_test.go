package mappers_test

import (
	"math/big"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/abi"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/mappers"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingAgentAttributeUpdatedEvent(t *testing.T) {
	t.Parallel()

	t.Run("Given a contract event", func(t *testing.T) {
		t.Parallel()

		collectionAddress := common_tests.RandomEthAddress()
		event := &abi.AgentCollectionV1AgentAttributeUpdated{
			TokenId:  big.NewInt(7),
			Key:      common.HexToHash("0x7"),
			OldValue: "old",
			NewValue: "new",
			Raw:      types.Log{BlockNumber: 42, Address: collectionAddress},
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &interfaces.AgentAttributeUpdatedEvent{
				BlockNumber:       42,
				CollectionAddress: collectionAddress,
				TokenId:           big.NewInt(7),
				Key:               common.HexToHash("0x7"),
				OldValue:          "old",
				NewValue:          "new",
			}, mappers.AgentCollectionMapper{}.ToAgentAttributeUpdatedEvent(event))
		})
	})
}
