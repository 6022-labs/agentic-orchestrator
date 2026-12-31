package services

import (
	"context"

	"fmt"
	"maps"
	"strings"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"go.uber.org/zap"
)

type AgentAddressRemovedEventHandler struct {
	*AbstractAgentAddressEventHandler
	logger                             *zap.Logger
	agentCollectionBlockchainRequester interfaces.AgentCollectionBlockchainRequesterInterface
}

func NewAgentAddressRemovedEventHandler(
	logger *zap.Logger,
	agentRepository repositories.AgentRepositoryInterface,
	agentAddressRepository repositories.AgentAddressRepositoryInterface,
	agentCollectionBlockchainRequester interfaces.AgentCollectionBlockchainRequesterInterface,
) *AgentAddressRemovedEventHandler {
	return &AgentAddressRemovedEventHandler{
		AbstractAgentAddressEventHandler: NewAbstractAgentAddressEventHandler(agentRepository, agentAddressRepository),

		logger:                             logger,
		agentCollectionBlockchainRequester: agentCollectionBlockchainRequester,
	}
}

func (handler *AgentAddressRemovedEventHandler) Handle(
	ctx context.Context,
	event *interfaces.AgentAddressRemovedEvent,
) error {
	// Skipped rather than failed: a failing handler retries the block and stalls the whole sync.
	if err := event.ValidateAndSanitize(); err != nil {
		handler.logger.Warn("Skipping invalid AgentAddressRemoved event", zap.Error(err))
		return nil
	}

	handler.logger.Info("Handling AgentAddressRemoved event",
		zap.String("collectionAddress", event.CollectionAddress.Hex()),
		zap.Uint64("tokenId", event.TokenId.Uint64()),
		zap.String("addressType", event.AddressType),
		zap.String("value", event.Value),
	)

	agent, err := handler.agentRepository.GetByCollectionAddressAndCollectionTokenId(ctx,
		strings.ToLower(event.CollectionAddress.Hex()),
		event.TokenId.Uint64(),
	)
	if err != nil {
		return fmt.Errorf("failed to get agent by collection address and token id: %w", err)
	}
	if agent == nil {
		return fmt.Errorf(
			"agent not found for collection %s and token id %d",
			event.CollectionAddress.Hex(),
			event.TokenId.Uint64(),
		)
	}

	agentInformation, err := handler.agentCollectionBlockchainRequester.GetAgentInformation(ctx,
		event.CollectionAddress,
		*event.TokenId,
	)
	if err != nil {
		return fmt.Errorf("failed to get agent information: %w", err)
	}

	addresses := handler.typedAddresses(agentInformation.Addresses)

	currentRows, err := handler.agentAddressRepository.GetAllByAgentId(ctx, agent.ID)
	if err != nil {
		return fmt.Errorf("failed to get agent addresses: %w", err)
	}
	current := map[enums.AddressType]string{}
	for _, row := range currentRows {
		current[row.Type] = row.Address
	}
	if maps.Equal(current, addresses) {
		return nil
	}

	if err := handler.agentAddressRepository.ReplaceAllForAgent(ctx, agent.ID, addresses); err != nil {
		return fmt.Errorf("failed to save agent addresses: %w", err)
	}

	return nil
}
