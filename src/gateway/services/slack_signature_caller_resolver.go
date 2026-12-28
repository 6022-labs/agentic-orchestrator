package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"

	"github.com/6022-labs/agentic-orchestrator/src/common/errors"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/gateway/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/settings"
)

const (
	slackTimestampHeader = "X-Slack-Request-Timestamp"
	slackSignatureHeader = "X-Slack-Signature"

	slackSignatureMaxSkew                = 5 * time.Minute
	slackSignatureCallerResolverPriority = 30
	slackCallerId                        = "channel:" + string(enums.BridgePlatformSlack)
)

// SlackSignatureCallerResolver proves that Slack itself sent a webhook, by the app's signing secret.
type SlackSignatureCallerResolver struct {
	gatewayMetrics metrics_interfaces.GatewayMetricsInterface
	slackSettings  *settings.SlackSettings
}

func NewSlackSignatureCallerResolver(
	gatewayMetrics metrics_interfaces.GatewayMetricsInterface,
	slackSettings *settings.SlackSettings,
) *SlackSignatureCallerResolver {
	return &SlackSignatureCallerResolver{gatewayMetrics: gatewayMetrics, slackSettings: slackSettings}
}

func (r *SlackSignatureCallerResolver) Priority() int {
	return slackSignatureCallerResolverPriority
}

func (r *SlackSignatureCallerResolver) Resolve(
	ctx context.Context,
	credentials *interfaces.CallerCredentials,
) (caller *interfaces.ResolvedCaller, err error) {
	if credentials.Channel != enums.BridgePlatformSlack || !r.slackSettings.Enabled {
		return nil, nil
	}
	timestamp := credentials.Header(slackTimestampHeader)
	signature := credentials.Header(slackSignatureHeader)
	if timestamp == "" && signature == "" {
		return nil, nil
	}
	defer func() { r.gatewayMetrics.RecordWebhookVerification(ctx, enums.BridgePlatformSlack.String(), err) }()

	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return nil, errors.NewUnauthorizedError("slack_timestamp_invalid", "the Slack timestamp is not a Unix time")
	}
	// A signature never expires on its own, so an old one is a replay.
	if time.Since(time.Unix(seconds, 0)).Abs() > slackSignatureMaxSkew {
		return nil, errors.NewUnauthorizedError("slack_timestamp_expired", "the Slack timestamp is too far from now")
	}

	mac := hmac.New(sha256.New, []byte(r.slackSettings.SigningSecret))
	mac.Write([]byte("v0:" + timestamp + ":"))
	mac.Write(credentials.Body)
	if !hmac.Equal([]byte("v0="+hex.EncodeToString(mac.Sum(nil))), []byte(signature)) {
		return nil, errors.NewUnauthorizedError("slack_signature_invalid", "the Slack signature does not match")
	}

	return &interfaces.ResolvedCaller{Id: slackCallerId, Method: metrics_interfaces.AuthMethodSlack}, nil
}
