package agent_swarm_mvc

import (
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc"
	"github.com/gofiber/fiber/v3"
)

const (
	LIST_CONVERSATIONS_ENDPOINT             = "/conversations"
	GET_CONVERSATION_ENDPOINT               = "/conversations/:id"
	FORCE_CONCLUDE_ENDPOINT                 = "/conversations/:id/force-conclude"
	LIST_CONVERSATION_PARTICIPANTS_ENDPOINT = "/conversations/:id/participants"
	GET_CONVERSATION_MESSAGES_ENDPOINT      = "/conversations/:id/messages"
)

type ConversationsController struct {
	errorWriter                  *mvc.ErrorWriter
	getConversation              use_cases.GetConversationInterface
	listConversations            use_cases.ListConversationsInterface
	getConversationMessages      use_cases.GetConversationMessagesInterface
	listConversationParticipants use_cases.ListConversationParticipantsInterface
	forceConclude                use_cases.ForceConcludeInterface
}

func NewConversationsController(
	errorWriter *mvc.ErrorWriter,
	getConversation use_cases.GetConversationInterface,
	listConversations use_cases.ListConversationsInterface,
	getConversationMessages use_cases.GetConversationMessagesInterface,
	listConversationParticipants use_cases.ListConversationParticipantsInterface,
	forceConclude use_cases.ForceConcludeInterface,
) *ConversationsController {
	return &ConversationsController{
		errorWriter:                  errorWriter,
		getConversation:              getConversation,
		listConversations:            listConversations,
		getConversationMessages:      getConversationMessages,
		listConversationParticipants: listConversationParticipants,
		forceConclude:                forceConclude,
	}
}

func (c *ConversationsController) InitRoutes(app fiber.Router) {
	app.Get(LIST_CONVERSATIONS_ENDPOINT, c.List)
	app.Get(GET_CONVERSATION_ENDPOINT, c.Get)
	app.Post(FORCE_CONCLUDE_ENDPOINT, c.ForceConclude)
	app.Get(LIST_CONVERSATION_PARTICIPANTS_ENDPOINT, c.ListParticipants)
	app.Get(GET_CONVERSATION_MESSAGES_ENDPOINT, c.GetMessages)
}

// @Summary List Conversations
// @Description Returns conversations sorted by most recently updated, paginated.
// @Tags Conversations
// @Produce json
// @Param page query int false "Page (1-based)"
// @Param elementsPerPage query int false "Elements per page (max 100)"
// @Success 200 {object} responses.ListConversationsResponse
// @Failure 400 {object} errors.BadRequestError "invalid_query"
// @Failure 500 {object} errors.InternalError "internal_error"
// @Router /conversations [get]
func (c *ConversationsController) List(ctx fiber.Ctx) error {
	req := new(requests.ListConversationsRequest)
	if err := ctx.Bind().Query(req); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_query", err.Error()))
	}
	resp, err := c.listConversations.List(ctx.Context(), req)
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(resp)
}

// @Summary Get Conversation Messages
// @Description Returns every message of the conversation in chronological order.
// @Tags Conversations
// @Produce json
// @Param id path string true "Conversation ID"
// @Success 200 {array} responses.ConversationMessageResponse
// @Failure 400 {object} errors.ValidationError "zero uuid; a malformed id answers BadRequestError invalid_params"
// @Failure 400 {object} errors.BadRequestError "invalid_params"
// @Failure 404 {object} errors.NotFoundError
// @Failure 500 {object} errors.InternalError "internal_error"
// @Router /conversations/{id}/messages [get]
func (c *ConversationsController) GetMessages(ctx fiber.Ctx) error {
	request := new(requests.ConversationIdRequest)
	if err := ctx.Bind().URI(request); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_params", "invalid conversation id"))
	}
	messages, err := c.getConversationMessages.Get(ctx.Context(), request)
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(messages)
}

// @Summary List Conversation Participants
// @Description Returns every participant attached to the conversation.
// @Tags Conversations
// @Produce json
// @Param id path string true "Conversation ID"
// @Success 200 {array} responses.ParticipantResponse
// @Failure 400 {object} errors.ValidationError "zero uuid; a malformed id answers BadRequestError invalid_params"
// @Failure 400 {object} errors.BadRequestError "invalid_params"
// @Failure 404 {object} errors.NotFoundError
// @Failure 500 {object} errors.InternalError "internal_error"
// @Router /conversations/{id}/participants [get]
func (c *ConversationsController) ListParticipants(ctx fiber.Ctx) error {
	request := new(requests.ConversationIdRequest)
	if err := ctx.Bind().URI(request); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_params", "invalid conversation id"))
	}
	participants, err := c.listConversationParticipants.List(ctx.Context(), request)
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(participants)
}

// @Summary Get Conversation
// @Description Returns a conversation by id.
// @Tags Conversations
// @Produce json
// @Param id path string true "Conversation ID"
// @Success 200 {object} responses.ConversationResponse
// @Failure 400 {object} errors.ValidationError "zero uuid; a malformed id answers BadRequestError invalid_params"
// @Failure 400 {object} errors.BadRequestError "invalid_params"
// @Failure 404 {object} errors.NotFoundError
// @Failure 500 {object} errors.InternalError "internal_error"
// @Router /conversations/{id} [get]
func (c *ConversationsController) Get(ctx fiber.Ctx) error {
	request := new(requests.ConversationIdRequest)
	if err := ctx.Bind().URI(request); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_params", "invalid conversation id"))
	}
	conv, err := c.getConversation.Get(ctx.Context(), request)
	if err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.JSON(conv)
}

// @Summary Force Conclude Conversation
// @Description Marks the conversation as concluded immediately, bypassing the swarm timers.
// @Tags Conversations
// @Param id path string true "Conversation ID"
// @Success 204 {string} string "No Content"
// @Failure 400 {object} errors.ValidationError "zero uuid; a malformed id answers BadRequestError invalid_params"
// @Failure 400 {object} errors.BadRequestError "invalid_params"
// @Failure 404 {object} errors.NotFoundError
// @Failure 500 {object} errors.InternalError "internal_error"
// @Router /conversations/{id}/force-conclude [post]
func (c *ConversationsController) ForceConclude(ctx fiber.Ctx) error {
	request := new(requests.ConversationIdRequest)
	if err := ctx.Bind().URI(request); err != nil {
		return c.errorWriter.Write(ctx, apperrors.NewBadRequestError("invalid_params", "invalid conversation id"))
	}
	if err := c.forceConclude.Conclude(ctx.Context(), request); err != nil {
		return c.errorWriter.Write(ctx, err)
	}
	return ctx.SendStatus(fiber.StatusNoContent)
}
