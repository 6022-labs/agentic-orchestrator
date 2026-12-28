package mappings

import (
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/helpers"
	"github.com/samber/lo"
)

// ExternalAgentResponse is the registry's generated agent wire shape, named locally to carry mapping.
type ExternalAgentResponse clients.ResponsesAgentResponse

func (response *ExternalAgentResponse) ToDomain() *interfaces.DirectoryAgent {
	if response == nil {
		return nil
	}

	return &interfaces.DirectoryAgent{
		ID:                helpers.ParseUuid(response.Id),
		Name:              lo.FromPtr(response.Name),
		Owner:             response.Owner,
		Creator:           lo.FromPtr(response.Creator),
		Images:            lo.FromPtr(response.Images),
		CloneOf:           helpers.IntToUint64Ptr(response.CloneOf),
		Attributes:        lo.FromPtr(response.Attributes),
		EnsDomain:         lo.FromPtr(response.EnsDomain),
		Addresses:         lo.FromPtr(response.Addresses),
		ProposalId:        helpers.IntToUint64Ptr(response.ProposalId),
		CollectionTokenId: helpers.IntToUint64Ptr(response.CollectionTokenId),
		CollectionAddress: lo.FromPtr(response.CollectionAddress),
	}
}
