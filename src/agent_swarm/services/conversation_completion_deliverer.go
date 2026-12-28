package services

import (
	"context"
	"fmt"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/settings"
	"go.uber.org/dig"
)

// ConversationCompletionDeliverer picks the delivery strategy of the bridge's kind.
type ConversationCompletionDeliverer struct {
	timeout    time.Duration
	strategies map[enums.BridgeKind]interfaces.ConversationCompletionDeliveryStrategyInterface
}

type ConversationCompletionDelivererParams struct {
	dig.In

	CompletionDeliverySettings *settings.CompletionDeliverySettings

	Strategies []interfaces.ConversationCompletionDeliveryStrategyInterface `group:"conversation_completion_delivery_strategies"`
}

func NewConversationCompletionDeliverer(
	params ConversationCompletionDelivererParams,
) (*ConversationCompletionDeliverer, error) {
	strategies := make(
		map[enums.BridgeKind]interfaces.ConversationCompletionDeliveryStrategyInterface,
		len(params.Strategies),
	)
	for _, strategy := range params.Strategies {
		if _, exists := strategies[strategy.Kind()]; exists {
			return nil, fmt.Errorf("duplicate completion delivery strategy for bridge kind %s", strategy.Kind())
		}
		strategies[strategy.Kind()] = strategy
	}

	return &ConversationCompletionDeliverer{
		timeout:    time.Duration(params.CompletionDeliverySettings.TimeoutSeconds) * time.Second,
		strategies: strategies,
	}, nil
}

func (d *ConversationCompletionDeliverer) CanDeliver(bridge *models.Bridge) bool {
	_, exists := d.strategies[bridge.Kind]
	return exists
}

func (d *ConversationCompletionDeliverer) Deliver(
	ctx context.Context,
	bridge *models.Bridge,
	conversation *models.Conversation,
	agent *models.Participant,
	content string,
) error {
	strategy, exists := d.strategies[bridge.Kind]
	if !exists {
		return fmt.Errorf("no completion delivery strategy for bridge kind %s", bridge.Kind)
	}

	ctx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()

	return strategy.Deliver(ctx, conversation, agent, content)
}
