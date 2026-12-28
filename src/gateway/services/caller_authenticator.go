package services

import (
	"cmp"
	"context"
	"slices"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/gateway/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"go.uber.org/dig"
	"go.uber.org/zap"
)

type CallerAuthenticator struct {
	logger          *zap.Logger
	gatewayMetrics  metrics_interfaces.GatewayMetricsInterface
	callerResolvers []interfaces.CallerResolverInterface
}

type CallerAuthenticatorParams struct {
	dig.In

	Logger          *zap.Logger
	GatewayMetrics  metrics_interfaces.GatewayMetricsInterface
	CallerResolvers []interfaces.CallerResolverInterface `group:"caller_resolvers"`
}

func NewCallerAuthenticator(params CallerAuthenticatorParams) *CallerAuthenticator {
	return &CallerAuthenticator{
		logger:         params.Logger,
		gatewayMetrics: params.GatewayMetrics,
		callerResolvers: slices.SortedFunc(
			slices.Values(params.CallerResolvers),
			func(a, b interfaces.CallerResolverInterface) int { return cmp.Compare(a.Priority(), b.Priority()) },
		),
	}
}

func (a *CallerAuthenticator) Authenticate(
	ctx context.Context,
	credentials *interfaces.CallerCredentials,
) (*interfaces.ResolvedCaller, error) {
	for _, callerResolver := range a.callerResolvers {
		caller, err := callerResolver.Resolve(ctx, credentials)
		if err != nil {
			a.logger.Info("Refused a caller credential", zap.Error(err))
			continue
		}
		if caller != nil {
			a.gatewayMetrics.RecordAuth(ctx, caller.Method, true)
			return caller, nil
		}
	}

	a.gatewayMetrics.RecordAuth(ctx, metrics_interfaces.AuthMethodNone, false)
	return nil, errors.NewUnauthorizedError("unauthorized", "Unauthorized")
}
