package clients_test

import (
	"context"

	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_http_remote_agent/clients"
	"github.com/6022-labs/agentic-orchestrator/src/agent_swarm_http_remote_agent/settings"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

const maxResponseBytes = 1 << 10

type WhenGettingWellKnownCardTestingSuite struct {
	sut    *clients.RemoteAgentClient
	server *httptest.Server

	handler http.HandlerFunc
}

func WhenGettingWellKnownCardBeforeEach() *WhenGettingWellKnownCardTestingSuite {
	suite := &WhenGettingWellKnownCardTestingSuite{}

	suite.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if suite.handler == nil {
			http.NotFound(w, r)
			return
		}
		suite.handler(w, r)
	}))

	suite.sut = clients.NewRemoteAgentClient(clients.NewRemoteAgentClientParams{
		Logger:              zap.NewNop(),
		HttpClient:          http.DefaultClient,
		WellKnownHttpClient: http.DefaultClient,
		RemoteAgentSettings: &settings.RemoteAgentSettings{MaxResponseBytes: maxResponseBytes},
	})

	return suite
}

func WhenGettingWellKnownCardAfterEach(suite *WhenGettingWellKnownCardTestingSuite) {
	suite.server.Close()
}

func TestWhenGettingWellKnownCard(t *testing.T) {
	t.Parallel()

	t.Run("Given the node serves a valid 6022 card", func(t *testing.T) {
		t.Parallel()

		var capturedPath string

		initSuite := func(suite *WhenGettingWellKnownCardTestingSuite) {
			suite.handler = func(w http.ResponseWriter, r *http.Request) {
				capturedPath = r.URL.Path
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(
					[]byte(
						`{"protocol":"6022","protocolVersion":"0.1","name":"claudine","endpoints":{"responses":"https://node.example/ap` +
							`i/responses"},"paymentMethods":["x402"]}`,
					),
				)
			}
		}

		t.Run("Should GET /.well-known/6022 and decode the card", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingWellKnownCardBeforeEach()
			defer WhenGettingWellKnownCardAfterEach(suite)
			initSuite(suite)

			card, raw, err := suite.sut.GetWellKnownCard(context.Background(), suite.server.URL+"/")

			assert.NoError(t, err)
			assert.Equal(t, "/.well-known/6022", capturedPath)
			assert.Equal(
				t,
				`{"protocol":"6022","protocolVersion":"0.1","name":"claudine","endpoints":{"responses":"https://node.example/api/`+
					`responses"},"paymentMethods":["x402"]}`,
				string(raw),
			)
			assert.Equal(t, "claudine", card.Name)
			assert.Equal(t, "https://node.example/api/responses", card.Endpoints.Responses)
			assert.Equal(t, []string{"x402"}, card.PaymentMethods)
		})
	})

	t.Run("Given the card carries a foreign protocol", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingWellKnownCardTestingSuite) {
			suite.handler = func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"protocol":"other"}`))
			}
		}

		t.Run("Should return an unexpected protocol error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingWellKnownCardBeforeEach()
			defer WhenGettingWellKnownCardAfterEach(suite)
			initSuite(suite)

			_, _, err := suite.sut.GetWellKnownCard(context.Background(), suite.server.URL)

			assert.ErrorContains(t, err, `unexpected protocol "other" in 6022 card`)
		})
	})

	t.Run("Given the card body is larger than the response limit", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenGettingWellKnownCardTestingSuite) {
			suite.handler = func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`{"protocol":"6022","name":"` + strings.Repeat("a", maxResponseBytes) + `"}`))
			}
		}

		t.Run("Should return a byte limit error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGettingWellKnownCardBeforeEach()
			defer WhenGettingWellKnownCardAfterEach(suite)
			initSuite(suite)

			_, _, err := suite.sut.GetWellKnownCard(context.Background(), suite.server.URL)

			assert.ErrorContains(t, err, "response exceeds the 1024 byte limit")
		})
	})
}
