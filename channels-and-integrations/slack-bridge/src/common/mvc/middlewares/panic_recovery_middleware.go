package middlewares

import (
	"github.com/6022-labs/agentic-orchestrator/channels-and-integrations/slack-bridge/src/common/recovery"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

// PanicRecoveryMiddleware answers a handler panic with a 500; uncaught, it would stop the whole process.
type PanicRecoveryMiddleware struct {
	panicRecoverer *recovery.PanicRecoverer
}

func NewPanicRecoveryMiddleware(panicRecoverer *recovery.PanicRecoverer) *PanicRecoveryMiddleware {
	return &PanicRecoveryMiddleware{panicRecoverer: panicRecoverer}
}

func (m *PanicRecoveryMiddleware) Handle(ctx fiber.Ctx) error {
	return m.panicRecoverer.Run("Request handler", ctx.Next,
		zap.String("method", ctx.Method()),
		zap.String("path", ctx.Path()),
	)
}
