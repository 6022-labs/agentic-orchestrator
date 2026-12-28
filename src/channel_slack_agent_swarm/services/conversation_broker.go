package services

import (
	"context"
	"fmt"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_agent_swarm/mappers"
	"github.com/google/uuid"
	"go.uber.org/dig"
)

// ConversationBroker drives the swarm's conversations from Slack, in process.
type ConversationBroker struct {
	params ConversationBrokerParams
	mapper mappers.ConversationMapper
}

type ConversationBrokerParams struct {
	dig.In

	RegisterAgent        use_cases.RegisterAgentInterface
	RegisterUser         use_cases.RegisterUserInterface
	RegisterConversation use_cases.RegisterConversationInterface
	IngestMessage        use_cases.IngestMessageInterface
	ForceConclude        use_cases.ForceConcludeInterface
	AttachParticipant    use_cases.AttachParticipantInterface
	DetachParticipant    use_cases.DetachParticipantInterface
}

func NewConversationBroker(params ConversationBrokerParams) *ConversationBroker {
	return &ConversationBroker{params: params}
}

func (b *ConversationBroker) RegisterAgent(
	ctx context.Context,
	collectionAddress string,
	collectionTokenId uint64,
) (uuid.UUID, error) {
	participant, err := b.params.RegisterAgent.Register(
		ctx,
		b.mapper.ToRegisterAgentRequest(collectionAddress, collectionTokenId),
	)
	if err != nil {
		return uuid.Nil, b.hideType(err)
	}
	return participant.ID, nil
}

func (b *ConversationBroker) RegisterUser(ctx context.Context, displayName string) (uuid.UUID, error) {
	participant, err := b.params.RegisterUser.Register(
		ctx,
		b.mapper.ToRegisterUserRequest(displayName),
	)
	if err != nil {
		return uuid.Nil, b.hideType(err)
	}
	return participant.ID, nil
}

func (b *ConversationBroker) RegisterConversation(
	ctx context.Context,
	bridgeId uuid.UUID,
	description *string,
	participantIds []uuid.UUID,
) (uuid.UUID, error) {
	conversation, err := b.params.RegisterConversation.Register(
		ctx,
		b.mapper.ToRegisterConversationRequest(bridgeId, description, participantIds),
	)
	if err != nil {
		return uuid.Nil, b.hideType(err)
	}
	return conversation.ID, nil
}

func (b *ConversationBroker) IngestMessage(
	ctx context.Context,
	conversationId uuid.UUID,
	participantId uuid.UUID,
	content string,
) (uuid.UUID, error) {
	message, err := b.params.IngestMessage.Ingest(
		ctx,
		b.mapper.ToIngestMessageRequest(conversationId, participantId, content),
	)
	if err != nil {
		return uuid.Nil, b.hideType(err)
	}
	return message.ID, nil
}

func (b *ConversationBroker) ForceConcludeConversation(ctx context.Context, conversationId uuid.UUID) error {
	return b.hideType(
		b.params.ForceConclude.Conclude(ctx, b.mapper.ToConversationIdRequest(conversationId)),
	)
}

func (b *ConversationBroker) AttachParticipant(
	ctx context.Context,
	conversationId uuid.UUID,
	participantId uuid.UUID,
) error {
	return b.hideType(
		b.params.AttachParticipant.Attach(
			ctx,
			b.mapper.ToConversationParticipantRequest(conversationId, participantId),
		),
	)
}

func (b *ConversationBroker) DetachParticipant(
	ctx context.Context,
	conversationId uuid.UUID,
	participantId uuid.UUID,
) error {
	return b.hideType(
		b.params.DetachParticipant.Detach(
			ctx,
			b.mapper.ToConversationParticipantRequest(conversationId, participantId),
		),
	)
}

// hideType keeps a broker validation error from reading as an invalid Slack command.
func (b *ConversationBroker) hideType(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("conversation broker failed: %v", err)
}
