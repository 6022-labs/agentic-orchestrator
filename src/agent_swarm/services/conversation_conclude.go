package services

import (
	"context"

	"fmt"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/repositories"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	runtime_common_repositories "github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
	"github.com/google/uuid"
)

type ConversationConclude struct {
	conversationRepository repositories.ConversationRepositoryInterface
	unitOfWorkFactory      runtime_common_interfaces.UnitOfWorkFactoryInterface
}

func NewConversationConclude(
	conversationRepository repositories.ConversationRepositoryInterface,
	unitOfWorkFactory runtime_common_interfaces.UnitOfWorkFactoryInterface,
) *ConversationConclude {
	return &ConversationConclude{
		conversationRepository: conversationRepository,
		unitOfWorkFactory:      unitOfWorkFactory,
	}
}

func (s *ConversationConclude) Conclude(ctx context.Context, conversationId uuid.UUID) (bool, error) {
	exists, concluded, err := s.conclude(ctx, conversationId)
	if err != nil {
		return false, err
	}
	if !exists {
		return false, cb_errors.NewNotFoundError(
			"conversation_not_found",
			"conversation not found: "+conversationId.String(),
		)
	}
	return concluded, nil
}

func (s *ConversationConclude) ConcludeIfExists(ctx context.Context, conversationId uuid.UUID) (bool, error) {
	_, concluded, err := s.conclude(ctx, conversationId)
	return concluded, err
}

// conclude locks the conversation, so it never overwrites a message reopening it at the same time.
func (s *ConversationConclude) conclude(
	ctx context.Context,
	conversationId uuid.UUID,
) (exists bool, concluded bool, err error) {
	unitOfWork, err := s.unitOfWorkFactory.Start(ctx)
	if err != nil {
		return false, false, fmt.Errorf("failed to start the unit of work: %w", err)
	}
	defer func() { _ = unitOfWork.Rollback() }()
	scopedCtx := unitOfWork.Context()

	conversation, err := s.conversationRepository.GetById(
		scopedCtx,
		conversationId,
		runtime_common_repositories.ToLock,
	)
	if err != nil {
		return false, false, fmt.Errorf("failed to load conversation: %w", err)
	}
	if conversation == nil {
		return false, false, nil
	}
	if conversation.Status == enums.ConversationStatusConcluded {
		return true, false, nil
	}

	now := time.Now()
	conversation.Status = enums.ConversationStatusConcluded
	conversation.ConcludedAt = &now
	conversation.UnconcludedAt = nil

	if _, err := s.conversationRepository.Save(scopedCtx, conversation); err != nil {
		return true, false, fmt.Errorf("failed to conclude conversation: %w", err)
	}
	if err := unitOfWork.Commit(); err != nil {
		return true, false, fmt.Errorf("failed to commit the unit of work: %w", err)
	}
	return true, true, nil
}
