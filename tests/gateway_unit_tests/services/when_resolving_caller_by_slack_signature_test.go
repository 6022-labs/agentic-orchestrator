package services_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"testing"
	"time"

	cb_errors "github.com/6022-labs/agentic-orchestrator/src/common/errors"
	metrics_interfaces "github.com/6022-labs/agentic-orchestrator/src/gateway/metrics/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/models/enums"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/services/interfaces"
	"github.com/6022-labs/agentic-orchestrator/src/gateway/settings"
	"github.com/6022-labs/agentic-orchestrator/tests/gateway_mocks/metrics_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

const slackTestSigningSecret = "slack-signing-secret"

type WhenResolvingCallerBySlackSignatureTestingSuite struct {
	sut *services.SlackSignatureCallerResolver

	mockGatewayMetrics *interfaces_mocks.MockGatewayMetricsInterface
}

func WhenResolvingCallerBySlackSignatureBeforeEach(
	t *testing.T,
	slackSettings *settings.SlackSettings,
) *WhenResolvingCallerBySlackSignatureTestingSuite {
	mockController := gomock.NewController(t)

	mockGatewayMetrics := interfaces_mocks.NewMockGatewayMetricsInterface(mockController)

	return &WhenResolvingCallerBySlackSignatureTestingSuite{
		sut:                services.NewSlackSignatureCallerResolver(mockGatewayMetrics, slackSettings),
		mockGatewayMetrics: mockGatewayMetrics,
	}
}

func generateEnabledSlackSettings() *settings.SlackSettings {
	return &settings.SlackSettings{Enabled: true, SigningSecret: slackTestSigningSecret}
}

func signSlackBody(timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(slackTestSigningSecret))
	mac.Write([]byte("v0:" + timestamp + ":"))
	mac.Write(body)

	return "v0=" + hex.EncodeToString(mac.Sum(nil))
}

func generateSlackCredentials(timestamp, signature string, body []byte) *interfaces.CallerCredentials {
	headers := map[string]string{
		"X-Slack-Request-Timestamp": timestamp,
		"X-Slack-Signature":         signature,
	}

	return &interfaces.CallerCredentials{
		Channel: enums.BridgePlatformSlack,
		Body:    body,
		Header:  func(name string) string { return headers[name] },
	}
}

