package services

import (
	"context"

	"fmt"
	"strings"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/repositories"
	agent_identity_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"go.uber.org/zap"
)

type AgentImageRemovedEventHandler struct {
	logger          *zap.Logger
	agentRepository repositories.AgentRepositoryInterface
}

func NewAgentImageRemovedEventHandler(
	logger *zap.Logger,
	agentRepository repositories.AgentRepositoryInterface,
) *AgentImageRemovedEventHandler {
	return &AgentImageRemovedEventHandler{
		logger:          logger,
		agentRepository: agentRepository,
	}
}

func (handler *AgentImageRemovedEventHandler) Handle(
	ctx context.Context,
	event *agent_identity_interfaces.AgentImageRemovedEvent,
) error {
	handler.logger.Info("Handling AgentImageRemoved event",
		zap.String("agentCollection", event.CollectionAddress.Hex()),
		zap.Uint64("agentId", event.TokenId.Uint64()),
		zap.String("key", event.Key.Hex()),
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
		return nil
	}

	delete(agent.Images, event.Key.String())

	_, err = handler.agentRepository.Save(ctx, agent)
	if err != nil {
		return fmt.Errorf("failed to update agent: %w", err)
	}

	return nil
}
