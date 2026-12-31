package mappings

import (
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
)

// ExternalListAgentsResponse is the registry's generated list wire shape, named locally to carry mapping.
type ExternalListAgentsResponse clients.ResponsesListAgentsResponse

func (response *ExternalListAgentsResponse) ToDomain() *interfaces.DirectoryAgentPage {
	if response == nil {
		return nil
	}

	var agents []*interfaces.DirectoryAgent
	if response.Agents != nil {
		agents = make([]*interfaces.DirectoryAgent, len(*response.Agents))
		for i := range *response.Agents {
			agent := ExternalAgentResponse((*response.Agents)[i])
			agents[i] = agent.ToDomain()
		}
	}

	out := &interfaces.DirectoryAgentPage{Agents: agents}
	if response.Page != nil {
		out.Page = uint(*response.Page)
	}
	if response.ElementsPerPage != nil {
		out.ElementsPerPage = uint(*response.ElementsPerPage)
	}
	if response.TotalElements != nil {
		out.TotalElements = uint(*response.TotalElements)
	}
	return out
}