func TestWhenResolvingCallerBySlackSignature(t *testing.T) {
	t.Parallel()

	body := []byte("token=abc&command=%2Fagent&text=list")

	t.Run("Given the credentials are not on a channel webhook", func(t *testing.T) {
		t.Parallel()

		t.Run("Should resolve no caller", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySlackSignatureBeforeEach(t, generateEnabledSlackSettings())
			timestamp := strconv.FormatInt(time.Now().Unix(), 10)
			credentials := generateSlackCredentials(timestamp, signSlackBody(timestamp, body), body)
			credentials.Channel = ""

			caller, err := suite.sut.Resolve(context.Background(), credentials)

			assert.NoError(t, err)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given slack is disabled", func(t *testing.T) {
		t.Parallel()

		t.Run("Should resolve no caller", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySlackSignatureBeforeEach(
				t, &settings.SlackSettings{Enabled: false, SigningSecret: slackTestSigningSecret},
			)
			timestamp := strconv.FormatInt(time.Now().Unix(), 10)

			caller, err := suite.sut.Resolve(
				context.Background(), generateSlackCredentials(timestamp, signSlackBody(timestamp, body), body),
			)

			assert.NoError(t, err)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given no slack headers", func(t *testing.T) {
		t.Parallel()

		t.Run("Should resolve no caller", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySlackSignatureBeforeEach(t, generateEnabledSlackSettings())
			suite.mockGatewayMetrics.EXPECT().
				RecordWebhookVerification(gomock.Any(), gomock.Any(), gomock.Any()).
				Times(0)

			caller, err := suite.sut.Resolve(context.Background(), generateSlackCredentials("", "", body))

			assert.NoError(t, err)
			assert.Nil(t, caller)
		})
	})

	t.Run("Given only the timestamp header", func(t *testing.T) {
		t.Parallel()

		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		initSuite := func(suite *WhenResolvingCallerBySlackSignatureTestingSuite) {
			suite.mockGatewayMetrics.EXPECT().
				RecordWebhookVerification(gomock.Any(), "slack", gomock.Not(gomock.Nil())).
				Times(1)
		}

		t.Run("Should return an unauthorized error", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySlackSignatureBeforeEach(t, generateEnabledSlackSettings())
			initSuite(suite)

			_, err := suite.sut.Resolve(context.Background(), generateSlackCredentials(timestamp, "", body))

			var unauthorizedErr *cb_errors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Equal(t, "slack_signature_invalid", unauthorizedErr.Code)
		})
	})

	t.Run("Given only the signature header", func(t *testing.T) {
		t.Parallel()

		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		initSuite := func(suite *WhenResolvingCallerBySlackSignatureTestingSuite) {
			suite.mockGatewayMetrics.EXPECT().
				RecordWebhookVerification(gomock.Any(), "slack", gomock.Not(gomock.Nil())).
				Times(1)
		}

		t.Run("Should return an unauthorized error", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySlackSignatureBeforeEach(t, generateEnabledSlackSettings())
			initSuite(suite)

			_, err := suite.sut.Resolve(
				context.Background(),
				generateSlackCredentials("", signSlackBody(timestamp, body), body),
			)

			var unauthorizedErr *cb_errors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Equal(t, "slack_timestamp_invalid", unauthorizedErr.Code)
		})
	})

	t.Run("Given a malformed timestamp", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenResolvingCallerBySlackSignatureTestingSuite) {
			suite.mockGatewayMetrics.EXPECT().
				RecordWebhookVerification(gomock.Any(), "slack", gomock.Not(gomock.Nil())).
				Times(1)
		}

		t.Run("Should return an unauthorized error", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySlackSignatureBeforeEach(t, generateEnabledSlackSettings())
			initSuite(suite)

			_, err := suite.sut.Resolve(
				context.Background(), generateSlackCredentials("yesterday", signSlackBody("yesterday", body), body),
			)

			var unauthorizedErr *cb_errors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Equal(t, "slack_timestamp_invalid", unauthorizedErr.Code)
		})
	})

	t.Run("Given a timestamp too old", func(t *testing.T) {
		t.Parallel()

		timestamp := strconv.FormatInt(time.Now().Add(-6*time.Minute).Unix(), 10)
		initSuite := func(suite *WhenResolvingCallerBySlackSignatureTestingSuite) {
			suite.mockGatewayMetrics.EXPECT().
				RecordWebhookVerification(gomock.Any(), "slack", gomock.Not(gomock.Nil())).
				Times(1)
		}

		t.Run("Should return an unauthorized error", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySlackSignatureBeforeEach(t, generateEnabledSlackSettings())
			initSuite(suite)

			_, err := suite.sut.Resolve(
				context.Background(), generateSlackCredentials(timestamp, signSlackBody(timestamp, body), body),
			)

			var unauthorizedErr *cb_errors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Equal(t, "slack_timestamp_expired", unauthorizedErr.Code)
		})
	})

	t.Run("Given a timestamp too far in the future", func(t *testing.T) {
		t.Parallel()

		timestamp := strconv.FormatInt(time.Now().Add(6*time.Minute).Unix(), 10)
		initSuite := func(suite *WhenResolvingCallerBySlackSignatureTestingSuite) {
			suite.mockGatewayMetrics.EXPECT().
				RecordWebhookVerification(gomock.Any(), "slack", gomock.Not(gomock.Nil())).
				Times(1)
		}

		t.Run("Should return an unauthorized error", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySlackSignatureBeforeEach(t, generateEnabledSlackSettings())
			initSuite(suite)

			_, err := suite.sut.Resolve(
				context.Background(), generateSlackCredentials(timestamp, signSlackBody(timestamp, body), body),
			)

			var unauthorizedErr *cb_errors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Equal(t, "slack_timestamp_expired", unauthorizedErr.Code)
		})
	})

	t.Run("Given a wrong signature", func(t *testing.T) {
		t.Parallel()

		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		initSuite := func(suite *WhenResolvingCallerBySlackSignatureTestingSuite) {
			suite.mockGatewayMetrics.EXPECT().
				RecordWebhookVerification(gomock.Any(), "slack", gomock.Not(gomock.Nil())).
				Times(1)
		}

		t.Run("Should return an unauthorized error", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySlackSignatureBeforeEach(t, generateEnabledSlackSettings())
			initSuite(suite)

			_, err := suite.sut.Resolve(
				context.Background(), generateSlackCredentials(timestamp, "v0=deadbeef", body),
			)

			var unauthorizedErr *cb_errors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Equal(t, "slack_signature_invalid", unauthorizedErr.Code)
		})
	})

	t.Run("Given a signature over another body", func(t *testing.T) {
		t.Parallel()

		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		initSuite := func(suite *WhenResolvingCallerBySlackSignatureTestingSuite) {
			suite.mockGatewayMetrics.EXPECT().
				RecordWebhookVerification(gomock.Any(), "slack", gomock.Not(gomock.Nil())).
				Times(1)
		}

		t.Run("Should return an unauthorized error", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySlackSignatureBeforeEach(t, generateEnabledSlackSettings())
			initSuite(suite)

			_, err := suite.sut.Resolve(
				context.Background(),
				generateSlackCredentials(timestamp, signSlackBody(timestamp, append([]byte(" "), body...)), body),
			)

			var unauthorizedErr *cb_errors.UnauthorizedError
			assert.ErrorAs(t, err, &unauthorizedErr)
			assert.Equal(t, "slack_signature_invalid", unauthorizedErr.Code)
		})
	})

	t.Run("Given a valid signature over the exact raw body", func(t *testing.T) {
		t.Parallel()

		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		initSuite := func(suite *WhenResolvingCallerBySlackSignatureTestingSuite) {
			suite.mockGatewayMetrics.EXPECT().
				RecordWebhookVerification(gomock.Any(), "slack", nil).
				Times(1)
		}

		t.Run("Should return the slack channel labelled as a slack caller", func(t *testing.T) {
			t.Parallel()
			suite := WhenResolvingCallerBySlackSignatureBeforeEach(t, generateEnabledSlackSettings())
			initSuite(suite)

			caller, err := suite.sut.Resolve(
				context.Background(), generateSlackCredentials(timestamp, signSlackBody(timestamp, body), body),
			)

			assert.NoError(t, err)
			assert.Equal(
				t,
				&interfaces.ResolvedCaller{Id: "channel:slack", Method: metrics_interfaces.AuthMethodSlack},
				caller,
			)
		})
	})
}
