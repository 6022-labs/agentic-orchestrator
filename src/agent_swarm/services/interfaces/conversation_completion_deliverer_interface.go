package interfaces

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
)

// ConversationCompletionDelivererInterface sends an agent completion back to the bridge its conversation came from.
type ConversationCompletionDelivererInterface interface {
	// CanDeliver tells whether a strategy handles the bridge's kind: a disabled channel registers none.
	CanDeliver(bridge *models.Bridge) bool
	// Deliver fails when no strategy handles the bridge's kind, or when the delivery times out.
	Deliver(
		ctx context.Context,
		bridge *models.Bridge,
		conversation *models.Conversation,
		agent *models.Participant,
		content string,
	) error
}
