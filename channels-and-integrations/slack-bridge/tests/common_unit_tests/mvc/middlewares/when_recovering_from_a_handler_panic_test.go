package middlewares_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/channels-and-integrations/slack-bridge/src/common/mvc"
	"github.com/6022-labs/agentic-orchestrator/channels-and-integrations/slack-bridge/src/common/mvc/middlewares"
	"github.com/6022-labs/agentic-orchestrator/channels-and-integrations/slack-bridge/src/common/recovery"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

type WhenRecoveringFromAHandlerPanicTestingSuite struct {
	sut  *middlewares.PanicRecoveryMiddleware
	logs *observer.ObservedLogs
}

func WhenRecoveringFromAHandlerPanicBeforeEach(_ *testing.T) *WhenRecoveringFromAHandlerPanicTestingSuite {
	core, logs := observer.New(zapcore.ErrorLevel)
	return &WhenRecoveringFromAHandlerPanicTestingSuite{
		sut:  middlewares.NewPanicRecoveryMiddleware(recovery.NewPanicRecoverer(zap.New(core))),
		logs: logs,
	}
}

func (s *WhenRecoveringFromAHandlerPanicTestingSuite) request(t *testing.T, handler fiber.Handler) (int, string) {
	app := fiber.New(fiber.Config{ErrorHandler: mvc.NewErrorWriter(zap.NewNop()).Write})
	app.Use(s.sut.Handle)
	app.Get("/boom", handler)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/boom", nil))
	require.NoError(t, err)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	return resp.StatusCode, string(body)
}

func TestWhenRecoveringFromAHandlerPanic(t *testing.T) {
	t.Parallel()

	t.Run("Given the handler panics", func(t *testing.T) {
		t.Parallel()

		handler := func(fiber.Ctx) error { panic("secret detail") }

		t.Run("Should respond 500 without the panic value", func(t *testing.T) {
			t.Parallel()

			suite := WhenRecoveringFromAHandlerPanicBeforeEach(t)

			status, body := suite.request(t, handler)

			assert.Equal(t, http.StatusInternalServerError, status)
			assert.NotContains(t, body, "secret detail")
		})

		t.Run("Should log the panic with the request", func(t *testing.T) {
			t.Parallel()

			suite := WhenRecoveringFromAHandlerPanicBeforeEach(t)

			_, _ = suite.request(t, handler)

			entries := suite.logs.FilterMessage("Request handler panicked").All()
			require.Len(t, entries, 1)
			assert.Equal(t, "secret detail", entries[0].ContextMap()["panic"])
			assert.Equal(t, "/boom", entries[0].ContextMap()["path"])
		})
	})

	t.Run("Given the handler succeeds", func(t *testing.T) {
		t.Parallel()

		handler := func(ctx fiber.Ctx) error { return ctx.SendString("ok") }

		t.Run("Should leave the response untouched", func(t *testing.T) {
			t.Parallel()

			suite := WhenRecoveringFromAHandlerPanicBeforeEach(t)

			status, body := suite.request(t, handler)

			assert.Equal(t, http.StatusOK, status)
			assert.Equal(t, "ok", body)
			assert.Zero(t, suite.logs.Len())
		})
	})
}
