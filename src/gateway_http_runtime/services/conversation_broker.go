package services

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/helpers"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/mappings"
	"github.com/google/uuid"
)

const jsonContentType = "application/json"

type ConversationBroker struct {
	client clients.ClientWithResponsesInterface
}

func NewConversationBroker(client clients.ClientWithResponsesInterface) *ConversationBroker {
	return &ConversationBroker{client: client}
}

func (r *ConversationBroker) brokerUnavailable(cause error) error {
	return errors.NewUnavailableError("conversation_broker_unavailable", "conversation broker is unavailable", cause)
}

func (r *ConversationBroker) ListConversations(
	ctx context.Context,
	page, elementsPerPage *uint,
) (*interfaces.BrokerConversationPage, error) {
	params := &clients.GetConversationsParams{}
	if page != nil {
		value := int(*page)
		params.Page = &value
	}
	if elementsPerPage != nil {
		value := int(*elementsPerPage)
		params.ElementsPerPage = &value
	}

	rsp, err := r.client.GetConversationsWithResponse(ctx, params)
	if err != nil {
		return nil, r.brokerUnavailable(err)
	}
	if rsp.JSON200 == nil {
		return nil, r.brokerUnavailable(helpers.UnexpectedStatusError(rsp.StatusCode(), rsp.Body))
	}

	return (*mappings.ExternalListConversationsResponse)(rsp.JSON200).ToDomain(), nil
}

func (r *ConversationBroker) GetConversation(
	ctx context.Context,
	conversationId uuid.UUID,
) (*interfaces.BrokerConversation, error) {
	rsp, err := r.client.GetConversationsIdWithResponse(ctx, conversationId.String())
	if err != nil {
		return nil, r.brokerUnavailable(err)
	}
	if rsp.StatusCode() == http.StatusNotFound {
		return nil, errors.NewNotFoundError("conversation_not_found", "conversation not found")
	}
	if rsp.JSON200 == nil {
		return nil, r.brokerUnavailable(helpers.UnexpectedStatusError(rsp.StatusCode(), rsp.Body))
	}

	return (*mappings.ExternalConversationResponse)(rsp.JSON200).ToDomain(), nil
}

func (r *ConversationBroker) GetConversationMessages(
	ctx context.Context,
	conversationId uuid.UUID,
) ([]*interfaces.BrokerMessage, error) {
	rsp, err := r.client.GetConversationsIdMessagesWithResponse(ctx, conversationId.String())
	if err != nil {
		return nil, r.brokerUnavailable(err)
	}
	if rsp.StatusCode() == http.StatusNotFound {
		return nil, errors.NewNotFoundError("conversation_not_found", "conversation not found")
	}
	if rsp.JSON200 == nil {
		return nil, r.brokerUnavailable(helpers.UnexpectedStatusError(rsp.StatusCode(), rsp.Body))
	}

	messages := make([]*interfaces.BrokerMessage, len(*rsp.JSON200))
	for i := range *rsp.JSON200 {
		external := mappings.ExternalMessageResponse((*rsp.JSON200)[i])
		messages[i] = external.ToDomain()
	}
	return messages, nil
}

func (r *ConversationBroker) ListConversationParticipants(
	ctx context.Context,
	conversationId uuid.UUID,
) ([]*interfaces.BrokerParticipant, error) {
	rsp, err := r.client.GetConversationsIdParticipantsWithResponse(ctx, conversationId.String())
	if err != nil {
		return nil, r.brokerUnavailable(err)
	}
	if rsp.StatusCode() == http.StatusNotFound {
		return nil, errors.NewNotFoundError("conversation_not_found", "conversation not found")
	}
	if rsp.JSON200 == nil {
		return nil, r.brokerUnavailable(helpers.UnexpectedStatusError(rsp.StatusCode(), rsp.Body))
	}

	participants := make([]*interfaces.BrokerParticipant, len(*rsp.JSON200))
	for i := range *rsp.JSON200 {
		external := mappings.ExternalParticipantResponse((*rsp.JSON200)[i])
		participants[i] = external.ToDomain()
	}
	return participants, nil
}

