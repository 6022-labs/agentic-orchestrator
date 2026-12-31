package configurations

import (
	"net/http"
	"time"

	common_metrics "github.com/6022-labs/agentic-orchestrator/src/common/metrics"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/clients"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/services"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/settings"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/transports"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
	"go.uber.org/dig"
)

func AddGatewayHttpRuntimeConfiguration(container *dig.Container) {
	if err := container.Provide(settings.NewRuntimeClientSettings); err != nil {
		panic(err)
	}
	if err := container.Provide(newRuntimeClient); err != nil {
		panic(err)
	}
	if err := container.Provide(
		services.NewAgentDirectory,
		dig.As(new(interfaces.AgentDirectoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		services.NewConversationBroker,
		dig.As(new(interfaces.ConversationBrokerInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		services.NewRuntimeReadinessClient,
		dig.As(new(interfaces.RuntimeReadinessClientInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		services.NewSlackWebhookForwarder,
		dig.Group("channel_webhook_forwarders"),
		dig.As(new(interfaces.ChannelWebhookForwarderInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		services.NewSlackWalletOwnershipLinker,
		dig.Group("wallet_ownership_linkers"),
		dig.As(new(interfaces.WalletOwnershipLinkerInterface)),
	); err != nil {
		panic(err)
	}
}

func newHttpClient(runtimeClientSettings *settings.RuntimeClientSettings) *http.Client {
	return &http.Client{
		Timeout: time.Duration(runtimeClientSettings.RequestTimeoutSeconds) * time.Second,
		Transport: transports.NewCallerIdRoundTripper(otelhttp.NewTransport(
			common_metrics.NewHttpMetricsRoundTripper(
				http.DefaultTransport,
				common_metrics.NewExternalHttpMetrics("agentic_orchestrator_gateway_http_runtime"),
			),
			otelhttp.WithMeterProvider(metricnoop.NewMeterProvider()),
		)),
	}
}

func newRuntimeClient(
	runtimeClientSettings *settings.RuntimeClientSettings,
) (clients.ClientWithResponsesInterface, error) {
	return clients.NewClientWithResponses(
		runtimeClientSettings.InternalUrl(),
		clients.WithHTTPClient(newHttpClient(runtimeClientSettings)),
	)
}
