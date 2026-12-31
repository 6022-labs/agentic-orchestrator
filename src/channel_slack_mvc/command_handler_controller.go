package channel_slack_mvc

import (
	"encoding/json"
	"errors"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_mvc/requests"
	apperrors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

const (
	ADD_AGENT_TO_CHANNEL_COMMAND_ENDPOINT           = "/channels/slack/webhooks/commands/add-agent-to-channel"
	LIST_AGENTS_IN_CHANNEL_COMMAND_ENDPOINT         = "/channels/slack/webhooks/commands/list-agents-in-channel"
	REMOVE_AGENT_FROM_CHANNEL_COMMAND_ENDPOINT      = "/channels/slack/webhooks/commands/remove-agent-from-channel"
	VERIFY_WALLET_OWNERSHIP_COMMAND_ENDPOINT        = "/channels/slack/webhooks/commands/verify-wallet-ownership"
	PAIR_SLACK_USER_TO_HUMAN_AGENT_COMMAND_ENDPOINT = "/channels/slack/webhooks/commands/pair-slack-user-to-human-agent"
)

// Slack only shows a slash-command reply body on HTTP 200, so command outcomes are always 200 + ephemeral text.
const (
	FAILED_TO_HANDLE_COMMAND_REPLY     = "Failed to handle command"
	INVALID_AGENT_COMMAND_FORMAT_REPLY = "Invalid command format, expected: [collection address] [token ID]"
	INVALID_PAIR_COMMAND_FORMAT_REPLY  = "Invalid command format, expected: " +
		"[slack user ID] [human agent collection address] [human agent collection token ID]"
)

type CommandHandlerController struct {
	logger                    *zap.Logger
	errorWriter               *mvc.ErrorWriter
	addAgentToChannel         use_cases.AddAgentToChannelInterface
	listAgentsInChannel       use_cases.ListAgentInChannelInterface
	verifyWalletOwnership     use_cases.VerifyWalletOwnershipInterface
	removeAgentFromChannel    use_cases.RemoveAgentFromChannelInterface
	pairSlackUserToHumanAgent use_cases.PairSlackUserToHumanAgentInterface
}

func NewCommandHandlerController(
	logger *zap.Logger,
	errorWriter *mvc.ErrorWriter,
	addAgentToChannel use_cases.AddAgentToChannelInterface,
	listAgentsInChannel use_cases.ListAgentInChannelInterface,
	verifyWalletOwnership use_cases.VerifyWalletOwnershipInterface,
	removeAgentFromChannel use_cases.RemoveAgentFromChannelInterface,
	pairSlackUserToHumanAgent use_cases.PairSlackUserToHumanAgentInterface,
) *CommandHandlerController {
	return &CommandHandlerController{
		logger:                    logger,
		errorWriter:               errorWriter,
		addAgentToChannel:         addAgentToChannel,
		listAgentsInChannel:       listAgentsInChannel,
		verifyWalletOwnership:     verifyWalletOwnership,
		removeAgentFromChannel:    removeAgentFromChannel,
		pairSlackUserToHumanAgent: pairSlackUserToHumanAgent,
	}
}

func (controller *CommandHandlerController) InitRoutes(app fiber.Router) {
	app.Post(ADD_AGENT_TO_CHANNEL_COMMAND_ENDPOINT, controller.HandleAddAgentToChannelCommand)
	app.Post(LIST_AGENTS_IN_CHANNEL_COMMAND_ENDPOINT, controller.HandleListAgentsInChannelCommand)
	app.Post(VERIFY_WALLET_OWNERSHIP_COMMAND_ENDPOINT, controller.HandleVerifyWalletOwnershipCommand)
	app.Post(REMOVE_AGENT_FROM_CHANNEL_COMMAND_ENDPOINT, controller.HandleRemoveAgentFromChannelCommand)
	app.Post(PAIR_SLACK_USER_TO_HUMAN_AGENT_COMMAND_ENDPOINT, controller.HandlePairSlackUserToHumanAgentCommand)
}

// HandleAddAgentToChannelCommand godoc
// @Summary      Add agent to channel
// @Description  Handles the Slack command to add an agent to a channel by collection address and token ID
// @Tags         Command
// @Accept       x-www-form-urlencoded
// @Produce      plain
// @Param        channel_id formData string true "Slack channel ID"
// @Param        text formData string true "Command text: [collection address] [token ID]"
// @Param        user_id formData string true "Slack user ID"
// @Success      200 {string} string "Ephemeral reply: success, usage hint on malformed text, or failure notice"
// @Failure      400 {object} errors.BadRequestError "invalid_body"
// @Router       /channels/slack/webhooks/commands/add-agent-to-channel [post]
func (controller *CommandHandlerController) HandleAddAgentToChannelCommand(c fiber.Ctx) error {
	controller.logger.Info("Received add agent command request")

	var request requests.CommandRequest
	if err := c.Bind().Body(&request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	if err := controller.addAgentToChannel.Add(c.Context(), request.ToAddAgentToChannelRequest()); err != nil {
		return controller.replyCommandError(c, err, INVALID_AGENT_COMMAND_FORMAT_REPLY)
	}

	return c.Status(fiber.StatusOK).SendString("Agent added to channel successfully")
}

// HandleListAgentsInChannelCommand godoc
// @Summary      List agents in channel
// @Description  Handles the Slack command to list all agents in a channel
// @Tags         Command
// @Accept       x-www-form-urlencoded
// @Produce      plain
// @Param        channel_id formData string true "Slack channel ID"
// @Param        text formData string false "Command text"
// @Param        user_id formData string true "Slack user ID"
// @Success      200 {string} string "JSON list of agents, or failure notice"
// @Failure      400 {object} errors.BadRequestError "invalid_body"
// @Router       /channels/slack/webhooks/commands/list-agents-in-channel [post]
func (controller *CommandHandlerController) HandleListAgentsInChannelCommand(c fiber.Ctx) error {
	controller.logger.Info("Received list agents command request")

	var request requests.CommandRequest
	if err := c.Bind().Body(&request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	result, err := controller.listAgentsInChannel.List(c.Context(), request.ToListAgentInChannelRequest())
	if err != nil {
		return controller.replyCommandError(c, err, FAILED_TO_HANDLE_COMMAND_REPLY)
	}

	jsonResult, err := json.Marshal(result)
	if err != nil {
		controller.logger.Error("Failed to marshal response", zap.Error(err))
		return c.Status(fiber.StatusOK).SendString(FAILED_TO_HANDLE_COMMAND_REPLY)
	}

	return c.Status(fiber.StatusOK).SendString(string(jsonResult))
}

// HandleRemoveAgentFromChannelCommand godoc
// @Summary      Remove agent from channel
// @Description  Handles the Slack command to remove an agent from a channel by collection address and token ID
// @Tags         Command
// @Accept       x-www-form-urlencoded
// @Produce      plain
// @Param        channel_id formData string true "Slack channel ID"
// @Param        text formData string true "Command text: [collection address] [token ID]"
// @Param        user_id formData string true "Slack user ID"
// @Success      200 {string} string "Ephemeral reply: success, usage hint on malformed text, or failure notice"
// @Failure      400 {object} errors.BadRequestError "invalid_body"
// @Router       /channels/slack/webhooks/commands/remove-agent-from-channel [post]
func (controller *CommandHandlerController) HandleRemoveAgentFromChannelCommand(c fiber.Ctx) error {
	controller.logger.Info("Received remove agent command request")

	var request requests.CommandRequest
	if err := c.Bind().Body(&request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	if err := controller.removeAgentFromChannel.Remove(
		c.Context(),
		request.ToRemoveAgentFromChannelRequest(),
	); err != nil {
		return controller.replyCommandError(c, err, INVALID_AGENT_COMMAND_FORMAT_REPLY)
	}

	return c.Status(fiber.StatusOK).SendString("Agent removed from channel successfully")
}

// HandleVerifyWalletOwnershipCommand godoc
// @Summary      Verify wallet ownership
// @Description  Handles the Slack command to initiate wallet ownership verification for a user
// @Tags         Command
// @Accept       x-www-form-urlencoded
// @Produce      plain
// @Param        channel_id formData string true "Slack channel ID"
// @Param        text formData string false "Command text"
// @Param        user_id formData string true "Slack user ID"
// @Success      200 {string} string "Verification response, or failure notice"
// @Failure      400 {object} errors.BadRequestError "invalid_body"
// @Router       /channels/slack/webhooks/commands/verify-wallet-ownership [post]
func (controller *CommandHandlerController) HandleVerifyWalletOwnershipCommand(c fiber.Ctx) error {
	controller.logger.Info("Received verify wallet ownership command request")

	var request requests.CommandRequest
	if err := c.Bind().Body(&request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	resp, err := controller.verifyWalletOwnership.Verify(c.Context(), request.ToVerifyWalletOwnershipRequest())
	if err != nil {
		return controller.replyCommandError(c, err, FAILED_TO_HANDLE_COMMAND_REPLY)
	}

	return c.Status(fiber.StatusOK).SendString(*resp)
}

// HandlePairSlackUserToHumanAgentCommand godoc
// @Summary      Pair Slack user to human agent
// @Description  Handles the Slack command to pair a Slack user with a human agent by collection address and token ID
// @Tags         Command
// @Accept       x-www-form-urlencoded
// @Produce      plain
// @Param        channel_id formData string true "Slack channel ID"
// @Param        text formData string true "Command text: [slack user ID] [collection address] [token ID]"
// @Param        user_id formData string true "Slack user ID"
// @Success      200 {string} string "Ephemeral reply: success, usage hint on malformed text, or failure notice"
// @Failure      400 {object} errors.BadRequestError "invalid_body"
// @Router       /channels/slack/webhooks/commands/pair-slack-user-to-human-agent [post]
func (controller *CommandHandlerController) HandlePairSlackUserToHumanAgentCommand(c fiber.Ctx) error {
	controller.logger.Info("Received pair slack user to human agent command request")

	var request requests.CommandRequest
	if err := c.Bind().Body(&request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	if err := controller.pairSlackUserToHumanAgent.Pair(
		c.Context(),
		request.ToPairSlackUserToHumanAgentRequest(),
	); err != nil {
		return controller.replyCommandError(c, err, INVALID_PAIR_COMMAND_FORMAT_REPLY)
	}

	return c.Status(fiber.StatusOK).SendString("Slack user paired to human agent successfully")
}

// replyCommandError keeps HTTP 200 so Slack shows the reply; a validation error gets the usage hint.
func (controller *CommandHandlerController) replyCommandError(
	c fiber.Ctx,
	err error,
	invalidCommandReply string,
) error {
	var validationError *apperrors.ValidationError
	if errors.As(err, &validationError) {
		controller.logger.Info("Invalid command", zap.String("path", c.Path()), zap.Error(err))
		return c.Status(fiber.StatusOK).SendString(invalidCommandReply)
	}

	controller.logger.Error("Failed to handle command", zap.String("path", c.Path()), zap.Error(err))
	return c.Status(fiber.StatusOK).SendString(FAILED_TO_HANDLE_COMMAND_REPLY)
}
