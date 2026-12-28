package transports_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_http_remote_agent/settings"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_http_remote_agent/transports"
	"github.com/stretchr/testify/assert"
)

type WhenRoundTrippingARemoteAgentCallTestingSuite struct {
	sut *transports.RemoteAgentRoundTripper
}

func WhenRoundTrippingARemoteAgentCallBeforeEach(
	t *testing.T,
	allowPrivateNetworks bool,
) *WhenRoundTrippingARemoteAgentCallTestingSuite {
	t.Helper()

	return &WhenRoundTrippingARemoteAgentCallTestingSuite{
		sut: transports.NewRemoteAgentRoundTripper(
			&settings.RemoteAgentSettings{RequestTimeoutSeconds: 5, AllowPrivateNetworks: allowPrivateNetworks},
		),
	}
}

func (suite *WhenRoundTrippingARemoteAgentCallTestingSuite) get(t *testing.T, url string) (*http.Response, error) {
	t.Helper()

	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	assert.NoError(t, err)
	response, err := suite.sut.RoundTrip(request)
	if response != nil {
		t.Cleanup(func() { _ = response.Body.Close() })
	}
	return response, err
}

func TestWhenRoundTrippingARemoteAgentCall(t *testing.T) {
	t.Parallel()

	t.Run("Given the agent speaks plain http", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse to send the request", func(t *testing.T) {
			t.Parallel()

			var reached atomic.Bool
			server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				reached.Store(true)
			}))
			defer server.Close()
			suite := WhenRoundTrippingARemoteAgentCallBeforeEach(t, false)

			_, err := suite.get(t, server.URL)

			assert.ErrorIs(t, err, transports.ErrRemoteAgentInsecureScheme)
			assert.False(t, reached.Load())
		})
	})

	t.Run("Given the agent resolves to a loopback address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse to dial it", func(t *testing.T) {
			t.Parallel()

			var reached atomic.Bool
			server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				reached.Store(true)
			}))
			defer server.Close()
			suite := WhenRoundTrippingARemoteAgentCallBeforeEach(t, false)

			_, err := suite.get(t, server.URL)

			assert.ErrorIs(t, err, transports.ErrRemoteAgentAddressRefused)
			assert.False(t, reached.Load())
		})
	})

	t.Run("Given a private address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse to dial it", func(t *testing.T) {
			t.Parallel()

			suite := WhenRoundTrippingARemoteAgentCallBeforeEach(t, false)

			_, err := suite.get(t, "https://10.0.0.1/v1/responses")

			assert.ErrorIs(t, err, transports.ErrRemoteAgentAddressRefused)
		})
	})

	t.Run("Given a link-local metadata address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse to dial it", func(t *testing.T) {
			t.Parallel()

			suite := WhenRoundTrippingARemoteAgentCallBeforeEach(t, false)

			_, err := suite.get(t, "https://169.254.169.254/latest/meta-data")

			assert.ErrorIs(t, err, transports.ErrRemoteAgentAddressRefused)
		})
	})

	t.Run("Given a carrier-grade NAT address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse to dial it", func(t *testing.T) {
			t.Parallel()

			suite := WhenRoundTrippingARemoteAgentCallBeforeEach(t, false)

			_, err := suite.get(t, "https://100.64.0.1/v1/responses")

			assert.ErrorIs(t, err, transports.ErrRemoteAgentAddressRefused)
		})
	})

	t.Run("Given a loopback address mapped into IPv6", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse to dial it", func(t *testing.T) {
			t.Parallel()

			suite := WhenRoundTrippingARemoteAgentCallBeforeEach(t, false)

			_, err := suite.get(t, "https://[::ffff:127.0.0.1]/v1/responses")

			assert.ErrorIs(t, err, transports.ErrRemoteAgentAddressRefused)
		})
	})

	t.Run("Given a loopback address embedded in NAT64", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse to dial it", func(t *testing.T) {
			t.Parallel()

			suite := WhenRoundTrippingARemoteAgentCallBeforeEach(t, false)

			_, err := suite.get(t, "https://[64:ff9b::7f00:1]/v1/responses")

			assert.ErrorIs(t, err, transports.ErrRemoteAgentAddressRefused)
		})
	})

	t.Run("Given private networks are allowed", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reach the loopback agent over plain http", func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			defer server.Close()
			suite := WhenRoundTrippingARemoteAgentCallBeforeEach(t, true)

			response, err := suite.get(t, server.URL)

			assert.NoError(t, err)
			assert.Equal(t, http.StatusNoContent, response.StatusCode)
		})
	})
}
