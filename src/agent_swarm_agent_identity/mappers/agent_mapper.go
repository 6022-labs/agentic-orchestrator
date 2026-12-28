package mappers

import (
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/responses"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
)

// AgentMapper turns the identity domain's agent into the swarm's projection of it.
type AgentMapper struct{}

func (m AgentMapper) ToAgentByCollectionTokenIdRequest(
	collectionAddress string,
	collectionTokenId uint64,
) *requests.AgentByCollectionTokenIdRequest {
	return &requests.AgentByCollectionTokenIdRequest{
		AgentCollectionAddress: collectionAddress,
		AgentCollectionTokenId: collectionTokenId,
	}
}

func (m AgentMapper) ToGetAgentByEnsDomainRequest(ensDomain string) *requests.GetAgentByEnsDomainRequest {
	return &requests.GetAgentByEnsDomainRequest{EnsDomain: ensDomain}
}

func (m AgentMapper) ToRegistryAgent(response *responses.AgentResponse) *models.RegistryAgent {
	if response == nil {
		return nil
	}

	addresses := make(map[string]string, len(response.Addresses))
	for addressType, address := range response.Addresses {
		addresses[string(addressType)] = address
	}

	return &models.RegistryAgent{
		ID:                response.ID,
		Name:              response.Name,
		Owner:             response.Owner,
		EnsDomain:         response.EnsDomain,
		Addresses:         addresses,
		Attributes:        response.Attributes,
		CollectionAddress: response.CollectionAddress,
		CollectionTokenId: response.CollectionTokenId,
	}
}
