package services

import (
	"context"

	"fmt"
	"strings"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/repositories"
	agent_identity_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"go.uber.org/zap"
)

type AgentImageUpdatedEventHandler struct {
	logger          *zap.Logger
	agentRepository repositories.AgentRepositoryInterface
}

func NewAgentImageUpdatedEventHandler(
	logger *zap.Logger,
	agentRepository repositories.AgentRepositoryInterface,
) *AgentImageUpdatedEventHandler {
	return &AgentImageUpdatedEventHandler{
		logger:          logger,
		agentRepository: agentRepository,
	}
}

func (handler *AgentImageUpdatedEventHandler) Handle(
	ctx context.Context,
	event *agent_identity_interfaces.AgentImageUpdatedEvent,
) error {
	handler.logger.Info("Handling AgentImageUpdated event",
		zap.String("agentCollection", event.CollectionAddress.Hex()),
		zap.Uint64("agentId", event.TokenId.Uint64()),
		zap.String("key", event.Key.Hex()),
		zap.String("oldValue", event.OldValue),
		zap.String("newValue", event.NewValue),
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

	if agent.Images == nil {
		agent.Images = make(map[string]string)
	}

	agent.Images[event.Key.String()] = event.NewValue

	_, err = handler.agentRepository.Save(ctx, agent)
	if err != nil {
		return fmt.Errorf("failed to update agent: %w", err)
	}

	return nil
}
