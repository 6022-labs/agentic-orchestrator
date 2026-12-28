package interfaces

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type BrokerConversation struct {
	ID          uuid.UUID
	BridgeId    uuid.UUID
	Description *string
	Status      string
	ConcludedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type BrokerConversationPage struct {
	Page            uint
	ElementsPerPage uint
	TotalElements   uint
	Conversations   []*BrokerConversation
}

type BrokerMessage struct {
	ID             uuid.UUID
	ConversationId uuid.UUID
	ParticipantId  uuid.UUID
	Content        string
	CreatedAt      time.Time
}

type BrokerParticipant struct {
	ID                uuid.UUID
	CollectionAddress *string
	CollectionTokenId *uint64
	EnsDomain         *string
	DisplayName       *string
}

type BrokerPromptTemplate struct {
	CollectionAddress string
	CollectionTokenId uint64
	Key               string
	Content           string
}

type BrokerAgentCardEndpoints struct {
	Responses       string
	ChatCompletions string
}

type BrokerAgentCard struct {
	Protocol        string
	ProtocolVersion string
	Name            string
	EnsDomain       string
	Endpoints       BrokerAgentCardEndpoints
	PaymentMethods  []string
}

type BrokerAgentUrl struct {
	Url string
}

// ConversationBrokerInterface is the gateway's read-side port to the
// conversation broker (conversations, prompt templates, agent cards).
type ConversationBrokerInterface interface {
	ListConversations(
		ctx context.Context,
		page, elementsPerPage *uint,
	) (*BrokerConversationPage, error)
	GetConversation(ctx context.Context, conversationId uuid.UUID) (*BrokerConversation, error)
	GetConversationMessages(ctx context.Context, conversationId uuid.UUID) ([]*BrokerMessage, error)
	ListConversationParticipants(
		ctx context.Context,
		conversationId uuid.UUID,
	) ([]*BrokerParticipant, error)
	ForceConcludeConversation(ctx context.Context, conversationId uuid.UUID) error
	GetAgentPromptTemplate(
		ctx context.Context,
		collectionAddress string,
		collectionTokenId uint64,
		key string,
	) (*BrokerPromptTemplate, error)
	SaveAgentPromptTemplate(
		ctx context.Context,
		collectionAddress string,
		collectionTokenId uint64,
		key, content string,
	) (*BrokerPromptTemplate, error)
	GetAgentCard(ctx context.Context, ensDomain string) (*BrokerAgentCard, error)
	GetAgentUrl(ctx context.Context, ensDomain string) (*BrokerAgentUrl, error)
}
