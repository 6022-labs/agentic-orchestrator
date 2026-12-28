package configurations

import (
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc"
	"github.com/6022-labs/agentic-orchestrator/src/common/mvc/interfaces"
	mvc_middlewares "github.com/6022-labs/agentic-orchestrator/src/common/mvc/middlewares"
	"github.com/6022-labs/agentic-orchestrator/src/common/settings"
	"github.com/6022-labs/agentic-orchestrator/src/runtime_common_mvc/middlewares"
	_ "github.com/6022-labs/agentic-orchestrator/src/runtime_host/docs"
	fiberotel "github.com/gofiber/contrib/v3/otel"
	"github.com/gofiber/contrib/v3/swaggo"
	fiberzap "github.com/gofiber/contrib/v3/zap"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/dig"
	"go.uber.org/zap"
)

const (
	AppName        = "6022-Orchestrator-Runtime"
	internalPrefix = "/internal"
)

func ConfigureServer(container *dig.Container) {
	if err := container.Provide(newHttpServer); err != nil {
		panic(err)
	}
	if err := container.Invoke(useRestApi); err != nil {
		panic(err)
	}
}

func newHttpServer(hostSettings *settings.HostSettings, errorWriter *mvc.ErrorWriter) *fiber.App {
	return fiber.New(fiber.Config{
		AppName:      AppName,
		BodyLimit:    hostSettings.BodyLimitBytes,
		ErrorHandler: errorWriter.Write,
	})
}

type useRestApiParams struct {
	dig.In

	App                     *fiber.App
	Logger                  *zap.Logger
	RequestMetrics          *mvc_middlewares.ApiRequestMetricsMiddleware
	PanicRecovery           *mvc_middlewares.PanicRecoveryMiddleware
	CallerContextMiddleware *middlewares.CallerContextMiddleware
	Controllers             []interfaces.ControllerInterface `group:"controllers"`
}

func useRestApi(p useRestApiParams) {
	// Spans only: ApiRequestMetrics owns http.server.*.
	p.App.Use(fiberotel.New(fiberotel.WithoutMetrics(true)))
	p.App.Use(p.RequestMetrics.Handle)

	p.App.Use(fiberzap.New(fiberzap.Config{
		Logger: p.Logger,
	}))
	p.App.Use(p.PanicRecovery.Handle)

	p.App.Get("/swagger/*", swaggo.New())

	internal := p.App.Group(internalPrefix, p.CallerContextMiddleware.Handle)
	for _, controller := range p.Controllers {
		controller.InitRoutes(internal)
	}
}
