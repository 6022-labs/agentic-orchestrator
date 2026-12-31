package responses

import "github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"

// AgentCardResponse mirrors an agent node's /.well-known/6022 card.
type AgentCardResponse struct {
	Protocol        string                     `json:"protocol"`
	ProtocolVersion string                     `json:"protocolVersion"`
	Name            string                     `json:"name"`
	EnsDomain       string                     `json:"ensDomain,omitempty"`
	Endpoints       AgentCardEndpointsResponse `json:"endpoints"`
	PaymentMethods  []string                   `json:"paymentMethods,omitempty"`
}

type AgentCardEndpointsResponse struct {
	Responses       string `json:"responses,omitempty"`
	ChatCompletions string `json:"chatCompletions,omitempty"`
}

func AgentCardResponseFromBroker(source *interfaces.BrokerAgentCard) *AgentCardResponse {
	if source == nil {
		return nil
	}
	return &AgentCardResponse{
		Protocol:        source.Protocol,
		ProtocolVersion: source.ProtocolVersion,
		Name:            source.Name,
		EnsDomain:       source.EnsDomain,
		Endpoints: AgentCardEndpointsResponse{
			Responses:       source.Endpoints.Responses,
			ChatCompletions: source.Endpoints.ChatCompletions,
		},
		PaymentMethods: source.PaymentMethods,
	}
}
