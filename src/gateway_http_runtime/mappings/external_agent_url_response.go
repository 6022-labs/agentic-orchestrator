package mappings

import (
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/samber/lo"
)

// ExternalAgentUrlResponse is the broker's generated agent-url wire shape, named locally to carry mapping.
type ExternalAgentUrlResponse clients.ResponsesAgentUrlResponse

func (url *ExternalAgentUrlResponse) ToDomain() *interfaces.BrokerAgentUrl {
	if url == nil {
		return nil
	}

	return &interfaces.BrokerAgentUrl{
		Url: lo.FromPtr(url.Url),
	}
}
