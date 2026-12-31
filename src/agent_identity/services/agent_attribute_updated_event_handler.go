package services

import (
	"context"

	"fmt"
	"strings"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/repositories"
	agent_identity_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"go.uber.org/zap"
)

type AgentAttributeUpdatedEventHandler struct {
	logger          *zap.Logger
	agentRepository repositories.AgentRepositoryInterface
}

func NewAgentAttributeUpdatedEventHandler(
	logger *zap.Logger,
	agentRepository repositories.AgentRepositoryInterface,
) *AgentAttributeUpdatedEventHandler {
	return &AgentAttributeUpdatedEventHandler{
		logger:          logger,
		agentRepository: agentRepository,
	}
}

func (handler *AgentAttributeUpdatedEventHandler) Handle(
	ctx context.Context,
	event *agent_identity_interfaces.AgentAttributeUpdatedEvent,
) error {
	handler.logger.Info("Handling AgentAttributeUpdated event",
		zap.String("collectionAddress", event.CollectionAddress.Hex()),
		zap.Uint64("tokenId", event.TokenId.Uint64()),
		zap.String("key", event.Key.String()),
		zap.String("newValue", event.NewValue),
		zap.String("oldValue", event.OldValue),
	)

	agent, err := handler.agentRepository.GetByCollectionAddressAndCollectionTokenId(ctx,
		strings.ToLower(event.CollectionAddress.Hex()),
		event.TokenId.Uint64(),
	)
	if err != nil {
		return fmt.Errorf(
			"failed to get agent by collection %s and id %s: %w",
			event.CollectionAddress.Hex(),
			event.TokenId.String(),
			err,
		)
	}
	if agent == nil {
		return fmt.Errorf(
			"agent not found for collection %s and id %s",
			event.CollectionAddress.Hex(),
			event.TokenId.String(),
		)
	}

	if agent.Attributes == nil {
		agent.Attributes = make(map[string]string)
	}

	agent.Attributes[event.Key.String()] = event.NewValue

	_, err = handler.agentRepository.Save(ctx, agent)
	if err != nil {
		return fmt.Errorf("failed to update agent: %w", err)
	}

	return nil
}
