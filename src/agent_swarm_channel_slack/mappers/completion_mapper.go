package mappers

import (
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
)

// CompletionMapper turns an agent's completion into the Slack post that shows it.
type CompletionMapper struct{}

func (m CompletionMapper) ToPostBrokerCompletionToSlackRequest(
	conversation *models.Conversation,
	agent *models.Participant,
	content string,
) (*requests.PostBrokerCompletionToSlackRequest, error) {
	if agent.CollectionAddress == nil || agent.CollectionTokenId == nil {
		return nil, fmt.Errorf("participant %s is not an agent (missing on-chain identity)", agent.ID)
	}

	return &requests.PostBrokerCompletionToSlackRequest{
		ConversationId:    conversation.ID,
		CollectionAddress: *agent.CollectionAddress,
		CollectionTokenId: *agent.CollectionTokenId,
		Content:           content,
	}, nil
}
