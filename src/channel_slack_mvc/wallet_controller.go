package channel_slack_mvc

import (
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc"
	"github.com/gofiber/fiber/v3"
)

const (
	SET_WALLET_OWNERSHIP_TO_SLACK_USER_ENDPOINT = "/channels/slack/wallet-ownership"
)

type WalletController struct {
	errorWriter                     *mvc.ErrorWriter
	setWalletOwnershipToSlackPlayer use_cases.SetWalletOwnershipToSlackUserInterface
}

func NewWalletController(
	errorWriter *mvc.ErrorWriter,
	setWalletOwnershipToSlackPlayer use_cases.SetWalletOwnershipToSlackUserInterface,
) *WalletController {
	return &WalletController{
		errorWriter:                     errorWriter,
		setWalletOwnershipToSlackPlayer: setWalletOwnershipToSlackPlayer,
	}
}

func (controller *WalletController) InitRoutes(app fiber.Router) {
	app.Post(SET_WALLET_OWNERSHIP_TO_SLACK_USER_ENDPOINT, controller.SetWalletOwnershipToSlackUser)
}

// SetWalletOwnershipToSlackUser godoc
// @Summary      Set wallet ownership to Slack user
// @Description  Confirms wallet ownership for a Slack user by providing a signed challenge
// @Tags         Wallet
// @Accept       json
// @Produce      json
// @Param        request body requests.SetWalletOwnershipToSlackUserRequest true "Wallet ownership verification"
// @Success      204 "No Content"
// @Failure      400 {object} errors.ValidationError
// @Failure      400 {object} errors.BadRequestError "invalid_body"
// @Failure      500 {object} errors.InternalError
// @Router       /channels/slack/wallet-ownership [post]
func (controller *WalletController) SetWalletOwnershipToSlackUser(c fiber.Ctx) error {
	request := new(requests.SetWalletOwnershipToSlackUserRequest)
	if err := c.Bind().Body(request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	err := controller.setWalletOwnershipToSlackPlayer.Set(c.Context(), request)
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
