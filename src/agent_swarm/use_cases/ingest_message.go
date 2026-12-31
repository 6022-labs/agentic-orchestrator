package use_cases

import (
	"context"
	"fmt"
	"time"

	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_swarm/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/responses"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	runtime_common_repositories "github.com/6022-labs/agentic-orchestrator/src/runtime_common/repositories"
	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
)

type IngestMessageInterface interface {
	Ingest(ctx context.Context, request *requests.IngestMessageRequest) (*responses.ConversationMessageResponse, error)
}

type IngestMessage struct {
	brokerMetrics                 metrics_interfaces.BrokerMetricsInterface
	conversationRepository        repositories.ConversationRepositoryInterface
	participantRepository         repositories.ParticipantRepositoryInterface
	conversationMessageRepository repositories.ConversationMessageRepositoryInterface
	participantRoleResolver       interfaces.ParticipantRoleResolverInterface
	unitOfWorkFactory             runtime_common_interfaces.UnitOfWorkFactoryInterface
}

func NewIngestMessage(
	brokerMetrics metrics_interfaces.BrokerMetricsInterface,
	conversationRepository repositories.ConversationRepositoryInterface,
	participantRepository repositories.ParticipantRepositoryInterface,
	conversationMessageRepository repositories.ConversationMessageRepositoryInterface,
	participantRoleResolver interfaces.ParticipantRoleResolverInterface,
	unitOfWorkFactory runtime_common_interfaces.UnitOfWorkFactoryInterface,
) *IngestMessage {
	return &IngestMessage{
		brokerMetrics:                 brokerMetrics,
		conversationRepository:        conversationRepository,
		participantRepository:         participantRepository,
		conversationMessageRepository: conversationMessageRepository,
		participantRoleResolver:       participantRoleResolver,
		unitOfWorkFactory:             unitOfWorkFactory,
	}
}

func (uc *IngestMessage) Ingest(
	ctx context.Context,
	request *requests.IngestMessageRequest,
) (*responses.ConversationMessageResponse, error) {
	if err := request.Validate(); err != nil {
		return nil, err
	}

	participant, err := uc.participantRepository.GetById(ctx, request.ParticipantID)
	if err != nil {
		return nil, fmt.Errorf("failed to load participant: %w", err)
	}
	if participant == nil {
		return nil, cb_errors.NewNotFoundError(
			"participant_not_found",
			"participant not found: "+request.ParticipantID.String(),
		)
	}

	role, err := uc.participantRoleResolver.Resolve(ctx, participant)
	if err != nil {
		return nil, err
	}
	humanAuthored := uc.isHumanAuthored(role)

	unitOfWork, err := uc.unitOfWorkFactory.Start(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to start the unit of work: %w", err)
	}
	defer func() { _ = unitOfWork.Rollback() }()
	scopedCtx := unitOfWork.Context()

	// Locked, so a concurrent conclude is either seen here and reopened, or waits for the message.
	conversation, err := uc.conversationRepository.GetById(
		scopedCtx,
		request.ConversationID,
		runtime_common_repositories.ToLock,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load conversation: %w", err)
	}
	if conversation == nil {
		return nil, cb_errors.NewNotFoundError(
			"conversation_not_found",
			"conversation not found: "+request.ConversationID.String(),
		)
	}

	// Reopen the conversation when a human posts
	if conversation.Status == enums.ConversationStatusConcluded && humanAuthored {
		now := time.Now()
		conversation.Status = enums.ConversationStatusActive
		conversation.UnconcludedAt = &now
		if _, err := uc.conversationRepository.Save(scopedCtx, conversation); err != nil {
			return nil, fmt.Errorf("failed to reopen concluded conversation: %w", err)
		}
	}

	message := &models.ConversationMessage{
		ConversationID: request.ConversationID,
		ParticipantID:  request.ParticipantID,
		Content:        request.Content,
	}

	saved, err := uc.conversationMessageRepository.Save(scopedCtx, message)
	if err != nil {
		return nil, fmt.Errorf("failed to save message: %w", err)
	}

	if err := unitOfWork.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit the unit of work: %w", err)
	}

	uc.brokerMetrics.RecordMessageIngested(ctx, uc.participantRoleLabel(role))

	return responses.ConversationMessageResponseFromModel(saved), nil
}

// isHumanAuthored covers plain users and the agent NFTs a person holds themselves.
func (uc *IngestMessage) isHumanAuthored(role *enums.ParticipantRole) bool {
	return role == nil || *role == enums.ParticipantRoleHuman
}

func (uc *IngestMessage) participantRoleLabel(role *enums.ParticipantRole) string {
	if role == nil {
		return "unknown"
	}
	return string(*role)
}
