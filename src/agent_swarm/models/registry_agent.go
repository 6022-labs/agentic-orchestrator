package models

import (
	"github.com/google/uuid"
	"github.com/samber/lo"
)

const (
	// EvmAddressType keys the agent's Ethereum wallet inside Addresses.
	EvmAddressType = "evm"
)

// RegistryAgent is the registry's agent projection consumed by the broker
// (participant registration and prompt-parameter resolution).
type RegistryAgent struct {
	ID                uuid.UUID
	Name              string
	Owner             *string
	EnsDomain         string
	Addresses         map[string]string
	Attributes        map[string]string
	CollectionAddress string
	CollectionTokenId *uint64
}

// EvmAddress is the key that signs the agent's card and settles its payments.
func (agent *RegistryAgent) EvmAddress() string {
	return agent.Addresses[EvmAddressType]
}

func (agent *RegistryAgent) ToParticipant() *Participant {
	if agent == nil {
		return nil
	}

	return &Participant{
		ID:                agent.ID,
		CollectionTokenId: agent.CollectionTokenId,
		EnsDomain:         lo.ToPtr(agent.EnsDomain),
		CollectionAddress: lo.ToPtr(agent.CollectionAddress),
	}
}
