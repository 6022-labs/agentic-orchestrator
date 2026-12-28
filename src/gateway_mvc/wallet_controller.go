package orchestrator_gateway_mvc

import (
	apperrors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases/requests"
	"github.com/gofiber/fiber/v3"
)

const (
	VERIFY_FOR_BRIDGE_WALLET_ENDPOINT = "/wallet/verify-for-bridge"
)

type WalletController struct {
	errorWriter           *mvc.ErrorWriter
	verifyWalletForBridge use_cases.VerifyWalletForBridgeInterface
}

func NewWalletController(
	errorWriter *mvc.ErrorWriter,
	verifyWalletForBridge use_cases.VerifyWalletForBridgeInterface,
) *WalletController {
	return &WalletController{
		errorWriter:           errorWriter,
		verifyWalletForBridge: verifyWalletForBridge,
	}
}

func (controller *WalletController) InitAuthenticatedRoutes(app fiber.Router) {
	app.Post(VERIFY_FOR_BRIDGE_WALLET_ENDPOINT, controller.VerifyWalletForBridge)
}

func (controller *WalletController) InitUnauthenticatedRoutes(app fiber.Router) {
	// Just to satisfy the interface
}

// VerifyWalletForBridge godoc
// @Summary      verify wallet for bridge
// @Description  Verify wallet ownership for platform bridge
// @Tags         wallet
// @Accept       multipart/form-data
// @Produce      json
// @Param        request body requests.VerifyWalletForBridgeRequest true "wallet verification request"
// @Success      204 "No Content"
// @Failure      400 {object} errors.ValidationError
// @Failure      400 {object} errors.BadRequestError "invalid_body"
// @Failure      401 {object} errors.UnauthorizedError "unauthorized"
// @Failure      404 {object} errors.NotFoundError "channel_disabled"
// @Failure      500 {object} errors.InternalError
// @Failure      502 {object} errors.UnavailableError
// @Security     BearerAuth
// @Router       /wallet/verify-for-bridge [post]
func (controller *WalletController) VerifyWalletForBridge(c fiber.Ctx) error {
	request := new(requests.VerifyWalletForBridgeRequest)
	if err := c.Bind().Body(request); err != nil {
		return controller.errorWriter.Write(c, apperrors.NewBadRequestError("invalid_body", err.Error()))
	}

	err := controller.verifyWalletForBridge.Verify(c.Context(), request)
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