func (r *ConversationBroker) ForceConcludeConversation(ctx context.Context, conversationId uuid.UUID) error {
	rsp, err := r.client.PostConversationsIdForceConcludeWithResponse(ctx, conversationId.String())
	if err != nil {
		return r.brokerUnavailable(err)
	}
	if rsp.StatusCode() == http.StatusNotFound {
		return errors.NewNotFoundError("conversation_not_found", "conversation not found")
	}
	if rsp.StatusCode() != http.StatusNoContent {
		return r.brokerUnavailable(helpers.UnexpectedStatusError(rsp.StatusCode(), rsp.Body))
	}
	return nil
}

func (r *ConversationBroker) GetAgentPromptTemplate(
	ctx context.Context,
	collectionAddress string,
	collectionTokenId uint64,
	key string,
) (*interfaces.BrokerPromptTemplate, error) {
	rsp, err := r.client.GetAgentsCollectionAddressCollectionTokenIdPromptTemplatesKeyWithResponse(
		ctx,
		collectionAddress,
		strconv.FormatUint(collectionTokenId, 10),
		key,
	)
	if err != nil {
		return nil, r.brokerUnavailable(err)
	}
	if rsp.StatusCode() == http.StatusBadRequest {
		return nil, helpers.ToValidationError(rsp.Body)
	}
	if rsp.StatusCode() == http.StatusNotFound {
		return nil, errors.NewNotFoundError("prompt_template_not_found", "prompt template not found")
	}
	if rsp.JSON200 == nil {
		return nil, r.brokerUnavailable(helpers.UnexpectedStatusError(rsp.StatusCode(), rsp.Body))
	}

	return (*mappings.ExternalPromptTemplateResponse)(rsp.JSON200).ToDomain(), nil
}

func (r *ConversationBroker) SaveAgentPromptTemplate(
	ctx context.Context,
	collectionAddress string,
	collectionTokenId uint64,
	key, content string,
) (*interfaces.BrokerPromptTemplate, error) {
	body, err := json.Marshal(map[string]string{"content": content})
	if err != nil {
		return nil, err
	}

	rsp, err := r.client.PostAgentsCollectionAddressCollectionTokenIdPromptTemplatesKeyWithBodyWithResponse(
		ctx,
		collectionAddress,
		strconv.FormatUint(collectionTokenId, 10),
		key,
		jsonContentType,
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, r.brokerUnavailable(err)
	}
	if rsp.StatusCode() == http.StatusBadRequest {
		return nil, helpers.ToValidationError(rsp.Body)
	}
	if rsp.StatusCode() == http.StatusNotFound {
		return nil, errors.NewNotFoundError("agent_not_found", "agent not found")
	}
	if rsp.JSON200 == nil {
		return nil, r.brokerUnavailable(helpers.UnexpectedStatusError(rsp.StatusCode(), rsp.Body))
	}

	return (*mappings.ExternalPromptTemplateResponse)(rsp.JSON200).ToDomain(), nil
}

func (r *ConversationBroker) GetAgentCard(
	ctx context.Context,
	ensDomain string,
) (*interfaces.BrokerAgentCard, error) {
	rsp, err := r.client.GetRemoteAgentsEnsDomainCardWithResponse(ctx, ensDomain)
	if err != nil {
		return nil, err
	}
	if rsp.JSON200 == nil {
		return nil, helpers.UnexpectedStatusError(rsp.StatusCode(), rsp.Body)
	}

	return (*mappings.ExternalAgentCardResponse)(rsp.JSON200).ToDomain(), nil
}

func (r *ConversationBroker) GetAgentUrl(
	ctx context.Context,
	ensDomain string,
) (*interfaces.BrokerAgentUrl, error) {
	rsp, err := r.client.GetRemoteAgentsEnsDomainUrlWithResponse(ctx, ensDomain)
	if err != nil {
		return nil, err
	}
	if rsp.JSON200 == nil {
		return nil, helpers.UnexpectedStatusError(rsp.StatusCode(), rsp.Body)
	}

	return (*mappings.ExternalAgentUrlResponse)(rsp.JSON200).ToDomain(), nil
}
