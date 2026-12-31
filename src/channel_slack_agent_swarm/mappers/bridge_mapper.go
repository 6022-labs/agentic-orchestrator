package mappers

import (
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/settings"
	"github.com/samber/lo"
)

// BridgeMapper turns the Slack settings into the swarm's bridge.
type BridgeMapper struct{}

func (m BridgeMapper) ToRegisterBridgeRequest(slackSettings *settings.SlackSettings) *requests.RegisterBridgeRequest {
	return &requests.RegisterBridgeRequest{
		ID:   lo.ToPtr(slackSettings.BridgeID),
		Kind: enums.BridgeKindSlack,
	}
}
