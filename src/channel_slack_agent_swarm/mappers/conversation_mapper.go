package mappers

import (
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	"github.com/google/uuid"
)

// ConversationMapper builds the swarm requests behind the Slack domain's conversation broker.
type ConversationMapper struct{}

func (m ConversationMapper) ToRegisterAgentRequest(
	collectionAddress string,
	collectionTokenId uint64,
) *requests.RegisterAgentRequest {
	return &requests.RegisterAgentRequest{
		CollectionAddress: collectionAddress,
		CollectionTokenId: collectionTokenId,
	}
}

func (m ConversationMapper) ToRegisterUserRequest(
	displayName string,
) *requests.RegisterUserRequest {
	return &requests.RegisterUserRequest{
		DisplayName: displayName,
	}
}

func (m ConversationMapper) ToRegisterConversationRequest(
	bridgeId uuid.UUID,
	description *string,
	participantIds []uuid.UUID,
) *requests.RegisterConversationRequest {
	return &requests.RegisterConversationRequest{
		BridgeID:       bridgeId,
		Description:    description,
		ParticipantIDs: participantIds,
	}
}

func (m ConversationMapper) ToIngestMessageRequest(
	conversationId uuid.UUID,
	participantId uuid.UUID,
	content string,
) *requests.IngestMessageRequest {
	return &requests.IngestMessageRequest{
		ConversationID: conversationId,
		ParticipantID:  participantId,
		Content:        content,
	}
}

func (m ConversationMapper) ToConversationIdRequest(
	conversationId uuid.UUID,
) *requests.ConversationIdRequest {
	return &requests.ConversationIdRequest{
		ConversationID: conversationId,
	}
}

func (m ConversationMapper) ToConversationParticipantRequest(
	conversationId uuid.UUID,
	participantId uuid.UUID,
) *requests.ConversationParticipantRequest {
	return &requests.ConversationParticipantRequest{
		ConversationID: conversationId,
		ParticipantID:  participantId,
	}
}
