package channel_slack_mvc

import (
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

const (
	EVENT_HANDLER_ENDPOINT = "/channels/slack/webhooks/events"
)

type EventHandlerController struct {
	logger                 *zap.Logger
	errorWriter            *mvc.ErrorWriter
	handleChannelLeft      use_cases.HandleChannelLeftInterface
	handleMessageCreated   use_cases.HandleMessageCreatedInterface
	handleMessageChanged   use_cases.HandleMessageChangedInterface
	handleMessageDeleted   use_cases.HandleMessageDeletedInterface
	handleChannelCreated   use_cases.HandleChannelCreatedInterface
	handleChannelDeleted   use_cases.HandleChannelDeletedInterface
	handleChannelArchive   use_cases.HandleChannelArchiveInterface
	handleChannelIdChanged use_cases.HandleChannelIdChangedInterface
}

func NewEventHandlerController(
	logger *zap.Logger,
	errorWriter *mvc.ErrorWriter,
	handleChannelLeft use_cases.HandleChannelLeftInterface,
	handleMessageCreated use_cases.HandleMessageCreatedInterface,
	handleMessageChanged use_cases.HandleMessageChangedInterface,
	handleMessageDeleted use_cases.HandleMessageDeletedInterface,
	handleChannelCreated use_cases.HandleChannelCreatedInterface,
	handleChannelDeleted use_cases.HandleChannelDeletedInterface,
	handleChannelArchive use_cases.HandleChannelArchiveInterface,
	handleChannelIdChanged use_cases.HandleChannelIdChangedInterface,
) *EventHandlerController {
	return &EventHandlerController{
		logger:                 logger,
		errorWriter:            errorWriter,
		handleChannelLeft:      handleChannelLeft,
		handleMessageCreated:   handleMessageCreated,
		handleMessageChanged:   handleMessageChanged,
		handleMessageDeleted:   handleMessageDeleted,
		handleChannelCreated:   handleChannelCreated,
		handleChannelDeleted:   handleChannelDeleted,
		handleChannelArchive:   handleChannelArchive,
		handleChannelIdChanged: handleChannelIdChanged,
	}
}

func (controller *EventHandlerController) InitRoutes(app fiber.Router) {
	app.Post(EVENT_HANDLER_ENDPOINT, controller.HandleEventRequest)
}

// HandleEventRequest godoc
// @Summary      Handle Slack event
// @Description  Receives and dispatches Slack event callbacks including messages, channel events, and URL verification
// @Tags         Event
// @Accept       json
// @Produce      plain
// @Param        request body map[string]interface{} true "Slack event payload"
// @Success      200 {string} string "OK"
// @Failure      400 {object} errors.BadRequestError "invalid_body"
// @Failure      500 {object} errors.InternalError "internal_error"
// @Router       /channels/slack/webhooks/events [post]
func (controller *EventHandlerController) HandleEventRequest(c fiber.Ctx) error {
	controller.logger.Info("Received event request")

	// Parse the body as a generic map to check the "type" field
	var bodyMap map[string]interface{}
	if err := c.Bind().Body(&bodyMap); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	requestTypeStr, ok := bodyMap["type"].(string)
	if !ok {
		return controller.errorWriter.Write(
			c,
			apperrors.NewBadRequestError("invalid_body", "Missing or invalid type field"),
		)
	}

	if requestTypeStr == "url_verification" {
		return controller.handleUrlVerification(c, bodyMap)
	}

	if requestTypeStr == "event_callback" {
		eventBody, ok := bodyMap["event"].(map[string]interface{})
		if !ok {
			return controller.errorWriter.Write(
				c,
				apperrors.NewBadRequestError("invalid_body", "Missing or invalid event payload"),
			)
		}

		eventType, ok := eventBody["type"].(string)
		if !ok {
			return controller.errorWriter.Write(
				c,
				apperrors.NewBadRequestError("invalid_body", "Missing or invalid event type field"),
			)
		}

		if eventType == "message" {
			return controller.handleMessageEvent(c, bodyMap)
		}

		if eventType == "channel_created" {
			return controller.handleChannelCreatedEvent(c)
		}

		if eventType == "channel_deleted" {
			return controller.handleChannelDeletedEvent(c)
		}

		if eventType == "channel_archive" {
			return controller.handleChannelArchiveEvent(c)
		}

		if eventType == "channel_left" {
			return controller.handleChannelLeftEvent(c)
		}

		if eventType == "channel_id_changed" {
			return controller.handleChannelIdChangedEvent(c)
		}

		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", "Unsupported event type"))
	}

	return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", "Unsupported request type"))
}

func (controller *EventHandlerController) handleUrlVerification(c fiber.Ctx, bodyMap map[string]interface{}) error {
	controller.logger.Info("Received URL verification request")

	if challenge, ok := bodyMap["challenge"].(string); ok {
		return c.SendString(challenge)
	}

	return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", "Missing challenge field"))
}

func (controller *EventHandlerController) handleMessageEvent(c fiber.Ctx, bodyMap map[string]interface{}) error {
	subtype, _ := bodyMap["event"].(map[string]interface{})["subtype"].(string)

	if subtype == "" || subtype == "bot_message" {
		return controller.handleMessageCreatedEvent(c)
	}

	if subtype == "message_changed" {
		return controller.handleMessageChangedEvent(c)
	}

	if subtype == "message_deleted" {
		return controller.handleMessageDeletedEvent(c)
	}

	controller.logger.Info("Received message event that is not supported", zap.String("subtype", subtype))
	return c.SendStatus(fiber.StatusOK)

}

func (controller *EventHandlerController) handleMessageCreatedEvent(c fiber.Ctx) error {
	request := new(requests.MessageCreatedRequest)
	if err := c.Bind().Body(request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	err := controller.handleMessageCreated.Handle(c.Context(), request)
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}

	controller.logger.Info("Successfully handled message event")

	return c.SendStatus(fiber.StatusOK)
}

func (controller *EventHandlerController) handleMessageChangedEvent(c fiber.Ctx) error {
	request := new(requests.MessageChangedRequest)
	if err := c.Bind().Body(request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	err := controller.handleMessageChanged.Handle(c.Context(), request)
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}

	controller.logger.Info("Successfully handled message event")

	return c.SendStatus(fiber.StatusOK)
}

func (controller *EventHandlerController) handleMessageDeletedEvent(c fiber.Ctx) error {
	request := new(requests.MessageDeletedRequest)
	if err := c.Bind().Body(request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	err := controller.handleMessageDeleted.Handle(c.Context(), request)
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}

	controller.logger.Info("Successfully handled message event")

	return c.SendStatus(fiber.StatusOK)
}

func (controller *EventHandlerController) handleChannelCreatedEvent(c fiber.Ctx) error {
	request := new(requests.ChannelCreatedRequest)
	if err := c.Bind().Body(request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	err := controller.handleChannelCreated.Handle(c.Context(), request)
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}

	controller.logger.Info("Successfully handled channel created event")

	return c.SendStatus(fiber.StatusOK)
}

func (controller *EventHandlerController) handleChannelDeletedEvent(c fiber.Ctx) error {
	request := new(requests.ChannelDeletedRequest)
	if err := c.Bind().Body(request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	err := controller.handleChannelDeleted.Handle(c.Context(), request)
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}

	controller.logger.Info("Successfully handled channel deleted event")

	return c.SendStatus(fiber.StatusOK)
}

func (controller *EventHandlerController) handleChannelArchiveEvent(c fiber.Ctx) error {
	request := new(requests.ChannelArchiveRequest)
	if err := c.Bind().Body(request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	err := controller.handleChannelArchive.Handle(c.Context(), request)
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}

	controller.logger.Info("Successfully handled channel archive event")

	return c.SendStatus(fiber.StatusOK)
}

func (controller *EventHandlerController) handleChannelLeftEvent(c fiber.Ctx) error {
	request := new(requests.ChannelLeftRequest)
	if err := c.Bind().Body(request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	err := controller.handleChannelLeft.Handle(c.Context(), request)
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}

	controller.logger.Info("Successfully handled channel left event")

	return c.SendStatus(fiber.StatusOK)
}

func (controller *EventHandlerController) handleChannelIdChangedEvent(c fiber.Ctx) error {
	request := new(requests.ChannelIdChangedRequest)
	if err := c.Bind().Body(request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	err := controller.handleChannelIdChanged.Handle(c.Context(), request)
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}

	controller.logger.Info("Successfully handled channel id changed event")

	return c.SendStatus(fiber.StatusOK)
}
