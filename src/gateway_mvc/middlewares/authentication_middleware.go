package middlewares

import (
	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/gofiber/fiber/v3"
)

// AuthenticationMiddleware refuses any request whose caller no resolver proves.
type AuthenticationMiddleware struct {
	errorWriter         *mvc.ErrorWriter
	callerAuthenticator interfaces.CallerAuthenticatorInterface
}

func NewAuthenticationMiddleware(
	errorWriter *mvc.ErrorWriter,
	callerAuthenticator interfaces.CallerAuthenticatorInterface,
) *AuthenticationMiddleware {
	return &AuthenticationMiddleware{errorWriter: errorWriter, callerAuthenticator: callerAuthenticator}
}

func (m *AuthenticationMiddleware) Handle(c fiber.Ctx) error {
	caller, err := m.callerAuthenticator.Authenticate(c.Context(), &interfaces.CallerCredentials{
		Method: c.Method(),
		Path:   c.Path(),
		Query:  string(c.RequestCtx().URI().QueryString()),
		Body:   c.Body(),
		Header: func(name string) string { return c.Get(name) },
	})
	if err != nil {
		return m.errorWriter.Write(c, err)
	}

	c.SetContext(helpers.ContextWithCallerId(c.Context(), caller.Id))
	return c.Next()
}
