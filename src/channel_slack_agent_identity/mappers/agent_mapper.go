package mappers

import (
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases/responses"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models/enums"
	"github.com/samber/lo"
)

// AgentMapper turns the identity domain's agent into the Slack bridge's projection of it.
type AgentMapper struct{}

func (m AgentMapper) ToAgentByCollectionTokenIdRequest(
	collectionAddress string,
	collectionTokenId uint64,
) *requests.AgentByCollectionTokenIdRequest {
	return &requests.AgentByCollectionTokenIdRequest{
		AgentCollectionAddress: collectionAddress,
		AgentCollectionTokenId: collectionTokenId,
	}
}

// ToSlackAgent reads the role from attributes, where agents publish it.
func (m AgentMapper) ToSlackAgent(response *responses.AgentResponse) (*models.SlackAgent, error) {
	var role enums.AgentRole
	if err := role.Set(response.Attributes["role"]); err != nil {
		return nil, fmt.Errorf("failed to set agent role: %w", err)
	}

	iconImage, found := response.Images["icon"]

	return &models.SlackAgent{
		Role:              role,
		OwnerWallet:       lo.FromPtr(response.Owner),
		EnsDomain:         response.EnsDomain,
		CollectionTokenId: lo.FromPtr(response.CollectionTokenId),
		CollectionAddress: response.CollectionAddress,
		IconImageCid:      lo.Ternary(found, &iconImage, nil),
	}, nil
}
