package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_identity/mappers"
	common_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
)

// AgentDirectory reads agents from the identity domain, in process.
type AgentDirectory struct {
	getAgent use_cases.GetAgentInterface
	mapper   mappers.AgentMapper
}

func NewAgentDirectory(getAgent use_cases.GetAgentInterface) *AgentDirectory {
	return &AgentDirectory{getAgent: getAgent}
}

func (d *AgentDirectory) GetAgent(
	ctx context.Context,
	collectionAddress string,
	collectionTokenId uint64,
) (*models.SlackAgent, error) {
	response, err := d.getAgent.Get(
		ctx,
		d.mapper.ToAgentByCollectionTokenIdRequest(collectionAddress, collectionTokenId),
	)
	var notFoundError *common_errors.NotFoundError
	if errors.As(err, &notFoundError) {
		return nil, fmt.Errorf("agent %s/%d not found", collectionAddress, collectionTokenId)
	}
	if err != nil {
		// %v hides the type: an identity validation error must not read as a bad Slack command.
		return nil, fmt.Errorf("agent identity failed: %v", err)
	}

	return d.mapper.ToSlackAgent(response)
}
