package traces

import (
	"context"

	"github.com/6022-labs/agentic-orchestrator/src/channel_slack/traces/interfaces"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const tracerName = "agentic_orchestrator_runtime_slack_bridge"

type ChannelTracer struct {
	tracer   trace.Tracer
	platform attribute.KeyValue
}

func NewChannelTracer(platform string) *ChannelTracer {
	return &ChannelTracer{
		tracer:   otel.Tracer(tracerName),
		platform: attribute.String("channel.platform", platform),
	}
}

func (t *ChannelTracer) StartEventHandling(ctx context.Context, eventType string) (context.Context, interfaces.Span) {
	ctx, span := t.tracer.Start(ctx, "channel.event.handle "+eventType)
	span.SetAttributes(t.platform, attribute.String("channel.event.type", eventType))
	return ctx, &otelSpan{span: span}
}

func (t *ChannelTracer) StartCommandHandling(ctx context.Context, command string) (context.Context, interfaces.Span) {
	ctx, span := t.tracer.Start(ctx, "channel.command.handle "+command)
	span.SetAttributes(t.platform, attribute.String("channel.command.name", command))
	return ctx, &otelSpan{span: span}
}
