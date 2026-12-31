package mappings

import (
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/samber/lo"
)

// ExternalAgentCollectionResponse is the registry's generated collection wire shape, named locally to carry mapping.
type ExternalAgentCollectionResponse clients.ResponsesAgentCollectionResponse

func (response *ExternalAgentCollectionResponse) ToDomain() *interfaces.DirectoryAgentCollection {
	if response == nil {
		return nil
	}
	return &interfaces.DirectoryAgentCollection{
		Address: lo.FromPtr(response.Address),
		Name:    lo.FromPtr(response.Name),
		Symbol:  lo.FromPtr(response.Symbol),
	}
}
