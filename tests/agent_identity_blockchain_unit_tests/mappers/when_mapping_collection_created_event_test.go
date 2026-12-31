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

func TestWhenMappingCollectionCreatedEvent(t *testing.T) {
	t.Parallel()

	t.Run("Given a contract event", func(t *testing.T) {
		t.Parallel()

		collectionAddress := common_tests.RandomEthAddress()
		event := &abi.AgentCollectionsManagerCollectionCreated{
			CollectionId:      big.NewInt(7),
			CollectionAddress: collectionAddress,
			Name:              "Experts",
			Symbol:            "EXP",
			Raw:               types.Log{BlockNumber: 42},
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &interfaces.CollectionCreatedEvent{
				BlockNumber:       42,
				CollectionId:      big.NewInt(7),
				CollectionAddress: collectionAddress,
				Name:              "Experts",
				Symbol:            "EXP",
			}, mappers.AgentCollectionMapper{}.ToCollectionCreatedEvent(event))
		})
	})
}
