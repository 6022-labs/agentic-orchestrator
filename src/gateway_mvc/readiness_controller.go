package orchestrator_gateway_mvc

import (
	_ "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/use_cases"
	"github.com/gofiber/fiber/v3"
)

const READY_ENDPOINT = "/ready"

type ReadinessController struct {
	errorWriter  *mvc.ErrorWriter
	getReadiness use_cases.GetReadinessInterface
}

func NewReadinessController(
	errorWriter *mvc.ErrorWriter,
	getReadiness use_cases.GetReadinessInterface,
) *ReadinessController {
	return &ReadinessController{errorWriter: errorWriter, getReadiness: getReadiness}
}

func (controller *ReadinessController) InitAuthenticatedRoutes(app fiber.Router) {
	// Just to satisfy the interface
}

func (controller *ReadinessController) InitUnauthenticatedRoutes(app fiber.Router) {
	app.Get(READY_ENDPOINT, controller.Get)
}

// Get godoc
// @Summary      Readiness
// @Description  Fails until the runtime has finished its bootstrap, unlike /ping
// @Tags         health
// @Produce      json
// @Success      200 {object} responses.GetReadinessResponse
// @Failure      502 {object} errors.UnavailableError "runtime_unavailable"
// @Router       /ready [get]
func (controller *ReadinessController) Get(c fiber.Ctx) error {
	response, err := controller.getReadiness.Get(c.Context())
	if err != nil {
		return controller.errorWriter.Write(c, err)
	}
	// 200, not 204: Railway's health check accepts nothing else.
	return c.JSON(response)
}
