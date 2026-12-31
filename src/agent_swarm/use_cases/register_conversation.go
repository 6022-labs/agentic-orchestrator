package use_cases

import (
	"context"
	"fmt"

	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/agent_swarm/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/models"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/repositories"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/responses"
	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	runtime_common_interfaces "github.com/6022-labs/agentic-orchestrator/src/runtime_common/services/interfaces"
)

type RegisterConversationInterface interface {
	Register(
		ctx context.Context,
		request *requests.RegisterConversationRequest,
	) (*responses.ConversationResponse, error)
}

type RegisterConversation struct {
	brokerMetrics                     metrics_interfaces.BrokerMetricsInterface
	bridgeRepository                  repositories.BridgeRepositoryInterface
	conversationRepository            repositories.ConversationRepositoryInterface
	conversationParticipantRepository repositories.ConversationParticipantRepositoryInterface
	participantRepository             repositories.ParticipantRepositoryInterface
	unitOfWorkFactory                 runtime_common_interfaces.UnitOfWorkFactoryInterface
}

func NewRegisterConversation(
	brokerMetrics metrics_interfaces.BrokerMetricsInterface,
	bridgeRepository repositories.BridgeRepositoryInterface,
	conversationRepository repositories.ConversationRepositoryInterface,
	conversationParticipantRepository repositories.ConversationParticipantRepositoryInterface,
	participantRepository repositories.ParticipantRepositoryInterface,
	unitOfWorkFactory runtime_common_interfaces.UnitOfWorkFactoryInterface,
) *RegisterConversation {
	return &RegisterConversation{
		brokerMetrics:                     brokerMetrics,
		bridgeRepository:                  bridgeRepository,
		conversationRepository:            conversationRepository,
		conversationParticipantRepository: conversationParticipantRepository,
		participantRepository:             participantRepository,
		unitOfWorkFactory:                 unitOfWorkFactory,
	}
}

func (uc *RegisterConversation) Register(
	ctx context.Context,
	request *requests.RegisterConversationRequest,
) (*responses.ConversationResponse, error) {
	if err := request.Validate(); err != nil {
		return nil, err
	}

	bridge, err := uc.bridgeRepository.GetById(ctx, request.BridgeID)
	if err != nil {
		return nil, fmt.Errorf("failed to load bridge: %w", err)
	}
	if bridge == nil {
		return nil, cb_errors.NewNotFoundError("bridge_not_found", "bridge not found: "+request.BridgeID.String())
	}

	for _, pid := range request.ParticipantIDs {
		participant, err := uc.participantRepository.GetById(ctx, pid)
		if err != nil {
			return nil, fmt.Errorf("failed to load participant %s: %w", pid, err)
		}
		if participant == nil {
			return nil, cb_errors.NewNotFoundError("participant_not_found", "participant not found: "+pid.String())
		}
	}

	unitOfWork, err := uc.unitOfWorkFactory.Start(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to start the unit of work: %w", err)
	}
	defer func() { _ = unitOfWork.Rollback() }()

	conversation := &models.Conversation{
		BridgeID:    request.BridgeID,
		Description: request.Description,
	}
	saved, err := uc.conversationRepository.Save(unitOfWork.Context(), conversation)
	if err != nil {
		return nil, fmt.Errorf("failed to save conversation: %w", err)
	}

	for _, pid := range request.ParticipantIDs {
		link := &models.ConversationParticipant{
			ConversationID: saved.ID,
			ParticipantID:  pid,
		}
		if _, err := uc.conversationParticipantRepository.Save(unitOfWork.Context(), link); err != nil {
			return nil, fmt.Errorf("failed to attach participant %s: %w", pid, err)
		}
	}

	if err := unitOfWork.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit the unit of work: %w", err)
	}

	uc.brokerMetrics.RecordConversationStarted(ctx)

	return responses.ConversationResponseFromModel(saved), nil
}
