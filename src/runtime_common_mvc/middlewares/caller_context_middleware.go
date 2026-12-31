package middlewares

import (
	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
	"github.com/gofiber/fiber/v3"
)

// CallerContextMiddleware attaches the caller the gateway already authenticated; the runtime never verifies it again.
type CallerContextMiddleware struct{}

func NewCallerContextMiddleware() *CallerContextMiddleware {
	return &CallerContextMiddleware{}
}

func (m *CallerContextMiddleware) Handle(c fiber.Ctx) error {
	if callerId := c.Get(helpers.CallerIdHeader); callerId != "" {
		c.SetContext(helpers.ContextWithCallerId(c.Context(), callerId))
	}
	return c.Next()
}
