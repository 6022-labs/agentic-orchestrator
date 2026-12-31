package schema

import (
	agent_identity_models "github.com/6022-labs/agentic-orchestrator/src/agent_identity/models"
	agent_swarm_models "github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	channel_slack_models "github.com/6022-labs/agentic-orchestrator/src/channel_slack/models"
	runtime_common_models "github.com/6022-labs/agentic-orchestrator/src/runtime_common/models"
)

// Models lists every persisted model; the migrations must create a table for each.
var Models = []any{
	&agent_identity_models.Agent{},
	&agent_identity_models.AgentAddress{},
	&agent_identity_models.AgentCollection{},
	&agent_identity_models.SyncCheckpoint{},
	&agent_swarm_models.Bridge{},
	&agent_swarm_models.Participant{},
	&agent_swarm_models.Conversation{},
	&agent_swarm_models.ConversationParticipant{},
	&agent_swarm_models.ConversationMemoryBinding{},
	&agent_swarm_models.ConversationMessage{},
	&agent_swarm_models.AgentPromptTemplate{},
	&runtime_common_models.Lease{},
	&channel_slack_models.SlackUser{},
	&channel_slack_models.SlackAgent{},
	&channel_slack_models.SlackChannel{},
	&channel_slack_models.SlackConversation{},
	&channel_slack_models.SlackMessage{},
}
