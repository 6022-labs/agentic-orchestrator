package responses

import "github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"

type AgentCollectionResponse struct {
	Address string `json:"address"`
	Name    string `json:"name"`
	Symbol  string `json:"symbol"`
}

func AgentCollectionResponseFromDirectory(source *interfaces.DirectoryAgentCollection) *AgentCollectionResponse {
	if source == nil {
		return nil
	}
	return &AgentCollectionResponse{
		Address: source.Address,
		Name:    source.Name,
		Symbol:  source.Symbol,
	}
}
