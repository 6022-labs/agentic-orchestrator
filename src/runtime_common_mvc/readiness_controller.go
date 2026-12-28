package runtime_common_mvc

import "github.com/gofiber/fiber/v3"

const READY_ENDPOINT = "/ready"

// ReadinessController answers once the host listens, which it only does after its bootstrap.
type ReadinessController struct{}

func NewReadinessController() *ReadinessController {
	return &ReadinessController{}
}

func (c *ReadinessController) InitRoutes(router fiber.Router) {
	router.Get(READY_ENDPOINT, c.Ready)
}

// Ready godoc
// @Summary Runtime readiness
// @Tags readiness
// @Success 204
// @Router /ready [get]
func (c *ReadinessController) Ready(ctx fiber.Ctx) error {
	return ctx.SendStatus(fiber.StatusNoContent)
}
