package requests

import (
	"strings"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
)

type GetAgentPromptTemplateRequest struct {
	AgentCollectionAddress string `uri:"agentCollectionAddress"`
	AgentCollectionTokenId uint64 `uri:"agentCollectionTokenId"`
	Key                    string `uri:"key"`
}

func (r *GetAgentPromptTemplateRequest) ValidateAndSanitize() error {
	r.AgentCollectionAddress = strings.TrimSpace(r.AgentCollectionAddress)
	if !helpers.IsEthAddress(r.AgentCollectionAddress) {
		return errors.NewValidationError("agentCollectionAddress", "must be a 0x-prefixed 20-byte hex address")
	}
	r.AgentCollectionAddress = strings.ToLower(r.AgentCollectionAddress)
	// Token IDs start at 1 on-chain, so 0 can never identify an agent.
	if r.AgentCollectionTokenId == 0 {
		return errors.NewValidationError("agentCollectionTokenId", "must be a positive integer")
	}
	if strings.TrimSpace(r.Key) == "" {
		return errors.NewValidationError("key", "must not be empty")
	}
	return nil
}
