package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
)

// ConversationCompletionDeliveryStrategyInterface delivers agent completions to one kind of bridge.
// Each bridge provides its own into the "conversation_completion_delivery_strategies" dig group.
type ConversationCompletionDeliveryStrategyInterface interface {
	Kind() enums.BridgeKind
	Deliver(ctx context.Context, conversation *models.Conversation, agent *models.Participant, content string) error
}
