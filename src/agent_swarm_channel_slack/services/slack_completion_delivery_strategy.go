package services

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_channel_slack/mappers"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases"
)

// SlackCompletionDeliveryStrategy hands completions to the Slack bridge, in process.
type SlackCompletionDeliveryStrategy struct {
	postBrokerCompletionToSlack use_cases.PostBrokerCompletionToSlackInterface
	mapper                      mappers.CompletionMapper
}

func NewSlackCompletionDeliveryStrategy(
	postBrokerCompletionToSlack use_cases.PostBrokerCompletionToSlackInterface,
) *SlackCompletionDeliveryStrategy {
	return &SlackCompletionDeliveryStrategy{
		postBrokerCompletionToSlack: postBrokerCompletionToSlack,
	}
}

func (s *SlackCompletionDeliveryStrategy) Kind() enums.BridgeKind {
	return enums.BridgeKindSlack
}

func (s *SlackCompletionDeliveryStrategy) Deliver(
	ctx context.Context,
	conversation *models.Conversation,
	agent *models.Participant,
	content string,
) error {
	request, err := s.mapper.ToPostBrokerCompletionToSlackRequest(conversation, agent, content)
	if err != nil {
		return err
	}

	return s.postBrokerCompletionToSlack.Post(ctx, request)
}
