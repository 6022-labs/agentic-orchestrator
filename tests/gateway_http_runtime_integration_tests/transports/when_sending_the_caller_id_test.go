package transports_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/6022-labs/agentic-orchestrator/src/common/helpers"
	"github.com/6022-labs/agentic-orchestrator/src/gateway_http_runtime/transports"
	"github.com/stretchr/testify/assert"
)

type WhenSendingTheCallerIdTestingSuite struct {
	client *http.Client

	server   *httptest.Server
	received chan http.Header
}

func WhenSendingTheCallerIdBeforeEach(t *testing.T) *WhenSendingTheCallerIdTestingSuite {
	received := make(chan http.Header, 1)
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		received <- r.Header
	}))
	t.Cleanup(server.Close)

	return &WhenSendingTheCallerIdTestingSuite{
		client:   &http.Client{Transport: transports.NewCallerIdRoundTripper(http.DefaultTransport)},
		server:   server,
		received: received,
	}
}

func (s *WhenSendingTheCallerIdTestingSuite) get(ctx context.Context) (*http.Request, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, s.server.URL, nil)
	if err != nil {
		return nil, err
	}
	response, err := s.client.Do(request)
	if err != nil {
		return nil, err
	}

	return request, response.Body.Close()
}

func TestWhenSendingTheCallerId(t *testing.T) {
	t.Parallel()

	t.Run("Given a context without a caller", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not send the caller id header", func(t *testing.T) {
			t.Parallel()
			suite := WhenSendingTheCallerIdBeforeEach(t)

			_, err := suite.get(context.Background())

			assert.NoError(t, err)
			assert.Empty(t, (<-suite.received).Values("X-Caller-Id"))
		})
	})

	t.Run("Given a context with a caller", func(t *testing.T) {
		t.Parallel()

		ctx := helpers.ContextWithCallerId(context.Background(), "0xAbC")

		t.Run("Should send the caller id header", func(t *testing.T) {
			t.Parallel()
			suite := WhenSendingTheCallerIdBeforeEach(t)

			_, err := suite.get(ctx)

			assert.NoError(t, err)
			assert.Equal(t, []string{"0xabc"}, (<-suite.received).Values("X-Caller-Id"))
		})

		t.Run("Should leave the original request untouched", func(t *testing.T) {
			t.Parallel()
			suite := WhenSendingTheCallerIdBeforeEach(t)

			request, err := suite.get(ctx)

			assert.NoError(t, err)
			assert.Empty(t, request.Header.Values("X-Caller-Id"))
		})
	})
}
