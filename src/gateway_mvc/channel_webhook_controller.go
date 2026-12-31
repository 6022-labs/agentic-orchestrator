package orchestrator_gateway_mvc

import (
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/gofiber/fiber/v3"
)

// CHANNEL_WEBHOOK_ENDPOINT skips the per-IP rate limit: a platform sends everyone's traffic from few addresses.
const CHANNEL_WEBHOOK_ENDPOINT = "/channels/:channel/webhooks/*"

type ChannelWebhookController struct {
	errorWriter          *mvc.ErrorWriter
	handleChannelWebhook use_cases.HandleChannelWebhookInterface
}

func NewChannelWebhookController(
	errorWriter *mvc.ErrorWriter,
	handleChannelWebhook use_cases.HandleChannelWebhookInterface,
) *ChannelWebhookController {
	return &ChannelWebhookController{errorWriter: errorWriter, handleChannelWebhook: handleChannelWebhook}
}

func (controller *ChannelWebhookController) InitAuthenticatedRoutes(app fiber.Router) {
	// Just to satisfy the interface
}

// InitUnauthenticatedRoutes skips the wallet authentication only: the use case authenticates the platform.
func (controller *ChannelWebhookController) InitUnauthenticatedRoutes(app fiber.Router) {
	app.Post(CHANNEL_WEBHOOK_ENDPOINT, controller.HandleChannelWebhook)
}

// HandleChannelWebhook godoc
// @Summary      Chat platform webhook
// @Description  Receives a chat platform's signed events and commands, e.g. /channels/slack/webhooks/events
// @Tags         channels
// @Param        channel path string true "Chat platform" Enums(slack)
// @Param        webhook path string true "Webhook path, e.g. events or commands/add-agent-to-channel"
// @Success      200 {string} string "The platform's own reply format"
// @Failure      401 {object} errors.UnauthorizedError
// @Failure      404 {object} errors.NotFoundError
// @Failure      502 {object} errors.UnavailableError
// @Router       /channels/{channel}/webhooks/{webhook} [post]
func (controller *ChannelWebhookController) HandleChannelWebhook(c fiber.Ctx) error {
	response, err := controller.handleChannelWebhook.Handle(c.Context(), &requests.HandleChannelWebhookRequest{
		Channel:     enums.BridgePlatform(c.Params("channel")),
		WebhookPath: c.Params("*"),
		Method:      c.Method(),
		Path:        c.Path(),
		Query:       string(c.RequestCtx().URI().QueryString()),
		ContentType: c.Get(fiber.HeaderContentType),
		Body:        c.Body(),
		Header:      func(name string) string { return c.Get(name) },
	})
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}

	if response.ContentType != "" {
		c.Set(fiber.HeaderContentType, response.ContentType)
	}
	return c.Status(response.StatusCode).Send(response.Body)
}
