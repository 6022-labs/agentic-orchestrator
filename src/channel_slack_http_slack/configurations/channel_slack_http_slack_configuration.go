package configurations

import (
	"net/http"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/settings"
	channel_slack_http_slack_clients "github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/clients"
	"github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/helpers"
	channel_slack_http_slack_services "github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/services"
	channel_slack_http_slack_settings "github.com/6022-labs/agentic-orchestrator/src/channel_slack_http_slack/settings"
	common_metrics "github.com/6022-labs/agentic-orchestrator/src/common/metrics"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
	"go.uber.org/dig"
)

const slackHttpClientTimeout = 30 * time.Second

func AddChannelSlackHttpSlackConfiguration(container *dig.Container) {
	// Settings
	err := container.Provide(
		channel_slack_http_slack_settings.NewIpfsGatewaySettings,
	)
	if err != nil {
		panic(err)
	}

	// Clients
	err = container.Provide(newSlackClient)
	if err != nil {
		panic(err)
	}

	// Services
	err = container.Provide(
		channel_slack_http_slack_services.NewSlackUserRequester,
		dig.As(new(interfaces.SlackUserRequesterInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		channel_slack_http_slack_services.NewSlackThreadRequester,
		dig.As(new(interfaces.SlackThreadRequesterInterface)),
	)
	if err != nil {
		panic(err)
	}

	err = container.Provide(
		channel_slack_http_slack_services.NewSlackChannelRequester,
		dig.As(new(interfaces.SlackChannelRequesterInterface)),
	)
	if err != nil {
		panic(err)
	}
}

func newSlackClient(
	slackSettings *settings.SlackSettings,
) (channel_slack_http_slack_clients.ClientWithResponsesInterface, error) {
	return channel_slack_http_slack_clients.NewClientWithResponses(
		slackSettings.ApiBaseURL,
		channel_slack_http_slack_clients.WithHTTPClient(&http.Client{
			Timeout: slackHttpClientTimeout,
			Transport: otelhttp.NewTransport(
				common_metrics.NewHttpMetricsRoundTripper(
					http.DefaultTransport,
					common_metrics.NewExternalHttpMetrics("agentic_orchestrator_runtime_http_slack"),
				),
				otelhttp.WithMeterProvider(metricnoop.NewMeterProvider()),
			),
		}),
		channel_slack_http_slack_clients.WithRequestEditorFn(helpers.WithBotToken(slackSettings.BotToken)),
	)
}
