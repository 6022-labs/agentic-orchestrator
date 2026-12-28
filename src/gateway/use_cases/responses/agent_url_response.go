package responses

import "github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"

type AgentUrlResponse struct {
	Url string `json:"url"`
}

func AgentUrlResponseFromBroker(source *interfaces.BrokerAgentUrl) *AgentUrlResponse {
	if source == nil {
		return nil
	}
	return &AgentUrlResponse{
		Url: source.Url,
	}
}
