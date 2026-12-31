package services

import (
	"context"

	"fmt"
	"strings"

	"github.com/6022-labs/agentic-orchestrator/src/agent_identity/repositories"
	agent_identity_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_identity/services/interfaces"
	"go.uber.org/zap"
)

type MintProposalRemovedEventHandler struct {
	logger          *zap.Logger
	agentRepository repositories.AgentRepositoryInterface
}

func NewMintProposalRemovedEventHandler(
	logger *zap.Logger,
	agentRepository repositories.AgentRepositoryInterface,
) *MintProposalRemovedEventHandler {
	return &MintProposalRemovedEventHandler{
		logger:          logger,
		agentRepository: agentRepository,
	}
}

func (handler *MintProposalRemovedEventHandler) Handle(
	ctx context.Context,
	event *agent_identity_interfaces.MintProposalRemovedEvent,
) error {
	handler.logger.Info("Handling MintProposalRemoved event",
		zap.String("collectionAddress", event.CollectionAddress.Hex()),
		zap.Uint64("proposalId", event.ProposalId.Uint64()),
	)

	agent, err := handler.agentRepository.GetNotYetMintedByCollectionAddressAndProposalId(ctx,
		strings.ToLower(event.CollectionAddress.Hex()),
		event.ProposalId.Uint64(),
	)
	if err != nil {
		return err
	}
	if agent == nil {
		handler.logger.Warn(
			"MintProposalRemoved event has no matching agent record; skipping",
			zap.String("collectionAddress", event.CollectionAddress.Hex()),
			zap.Uint64("proposalId", event.ProposalId.Uint64()),
		)
		return nil
	}

	err = handler.agentRepository.Remove(ctx, agent)
	if err != nil {
		return fmt.Errorf("failed to remove agent from proposal: %w", err)
	}

	return nil
}
