package mappers_test

import (
	"math/big"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/abi"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity_blockchain/mappers"
	"github.com/6022-labs/agentic-orchestrator/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

func TestWhenMappingMintProposal(t *testing.T) {
	t.Parallel()

	t.Run("Given an agent that is not a clone", func(t *testing.T) {
		t.Parallel()

		source := &abi.MintProposal{CloneOf: abi.NullableUint256{Value: big.NewInt(0)}}

		t.Run("Should leave the cloned agent nil", func(t *testing.T) {
			t.Parallel()

			assert.Nil(t, mappers.AgentCollectionMapper{}.ToMintProposal(source).CloneOf)
		})
	})

	t.Run("Given a clone", func(t *testing.T) {
		t.Parallel()

		creator := common_tests.RandomEthAddress()
		owner := common_tests.RandomEthAddress()
		source := &abi.MintProposal{
			Id:         big.NewInt(7),
			Owner:      owner,
			Name:       "Ada",
			Creator:    creator,
			Images:     []abi.KeyValue{{Key: "default", Value: "Qm1"}},
			Attributes: []abi.KeyValue{{Key: "role", Value: "clone"}},
			CloneOf:    abi.NullableUint256{IsSet: true, Value: big.NewInt(3)},
			Addresses:  []abi.AgentAddress{{AddressType: "evm", Value: "0xvalue"}},
		}

		t.Run("Should map every field", func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, &interfaces.MintProposal{
				Id:         big.NewInt(7),
				Owner:      owner,
				Name:       "Ada",
				Creator:    creator,
				Images:     []interfaces.KeyValue{{Key: "default", Value: "Qm1"}},
				Attributes: []interfaces.KeyValue{{Key: "role", Value: "clone"}},
				CloneOf:    big.NewInt(3),
				Addresses:  []interfaces.AgentAddress{{AddressType: "evm", Value: "0xvalue"}},
			}, mappers.AgentCollectionMapper{}.ToMintProposal(source))
		})
	})
}
