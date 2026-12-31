package responses

import "github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"

// ListAgentsResponse is returned when listing agents
// It contains pagination information and the agents themselves.
type ListAgentsResponse struct {
	PaginateResponse
	Agents []*AgentResponse `json:"agents"`
}

func ListAgentsResponseFromDirectory(source *interfaces.DirectoryAgentPage) *ListAgentsResponse {
	if source == nil {
		return nil
	}
	// A missing list stays null in the JSON, as the runtime sent it.
	var agents []*AgentResponse
	if source.Agents != nil {
		agents = make([]*AgentResponse, len(source.Agents))
		for i, item := range source.Agents {
			agents[i] = AgentResponseFromDirectory(item)
		}
	}

	return &ListAgentsResponse{
		PaginateResponse: PaginateResponse{
			Page:            source.Page,
			ElementsPerPage: source.ElementsPerPage,
			TotalElements:   source.TotalElements,
		},
		Agents: agents,
	}
}
