package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
)

const AgentAccessForbiddenCode = "agent_access_forbidden"

// AgentAccessVerifier mirrors the on-chain AgentCollectionV1 access rule against the Transfer-synced registry.
type AgentAccessVerifier struct {
	agentDirectory interfaces.AgentDirectoryInterface
}

func NewAgentAccessVerifier(agentDirectory interfaces.AgentDirectoryInterface) *AgentAccessVerifier {
	return &AgentAccessVerifier{agentDirectory: agentDirectory}
}

func (v *AgentAccessVerifier) EnsureAccess(
	ctx context.Context,
	callerId string,
	agentCollectionAddress string,
	agentCollectionTokenId uint64,
) error {
	agentCollectionAddress = strings.ToLower(agentCollectionAddress)
	agent, err := v.agentDirectory.GetAgent(ctx, agentCollectionAddress, agentCollectionTokenId)
	if err != nil {
		return errors.NewUnavailableError("agent_registry_unavailable", "agent registry is unavailable", err)
	}
	if agent == nil {
		return errors.NewNotFoundError(
			"agent_not_found",
			fmt.Sprintf("agent not found: %s/%d", agentCollectionAddress, agentCollectionTokenId),
		)
	}

	if !v.hasAccess(agent, callerId) {
		return errors.NewForbiddenError(
			AgentAccessForbiddenCode,
			"wallet is neither the owner nor an address of this agent",
		)
	}

	return nil
}

// hasAccess ignores blank addresses, so an unminted agent without an evm wallet admits nobody.
func (v *AgentAccessVerifier) hasAccess(agent *interfaces.DirectoryAgent, callerId string) bool {
	if agent.Owner != nil && *agent.Owner != "" && helpers.NormalizeCallerId(*agent.Owner) == callerId {
		return true
	}
	agentEvmAddress := agent.Addresses[enums.AddressTypeEvm.String()]
	return agentEvmAddress != "" && helpers.NormalizeCallerId(agentEvmAddress) == callerId
}
